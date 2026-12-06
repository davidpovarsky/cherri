import Foundation
import CryptoKit
import CoreFoundation

enum NativeStructureOperation: Equatable, Sendable {
    case move(Int, relativeTo: Int, after: Bool)
    case remove(Int)
    case duplicate(Int)
}

enum NativeStructureError: LocalizedError {
    case unsupported, invalidGraph, stale, unsafeSource, changedGraph

    var errorDescription: String? {
        switch self {
        case .unsupported: return "This action has no supported structural source origin."
        case .invalidGraph: return "The shortcut has an unsupported control-flow or reference structure."
        case .stale: return "The preview is out of date. Build the current source first."
        case .unsafeSource: return "This edit would not preserve the authored source. Use the code editor instead."
        case .changedGraph: return "The rebuilt shortcut differs from the requested action graph. No changes were applied."
        }
    }
}

/// An edit proposes a new source, then proves the resulting graph with the
/// existing compiler. It never changes compiler rules or publishes a speculative UI.
struct NativeShortcutStructureEditor {
    struct Origin: Equatable {
        let index: Int
        let identifier: String
        let start: Int
        let end: Int
    }
    struct Plan {
        let source: String?
        let candidatePlist: Data
        fileprivate let expected: NativeWireValue

        func verify(_ rebuilt: Data) throws {
            guard try NativeShortcutStructureEditor.canonical(NativeShortcutStructureEditor.read(rebuilt)) == expected else {
                throw NativeStructureError.changedGraph
            }
        }
    }

    private struct Frame: Equatable {
        let id: String
        var branch: Int
    }

    private let root: [String: Any]
    private let actions: [[String: Any]]
    private let mode: String
    private let sourceRequired: Bool
    private let origins: [Int: Origin]
    private let parameterOnlyIndices: Set<Int>
    private let parameterOnlyDeclarations: [Range<Int>]
    private let scopes: [[Frame]]
    private let ranges: [Int: Range<Int>]
    private let ordinary: Set<Int>
    private let sourceBytes: [UInt8]
    private let groupRegions: [Int: NativeStructureSourceRegion]
    private let hadTrailingNewline: Bool

    init(compiled: CompiledShortcut) throws {
        guard compiled.actualMode == "v2" || compiled.actualMode == "legacy",
              let map = compiled.previewSourceMap,
              map.supportsNativeSourceEditing, map.mode == compiled.actualMode,
              let functionDeclarations = CherriPreviewFunctionOrigins.declarationRanges(
                  in: map, source: compiled.sourceRequest.source),
              map.name == compiled.name,
              map.buildProfile == compiled.sourceRequest.buildProfile.rawValue,
              map.document == compiled.sourceRequest.document,
              map.sourceSHA256 == Self.digest(Data(compiled.sourceRequest.source.utf8)),
              map.plistSHA256 == Self.digest(compiled.plist),
              try Self.actionArray(Self.read(compiled.plist)).count == map.actionCount else {
            throw NativeStructureError.stale
        }
        try self.init(plist: compiled.plist, source: compiled.sourceRequest.source,
                      mode: compiled.actualMode, origins: map.entries.map {
                          Origin(index: $0.actionIndex, identifier: $0.actionIdentifier,
                                 start: $0.callStart, end: $0.callEnd)
                       }, sourceRequired: true,
                       parameterOnlyIndices: Set(map.entries.filter { $0.function != nil }.map(\.actionIndex)),
                       parameterOnlyDeclarations: functionDeclarations)
    }

    /// Low-level graph planning with caller-supplied UTF-8 origins. Legacy
    /// graph-only plans may have no source; they cannot authorize an app edit.
    /// Document editing must use init(compiled:) and its same-build bindings.
    init(plist: Data, source: String, mode: String, origins: [Origin]) throws {
        try self.init(plist: plist, source: source, mode: mode,
                      origins: origins, sourceRequired: false)
    }

    private init(plist: Data, source: String, mode: String, origins: [Origin],
                 sourceRequired: Bool, parameterOnlyIndices: Set<Int> = [],
                 parameterOnlyDeclarations: [Range<Int>] = []) throws {
        let root = try Self.read(plist)
        let actions = try Self.actionArray(root)
        if let questions = root["WFWorkflowImportQuestions"] {
            guard let array = questions as? [Any], array.isEmpty else {
                throw NativeStructureError.unsupported
            }
        }
        var frames: [Frame] = []
        var opening: [Int] = []
        var scopes: [[Frame]] = []
        var ranges: [Int: Range<Int>] = [:]
        var ordinary = Set<Int>()
        var seen = Set<String>()
        for (index, action) in actions.enumerated() {
            let params = try Self.parameters(action)
            let group = params["GroupingIdentifier"] as? String
            let identifier = try Self.identifier(action)
            if let rawMode = params["WFControlFlowMode"] {
                guard let n = rawMode as? NSNumber, CFGetTypeID(n) != CFBooleanGetTypeID(),
                      [0.0, 1.0, 2.0].contains(n.doubleValue),
                      let group, !group.isEmpty else { throw NativeStructureError.invalidGraph }
                switch n.intValue {
                case 0:
                    guard seen.insert(group).inserted else { throw NativeStructureError.invalidGraph }
                    scopes.append(frames)
                    opening.append(index)
                    frames.append(Frame(id: group, branch: 0))
                case 1:
                    guard frames.last?.id == group else { throw NativeStructureError.invalidGraph }
                    scopes.append(frames)
                    frames[frames.count - 1].branch += 1
                case 2:
                    guard frames.last?.id == group, let start = opening.popLast(),
                          try Self.identifier(actions[start]) == identifier else {
                        throw NativeStructureError.invalidGraph
                    }
                    scopes.append(frames)
                    frames.removeLast()
                    ranges[start] = start..<(index + 1)
                default: throw NativeStructureError.invalidGraph
                }
            } else {
                guard group == nil else { throw NativeStructureError.invalidGraph }
                scopes.append(frames)
                ranges[index] = index..<(index + 1)
                // Never expose synthesized Nothing as an authored edit target.
                if identifier != "is.workflow.actions.nothing" { ordinary.insert(index) }
            }
        }
        guard frames.isEmpty, opening.isEmpty else { throw NativeStructureError.invalidGraph }
        var unique: [Int: Origin] = [:]
        for origin in origins {
            guard actions.indices.contains(origin.index), origin.start >= 0,
                  origin.start < origin.end, origin.end <= source.utf8.count,
                  try Self.identifier(actions[origin.index]) == origin.identifier,
                  unique[origin.index] == nil else { throw NativeStructureError.stale }
            unique[origin.index] = origin
        }
        var bytes = Array(source.utf8)
        let hadTrailingNewline = bytes.last == 10
        if !hadTrailingNewline, !bytes.isEmpty {
            // Internal sentinel only. Restore the original EOF policy after
            // moving a complete region, including an unterminated final line.
            let newlines = bytes.indices.filter { bytes[$0] == 10 }
            if !newlines.isEmpty && newlines.allSatisfy({ $0 > 0 && bytes[$0-1] == 13 }) {
                bytes.append(13)
            }
            bytes.append(10)
        }
        self.hadTrailingNewline = hadTrailingNewline
        let candidates = mode == "v2" ? NativeStructureSourceRegion.scan(bytes) : []
        var groupRegions: [Int: NativeStructureSourceRegion] = [:]
        for (start, range) in ranges where range.count > 1 {
            guard let kind = NativeStructureSourceRegion.Kind(identifier: try Self.identifier(actions[start])) else { continue }
            let members = unique.values.filter { range.contains($0.index) }
            // The shipped map omits some nested calls. When there is no
            // mapped interior, two same-scope surrounding anchors and a
            // unique lexical region are required. The entire graph is still
            // verified after recompilation, never inferred as a success.
            let siblingOrigins = unique.values.filter { scopes[$0.index] == scopes[start] }
            let left = siblingOrigins.filter { $0.index < range.lowerBound }.max { $0.index < $1.index }
            let right = siblingOrigins.filter { $0.index >= range.upperBound }.min { $0.index < $1.index }
            let matching = candidates.filter { candidate in
                guard candidate.kind == kind else { return false }
                if members.isEmpty {
                    guard let left, let right,
                          left.end <= candidate.range.lowerBound,
                          candidate.range.upperBound <= right.start else { return false }
                }
                // Every mapped call inside the native group must be wholly
                // inside this source region; no external map may overlap it.
                return members.allSatisfy {
                    candidate.range.lowerBound <= $0.start && $0.end <= candidate.range.upperBound
                } && unique.values.allSatisfy {
                    !candidate.range.overlaps($0.start..<$0.end) || range.contains($0.index)
                }
            }
            if matching.count == 1 { groupRegions[start] = matching.first }
        }
        // Do not infer two distinct native groups from the same authored span.
        let ambiguous = groupRegions.values.filter { r in groupRegions.values.filter { $0 == r }.count > 1 }
        groupRegions = groupRegions.filter { !ambiguous.contains($0.value) }
        // A native control-flow opener may consume a generated value action
        // immediately before it (e.g. the Number for "if true"). Own that
        // prelude only when it is unmapped, local and exclusively referenced
        // by the group. The exact rebuilt graph is still required.
        if mode == "v2" {
            let refs = try actions.map { try Self.outputReferences(Self.parameters($0), isActionParameters: true) }
            for opener in groupRegions.keys.sorted() {
                guard let groupRange = ranges[opener] else { continue }
                var start = groupRange.lowerBound
                while start > 0 {
                    let prior = start - 1
                    guard unique[prior] == nil, ordinary.contains(prior),
                          scopes[prior] == scopes[opener],
                          let uuid = try Self.parameters(actions[prior])["UUID"] as? String else { break }
                    let users = refs.indices.filter { refs[$0].contains(uuid.lowercased()) }
                    guard !users.isEmpty, users.allSatisfy({ (start..<groupRange.upperBound).contains($0) }) else { break }
                    start = prior
                }
                ranges[opener] = start..<groupRange.upperBound
            }
        }
        self.groupRegions = groupRegions
        self.root = root
        self.actions = actions
        self.mode = mode
        self.sourceRequired = sourceRequired
        self.origins = unique
        self.parameterOnlyIndices = parameterOnlyIndices
        self.parameterOnlyDeclarations = parameterOnlyDeclarations
        self.scopes = scopes
        self.ranges = ranges
        self.ordinary = ordinary
        self.sourceBytes = bytes
        _ = try Self.canonical(root)
    }

    func canEdit(_ index: Int) -> Bool {
        guard let range = ranges[index],
              parameterOnlyIndices.isDisjoint(with: range) else { return false }
        if !parameterOnlyDeclarations.isEmpty {
            guard let region = try? sourceRegion(index),
                  !parameterOnlyDeclarations.contains(where: { $0.overlaps(region.range) }) else { return false }
        }
        if range.count == 1, !ordinary.contains(index) { return false }
        if mode == "legacy", !sourceRequired {
            // Graph-only callers can reason about atomic native groups without
            // claiming that those groups have editable authored source.
            return true
        }
        guard mode == "v2" || mode == "legacy" else { return false }
        if range.count > 1 { return groupRegions[index] != nil }
        guard ordinary.contains(index) else { return false }
        return (try? line(index)) != nil
    }

    func canDuplicate(_ index: Int) -> Bool {
        guard canEdit(index), let range = ranges[index] else { return false }
        if range.count > 1 {
            // A group is duplicated as one exact authored region, including
            // branches and any exclusively owned generated header values.
            return groupRegions[index] != nil
        }
        guard ordinary.contains(index),
              let params = try? Self.parameters(actions[index]),
              params["CustomOutputName"] == nil else { return false }
        // UUID-producing statements require authored source and a subsequent
        // compiler proof. Keep the legacy graph-only contract unchanged.
        return params["UUID"] == nil || mode == "v2" || sourceRequired
    }

    func neighbor(of index: Int, after: Bool) -> Int? {
        guard canEdit(index), let range = ranges[index] else { return nil }
        let candidates = ranges.keys.filter {
            $0 != index && scopes[$0] == scopes[index] && canEdit($0)
                && (after ? $0 >= range.upperBound : $0 < index)
        }
        return after ? candidates.min() : candidates.max()
    }

    func plan(_ operation: NativeStructureOperation) throws -> Plan {
        var reordered = actions
        var updatedSource: String?
        switch operation {
        case .move(let index, let target, let after):
            guard canEdit(index), canEdit(target), index != target,
                  let moved = ranges[index], let destination = ranges[target],
                  !moved.overlaps(destination) else {
                throw NativeStructureError.unsupported
            }
            let crossesScope = scopes[index] != scopes[target]
            if crossesScope {
                // Cross-scope edits require the authenticated same-build V2
                // source map and a closed dependency region. Graph-only and
                // legacy callers retain their original same-scope contract.
                guard mode == "v2", sourceRequired else { throw NativeStructureError.unsupported }
                try NativeStructureTransferSafety.requireClosedRegion(actions, range: moved)
            }
            let boundary = after ? destination.upperBound : destination.lowerBound
            guard boundary != moved.lowerBound, boundary != moved.upperBound else {
                throw NativeStructureError.unsupported
            }
            let slice = Array(reordered[moved])
            reordered.removeSubrange(moved)
            let offset = boundary > moved.lowerBound ? boundary - moved.count : boundary
            reordered.insert(contentsOf: slice, at: offset)
            var originalIndices = Array(actions.indices)
            let movedIndices = Array(originalIndices[moved])
            originalIndices.removeSubrange(moved)
            originalIndices.insert(contentsOf: movedIndices, at: offset)
            try rebaseMovedGeneratedNumberNames(&reordered, originalIndices: originalIndices)
            if mode == "v2" || sourceRequired {
                let a = try sourceRegion(index), b = try sourceRegion(target)
                guard !a.range.overlaps(b.range), (crossesScope || a.indent == b.indent),
                      (index < target) == (a.range.lowerBound < b.range.lowerBound) else {
                    throw NativeStructureError.unsafeSource
                }
                let targetByte = after ? b.range.upperBound : b.range.lowerBound
                // Keep every authored byte, including indentation, comments
                // and multiline literal contents. The original compiler must
                // prove the resulting graph before the document is changed.
                let block = Array(sourceBytes[a.range])
                var bytes = sourceBytes
                bytes.removeSubrange(a.range)
                let insertion = targetByte > a.range.lowerBound ? targetByte - a.range.count : targetByte
                bytes.insert(contentsOf: block, at: insertion)
                updatedSource = try decodeSource(bytes)
            }
        case .remove(let index):
            guard canEdit(index), let range = ranges[index] else { throw NativeStructureError.unsupported }
            reordered.removeSubrange(range)
            if mode == "v2" || sourceRequired {
                var bytes = sourceBytes
                bytes.removeSubrange(try sourceRegion(index).range)
                updatedSource = try decodeSource(bytes)
            }
        case .duplicate(let index):
            guard canDuplicate(index), let range = ranges[index] else {
                throw NativeStructureError.unsupported
            }
            reordered.insert(contentsOf: try duplicatedActions(in: range), at: range.upperBound)
            try rebaseGeneratedNumberNames(&reordered, duplicating: range)
            if mode == "v2" || sourceRequired {
                let region = try sourceRegion(index).range
                var bytes = sourceBytes
                bytes.insert(contentsOf: Array(sourceBytes[region]), at: region.upperBound)
                updatedSource = try decodeSource(bytes)
            }
        }
        var expectedRoot = root
        expectedRoot["WFWorkflowActions"] = reordered
        let expected = try Self.canonical(expectedRoot)
        let plist = try PropertyListSerialization.data(fromPropertyList: expectedRoot, format: .binary, options: 0)
        return Plan(source: updatedSource, candidatePlist: plist, expected: expected)
    }

    /// The new wrapper is compiled independently by the original bridge.
    /// Keep the complete selected source region and the original graph;
    /// insert only that closed template's prefix/end actions.
    func planWrapping(_ index: Int, header: String, prefix: [[String: Any]],
                      suffix: [[String: Any]], generatedNumberPositions: [Int]) throws -> Plan {
        try planWrapping(index, openingLines: [header], closingLines: ["}"],
                         prefix: prefix, suffix: suffix,
                         generatedNumberPositions: generatedNumberPositions)
    }

    /// Insert only newly authored delimiter lines. Existing payload bytes and
    /// the original full native graph proof stay unchanged.
    func planWrapping(_ index: Int, openingLines: [String], closingLines: [String],
                      prefix: [[String: Any]], suffix: [[String: Any]],
                      generatedNumberPositions: [Int]) throws -> Plan {
        guard !openingLines.isEmpty, !closingLines.isEmpty,
              (openingLines + closingLines).allSatisfy({
                  !$0.utf8.contains(10) && !$0.utf8.contains(13)
              }) else { throw NativeStructureError.unsafeSource }
        guard mode == "v2", sourceRequired, canEdit(index),
              let selected = ranges[index] else { throw NativeStructureError.unsupported }
        try NativeStructureTransferSafety.requireClosedRegion(actions, range: selected)
        let region = try sourceRegion(index)
        let originalGroups = Set(try actions.compactMap {
            try Self.parameters($0)["GroupingIdentifier"] as? String
        })
        let templateGroups = Set(try (prefix + suffix).compactMap {
            try Self.parameters($0)["GroupingIdentifier"] as? String
        })
        guard originalGroups.isDisjoint(with: templateGroups) else {
            throw NativeStructureError.invalidGraph
        }
        var reordered = Array(actions[..<selected.lowerBound]) + prefix
            + Array(actions[selected]) + suffix + Array(actions[selected.upperBound...])
        if !generatedNumberPositions.isEmpty {
            let originalNumbers = try provenGeneratedNumberIndices()
            // No existing generated Number is also a complete (empty) proof.
            // Otherwise use only the existing authenticated header-owner proof.
            let anyNumberName = try actions.contains {
                let p = try Self.parameters($0)
                guard try Self.identifier($0) == "is.workflow.actions.number",
                      let name = p["CustomOutputName"] as? String else { return false }
                return name == "Number" || (name.hasPrefix("Number")
                    && !name.dropFirst(6).isEmpty && name.dropFirst(6).allSatisfy(\.isNumber))
            }
            guard originalNumbers != nil || !anyNumberName else {
                throw NativeStructureError.unsafeSource
            }
            let shift = prefix.count + suffix.count
            var positions = (originalNumbers ?? []).map {
                $0 < selected.lowerBound ? $0 :
                    ($0 < selected.upperBound ? $0 + prefix.count : $0 + shift)
            }
            positions += generatedNumberPositions.map { selected.lowerBound + $0 }
            try rebaseGeneratedNumberNames(&reordered, at: positions.sorted())
        }
        let firstNewline = sourceBytes[region.range].firstIndex(of: 10)
        let crlf = firstNewline.map { $0 > 0 && sourceBytes[$0 - 1] == 13 } ?? false
        let newline: [UInt8] = crlf ? [13, 10] : [10]
        func delimiterBytes(_ lines: [String]) -> [UInt8] {
            lines.flatMap { region.indent + Array($0.utf8) + newline }
        }
        let opening = delimiterBytes(openingLines)
        let closing = delimiterBytes(closingLines)
        var bytes = sourceBytes
        bytes.insert(contentsOf: closing, at: region.range.upperBound)
        bytes.insert(contentsOf: opening, at: region.range.lowerBound)
        let source = try decodeSource(bytes)
        var expectedRoot = root
        expectedRoot["WFWorkflowActions"] = reordered
        let expected = try Self.canonical(expectedRoot)
        let plist = try PropertyListSerialization.data(fromPropertyList: expectedRoot,
                                                       format: .binary, options: 0)
        return Plan(source: source, candidatePlist: plist, expected: expected)
    }

    /// This graph is only the expected result for verification. The app still
    /// recompiles the original source slice and publishes only that result.
    /// Remap owned identities and actual ActionOutput tokens; identity-named
    /// dictionary fields and references to actions outside the copy stay exact.
    private func duplicatedActions(in range: Range<Int>) throws -> [[String: Any]] {
        var outputIDs: [String: String] = [:]
        var groupIDs: [String: String] = [:]
        var occupiedOutputs = Set<String>()
        var occupiedGroups = Set<String>()
        for action in actions {
            let parameters = try Self.parameters(action)
            if let id = parameters["UUID"] as? String { occupiedOutputs.insert(id.lowercased()) }
            if let id = parameters["GroupingIdentifier"] as? String { occupiedGroups.insert(id) }
        }
        func freshIdentity(occupied: inout Set<String>, foldCase: Bool) -> String {
            while true {
                let value = UUID().uuidString
                if occupied.insert(foldCase ? value.lowercased() : value).inserted { return value }
            }
        }
        for action in actions[range] {
            let parameters = try Self.parameters(action)
            if let id = parameters["UUID"] as? String {
                outputIDs[id.lowercased()] = freshIdentity(occupied: &occupiedOutputs, foldCase: true)
            }
            if let id = parameters["GroupingIdentifier"] as? String, groupIDs[id] == nil {
                groupIDs[id] = freshIdentity(occupied: &occupiedGroups, foldCase: false)
            }
        }
        func remap(_ value: Any, isActionParameters: Bool = false) throws -> Any {
            if let dictionary = value as? [String: Any] {
                var result: [String: Any] = [:]
                for (key, item) in dictionary { result[key] = try remap(item) }
                if !isActionParameters, let old = try Self.actionOutputUUID(dictionary),
                   let replacement = outputIDs[old] {
                    result["OutputUUID"] = replacement
                }
                return result
            }
            if let list = value as? [Any] { return try list.map { try remap($0) } }
            return value
        }
        return try actions[range].map { action in
            var result = action
            if action["WFWorkflowActionParameters"] != nil {
                let parameters = try Self.parameters(action)
                guard var copy = try remap(parameters, isActionParameters: true) as? [String: Any] else {
                    throw NativeStructureError.invalidGraph
                }
                if let old = parameters["UUID"] as? String { copy["UUID"] = outputIDs[old.lowercased()] }
                if let old = parameters["GroupingIdentifier"] as? String { copy["GroupingIdentifier"] = groupIDs[old] }
                result["WFWorkflowActionParameters"] = copy
            }
            return result
        }
    }

    /// V2's nextAutoNumberOutputName assigns Number, Number1, ... globally.
    /// Renumber only when every such Number owner is a proved group-header
    /// prelude and the complete original ordinal sequence is known. Authored,
    /// hidden or incomplete intervals keep the strict unchanged-name proof.
    private func provenGeneratedNumberIndices() throws -> [Int]? {
        func ordinal(_ name: String) -> Int? {
            if name == "Number" { return 0 }
            guard name.hasPrefix("Number"), let value = Int(name.dropFirst(6)),
                  value > 0, name == "Number" + String(value) else { return nil }
            return value
        }
        var proven = Set<Int>()
        let referenceSets = try actions.map {
            try Self.outputReferences(Self.parameters($0), isActionParameters: true)
        }
        for (opener, owned) in ranges {
            guard owned.count > 1,
                  NativeStructureSourceRegion.Kind(identifier: try Self.identifier(actions[opener])) != nil,
                  let envelope = groupRegions.keys.compactMap({ ranges[$0] }).filter({
                      $0.lowerBound <= owned.lowerBound && owned.upperBound <= $0.upperBound
                  }).min(by: { $0.count < $1.count }) else { continue }
            // An inner compact header need not have a separately editable line.
            // Its entire native group must belong to a proved authored region,
            // and the same unmapped/local/exclusive prelude proof still applies.
            var start = opener
            while start > envelope.lowerBound {
                let index = start - 1
                guard origins[index] == nil, ordinary.contains(index),
                      scopes[index] == scopes[opener],
                      let uuid = try Self.parameters(actions[index])["UUID"] as? String else { break }
                let users = referenceSets.indices.filter { referenceSets[$0].contains(uuid.lowercased()) }
                guard !users.isEmpty, users.allSatisfy({ (start..<owned.upperBound).contains($0) }) else { break }
                let params = try Self.parameters(actions[index])
                if try Self.identifier(actions[index]) == "is.workflow.actions.number",
                   let name = params["CustomOutputName"] as? String, ordinal(name) != nil {
                    proven.insert(index)
                }
                start = index
            }
        }
        var numbered: [(index: Int, ordinal: Int)] = []
        for (index, action) in actions.enumerated() {
            let params = try Self.parameters(action)
            if try Self.identifier(action) == "is.workflow.actions.number",
               let name = params["CustomOutputName"] as? String, let number = ordinal(name) {
                numbered.append((index, number))
            }
        }
        guard !numbered.isEmpty, Set(numbered.map(\.index)) == proven,
              numbered.enumerated().allSatisfy({ $0.offset == $0.element.ordinal }) else { return nil }
        return numbered.map(\.index)
    }

    private func rebaseGeneratedNumberNames(_ reordered: inout [[String: Any]],
                                            duplicating range: Range<Int>) throws {
        guard let numbered = try provenGeneratedNumberIndices() else { return }
        let copied = numbered.filter { range.contains($0) }
        guard !copied.isEmpty else { return }
        var positions = numbered.map { $0 >= range.upperBound ? $0 + range.count : $0 }
        positions += copied.map { range.upperBound + $0 - range.lowerBound }
        positions.sort()
        try rebaseGeneratedNumberNames(&reordered, at: positions)
    }

    /// Moving a complete group can change the original compiler's global
    /// Number ordinals without changing any authored name or reference.
    /// Use the exact original-index permutation, under the same complete
    /// header-ownership proof used for duplication.
    private func rebaseMovedGeneratedNumberNames(_ reordered: inout [[String: Any]],
                                                 originalIndices: [Int]) throws {
        guard let numbered = try provenGeneratedNumberIndices() else { return }
        guard originalIndices.count == actions.count,
              Set(originalIndices) == Set(actions.indices) else {
            throw NativeStructureError.invalidGraph
        }
        let owners = Set(numbered)
        let positions = originalIndices.indices.filter { owners.contains(originalIndices[$0]) }
        try rebaseGeneratedNumberNames(&reordered, at: positions)
    }

    private func rebaseGeneratedNumberNames(_ reordered: inout [[String: Any]],
                                            at positions: [Int]) throws {
        func label(_ value: Int) -> String { value == 0 ? "Number" : "Number" + String(value) }
        var renamed: [String: (old: String, new: String)] = [:]
        for (number, index) in positions.enumerated() {
            var params = try Self.parameters(reordered[index])
            guard let uuid = params["UUID"] as? String,
                  let old = params["CustomOutputName"] as? String else {
                throw NativeStructureError.invalidGraph
            }
            let new = label(number)
            if old != new {
                renamed[uuid.lowercased()] = (old, new)
                params["CustomOutputName"] = new
                reordered[index]["WFWorkflowActionParameters"] = params
            }
        }
        func references(_ value: Any, isActionParameters: Bool = false) throws -> Any {
            if let dictionary = value as? [String: Any] {
                var result: [String: Any] = [:]
                for (key, item) in dictionary { result[key] = try references(item) }
                if !isActionParameters, let id = try Self.actionOutputUUID(dictionary),
                   let replacement = renamed[id], let name = dictionary["OutputName"] {
                    guard let name = name as? String, name == replacement.old else {
                        throw NativeStructureError.invalidGraph
                    }
                    result["OutputName"] = replacement.new
                }
                return result
            }
            if let list = value as? [Any] { return try list.map { try references($0) } }
            return value
        }
        for index in reordered.indices where reordered[index]["WFWorkflowActionParameters"] != nil {
            reordered[index]["WFWorkflowActionParameters"] = try references(
                Self.parameters(reordered[index]), isActionParameters: true)
        }
    }

    private func sourceRegion(_ index: Int) throws -> (range: Range<Int>, indent: [UInt8]) {
        if let group = groupRegions[index] { return (group.range, group.indent) }
        return try line(index)
    }

    private func line(_ index: Int) throws -> (range: Range<Int>, indent: [UInt8]) {
        guard let origin = origins[index], origin.start >= 0,
              origin.end <= sourceBytes.count, origin.start < origin.end else {
            throw NativeStructureError.unsafeSource
        }
        let start = sourceBytes[..<origin.start].lastIndex(of: 10).map { $0 + 1 } ?? 0
        let indent = Array(sourceBytes[start..<origin.start])
        guard indent.allSatisfy({ $0 == 32 || $0 == 9 }) else { throw NativeStructureError.unsafeSource }
        // Require a whole statement and line ending; never move partial expressions.
        guard String(bytes: sourceBytes[origin.start..<origin.end], encoding: .utf8) != nil,
              let newline = sourceBytes[origin.end...].firstIndex(of: 10) else {
            throw NativeStructureError.unsafeSource
        }
        let suffix = sourceBytes[origin.end..<newline].drop(while: { $0 == 32 || $0 == 9 || $0 == 13 })
        guard suffix.isEmpty || suffix.starts(with: [47, 47]) else {
            throw NativeStructureError.unsafeSource
        }
        let range = start..<(newline + 1)
        guard !origins.values.contains(where: {
            $0.index != index && range.overlaps($0.start..<$0.end)
        }) else { throw NativeStructureError.unsafeSource }
        return (range, indent)
    }

    private func decodeSource(_ bytes: [UInt8]) throws -> String {
        var resultBytes = bytes
        if !hadTrailingNewline, resultBytes.last == 10 {
            resultBytes.removeLast()
            if resultBytes.last == 13 { resultBytes.removeLast() }
        }
        guard let result = String(bytes: resultBytes, encoding: .utf8) else { throw NativeStructureError.unsafeSource }
        return result
    }

    private static func digest(_ data: Data) -> String {
        SHA256.hash(data: data).map { String(format: "%02x", $0) }.joined()
    }

    private static func read(_ data: Data) throws -> [String: Any] {
        guard let root = try PropertyListSerialization.propertyList(from: data, options: [], format: nil) as? [String: Any] else {
            throw NativeStructureError.invalidGraph
        }
        return root
    }

    private static func actionArray(_ root: [String: Any]) throws -> [[String: Any]] {
        guard let actions = root["WFWorkflowActions"] as? [[String: Any]] else {
            throw NativeStructureError.invalidGraph
        }
        return actions
    }

    private static func identifier(_ action: [String: Any]) throws -> String {
        guard let id = action["WFWorkflowActionIdentifier"] as? String, !id.isEmpty else {
            throw NativeStructureError.invalidGraph
        }
        return id
    }

    private static func parameters(_ action: [String: Any]) throws -> [String: Any] {
        if action["WFWorkflowActionParameters"] == nil { return [:] }
        guard let params = action["WFWorkflowActionParameters"] as? [String: Any] else {
            throw NativeStructureError.invalidGraph
        }
        return params
    }

    /// Type is the actual shared codec discriminator. Both a bare typed Value
    /// and a Value nested in WFTextTokenAttachment or WFTextTokenString are
    /// genuine wire forms. A key named OutputUUID alone is ordinary data.
    private static func actionOutputUUID(_ dictionary: [String: Any]) throws -> String? {
        guard dictionary["Type"] as? String == "ActionOutput" else { return nil }
        guard let raw = dictionary["OutputUUID"] as? String, UUID(uuidString: raw) != nil else {
            throw NativeStructureError.invalidGraph
        }
        return raw.lowercased()
    }

    private static func outputReferences(_ value: Any, isActionParameters: Bool = false) throws -> Set<String> {
        if let dictionary = value as? [String: Any] {
            var result = Set<String>()
            // The action parameter container owns UUID/GroupingIdentifier;
            // it is not itself a reference token merely because of field names.
            if !isActionParameters, let id = try actionOutputUUID(dictionary) {
                result.insert(id)
            }
            for item in dictionary.values {
                result.formUnion(try outputReferences(item))
            }
            return result
        }
        if let array = value as? [Any] {
            var result = Set<String>()
            for item in array { result.formUnion(try outputReferences(item)) }
            return result
        }
        return []
    }

    private static func canonical(_ root: [String: Any]) throws -> NativeWireValue {
        let actions = try actionArray(root)
        var outputIDs: [String: Int] = [:]
        var groupIDs: [String: Int] = [:]
        for (index, action) in actions.enumerated() {
            let params = try parameters(action)
            if let raw = params["UUID"] {
                guard let id = raw as? String, UUID(uuidString: id) != nil,
                      outputIDs.updateValue(index, forKey: id.lowercased()) == nil else {
                    throw NativeStructureError.invalidGraph
                }
            }
            if let raw = params["GroupingIdentifier"] {
                guard let id = raw as? String, !id.isEmpty else { throw NativeStructureError.invalidGraph }
                if groupIDs[id] == nil { groupIDs[id] = index }
            }
        }
        func value(_ item: Any, actionIndex: Int? = nil,
                   isAction: Bool = false, isActionParameters: Bool = false) throws -> NativeWireValue {
            if let s = item as? String { return .string(Data(s.utf8)) }
            if let n = item as? NSNumber {
                if CFGetTypeID(n) == CFBooleanGetTypeID() { return .bool(n.boolValue) }
                let kind = String(cString: n.objCType)
                if ["f", "d"].contains(kind) {
                    guard n.doubleValue.isFinite else { throw NativeStructureError.invalidGraph }
                    return .real(n.doubleValue.bitPattern)
                }
                return .integer(n.stringValue)
            }
            if let data = item as? Data { return .data(data) }
            if let date = item as? Date { return .date(date.timeIntervalSinceReferenceDate.bitPattern) }
            if let dict = item as? [String: Any] {
                let reference: String?
                if isAction || isActionParameters || actionIndex == nil {
                    reference = nil
                } else {
                    reference = try actionOutputUUID(dict)
                }
                return .dictionary(try dict.keys.sorted().map { key in
                    let content: NativeWireValue
                    if isActionParameters && key == "UUID" {
                        guard let id = dict[key] as? String, let index = outputIDs[id.lowercased()] else {
                            throw NativeStructureError.invalidGraph
                        }
                        content = .outputID(index)
                    } else if isActionParameters && key == "GroupingIdentifier" {
                        guard let id = dict[key] as? String, let index = groupIDs[id] else {
                            throw NativeStructureError.invalidGraph
                        }
                        content = .groupID(index)
                    } else if key == "OutputUUID", let reference {
                        guard let index = outputIDs[reference] else { throw NativeStructureError.invalidGraph }
                        if let actionIndex, index >= actionIndex { throw NativeStructureError.invalidGraph }
                        content = .outputID(index)
                    } else {
                        content = try value(dict[key]!, actionIndex: actionIndex,
                                            isActionParameters: isAction && key == "WFWorkflowActionParameters")
                    }
                    return NativeWireEntry(key: Data(key.utf8), value: content)
                })
            }
            if let list = item as? [Any] {
                return .array(try list.map { try value($0, actionIndex: actionIndex) })
            }
            throw NativeStructureError.invalidGraph
        }
        return .dictionary(try root.keys.sorted().map { key in
            let content: NativeWireValue
            if key == "WFWorkflowActions" {
                content = .array(try actions.enumerated().map {
                    try value($0.element, actionIndex: $0.offset, isAction: true)
                })
            } else {
                content = try value(root[key]!)
            }
            return NativeWireEntry(key: Data(key.utf8), value: content)
        })
    }
}

fileprivate struct NativeWireEntry: Equatable {
    let key: Data
    let value: NativeWireValue
}
fileprivate indirect enum NativeWireValue: Equatable {
    case dictionary([NativeWireEntry])
    case array([NativeWireValue])
    case string(Data)
    case data(Data)
    case bool(Bool)
    case integer(String)
    case real(UInt64)
    case date(UInt64)
    case outputID(Int)
    case groupID(Int)
}
