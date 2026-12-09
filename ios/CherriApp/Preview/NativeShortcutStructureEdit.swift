import Foundation
import CryptoKit
import CoreFoundation

enum NativeStructureOperation: Equatable, Sendable {
    case move(Int, relativeTo: Int, after: Bool)
    case moveTo(Int, boundary: NativeStructureInsertionBoundary)
    case remove(Int)
    case duplicate(Int)
    case moveSelection([Int], boundary: NativeStructureInsertionBoundary)
    case removeSelection([Int])
    case duplicateSelection([Int])

    var isRemoval: Bool {
        switch self {
        case .remove, .removeSelection: return true
        default: return false
        }
    }
}

/// Explicit document boundaries distinguish dropping beside a group from
/// entering one of its branches. Indices belong to the same compiled revision.
enum NativeStructureInsertionBoundary: Equatable, Sendable {
    case before(Int)
    case after(Int)
    case inside(Int, branch: Int, atEnd: Bool)
    case end
}

enum NativeStructureError: LocalizedError {
    case unsupported, invalidGraph, stale, unsafeSource, changedGraph

    var errorDescription: String? {
        switch self {
        case .unsupported: return "This action has no supported structural source origin."
        case .invalidGraph: return "The shortcut has an unsupported control-flow or reference structure."
        case .stale: return "The preview is out of date. Build the current source first."
        case .unsafeSource: return "This edit would not preserve the authored source. Use the code editor instead."
        case .changedGraph: return NativeInteractionText.text("The rebuilt shortcut differs from the requested action graph. The preview was not updated.")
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
        let statement: Range<Int>?

        init(index: Int, identifier: String, start: Int, end: Int,
             statement: Range<Int>? = nil) {
            self.index = index
            self.identifier = identifier
            self.start = start
            self.end = end
            self.statement = statement
        }
    }
    struct Plan {
        let source: String?
        let candidatePlist: Data
        /// Old action index at each new position; nil denotes a new wrapper or
        /// duplicate. Document identity is retained without matching values.
        let identityOrder: [Int?]
        fileprivate let expected: NativeWireValue

        func verify(_ rebuilt: Data) throws {
            guard try NativeShortcutStructureEditor.canonical(NativeShortcutStructureEditor.read(rebuilt)) == expected else {
                throw NativeStructureError.changedGraph
            }
        }
    }

    struct InsertionPlan {
        let source: String
        fileprivate let resolve: (Data) throws -> [Int?]

        func identityOrder(for rebuilt: Data) throws -> [Int?] { try resolve(rebuilt) }
        func verify(_ rebuilt: Data) throws { _ = try resolve(rebuilt) }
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
        let bytes = Array(compiled.sourceRequest.source.utf8)
        let mappedOrigins = try map.entries.map { entry -> Origin in
            var statement: Range<Int>?
            if let authored = entry.statement {
                guard map.version == 3, entry.function == nil,
                      authored.start >= 0, authored.start <= entry.callStart,
                      entry.callStart < entry.callEnd, entry.callEnd <= authored.end,
                      authored.end <= bytes.count,
                      bytes[authored.start] & 0xc0 != 0x80,
                      authored.end == bytes.count || bytes[authored.end] & 0xc0 != 0x80 else {
                    throw NativeStructureError.stale
                }
                statement = authored.start..<authored.end
            }
            return Origin(index: entry.actionIndex, identifier: entry.actionIdentifier,
                          start: entry.callStart, end: entry.callEnd, statement: statement)
        }
        try self.init(plist: compiled.plist, source: compiled.sourceRequest.source,
                      mode: compiled.actualMode, origins: mappedOrigins, sourceRequired: true,
                       parameterOnlyIndices: Set(map.entries.filter { $0.function != nil }.map(\.actionIndex)),
                       parameterOnlyDeclarations: functionDeclarations,
                       requiresControlOrigin: map.version == 3)
    }

    /// Metadata edits use the same bound source snapshot and complete workflow
    /// oracle as structural edits. This plist is an expectation only; the app
    /// publishes source and adopts only an independently rebuilt compiler result.
    static func planWorkflowMetadata(_ edit: ShortcutPreviewEdit, compiled: CompiledShortcut,
                                     current: CherriEditorBuildRequest) throws -> Plan {
        let original = try Self(compiled: compiled)
        let settings = try NativeWorkflowSourceSettings(compiled: compiled, workflow: original.root)
        let change = try settings.change(edit, current: current)
        var expectedRoot = original.root
        expectedRoot["WFWorkflowTypes"] = change.workflowTypes
        if change.changesQuickActionSurfaces {
            if let surfaces = change.quickActionSurfaces, !surfaces.isEmpty {
                expectedRoot["WFQuickActionSurfaces"] = surfaces
            } else {
                expectedRoot.removeValue(forKey: "WFQuickActionSurfaces")
            }
        }
        return Plan(source: change.source,
                    candidatePlist: try PropertyListSerialization.data(fromPropertyList: expectedRoot,
                                                                       format: .xml, options: 0),
                    identityOrder: original.actions.indices.map(Optional.some),
                    expected: try Self.canonical(expectedRoot))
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
                 parameterOnlyDeclarations: [Range<Int>] = [], requiresControlOrigin: Bool = false) throws {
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
            if let statement = origin.statement {
                guard statement.lowerBound >= 0, statement.lowerBound <= origin.start,
                      statement.upperBound >= origin.end, statement.upperBound <= source.utf8.count else {
                    throw NativeStructureError.stale
                }
            }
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
            if requiresControlOrigin {
                guard let statement = unique[start]?.statement,
                      let authored = NativeStructureSourceRegion.authored(kind: kind, statement: statement, bytes: bytes),
                      members.allSatisfy({ authored.range.lowerBound <= $0.start && $0.end <= authored.range.upperBound }),
                      unique.values.allSatisfy({
                          !authored.range.overlaps($0.start..<$0.end) || range.contains($0.index)
                      }) else { continue }
                groupRegions[start] = authored
                continue
            }
            // Older and graph-only callers keep their bounded lexical proof.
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
        // A directly authored call may materialize nested input expressions.
        // Retain only contiguous, unmapped, same-scope producers whose outputs
        // are used exclusively by this statement. They are never independent
        // draggable actions; exact source and the full rebuilt graph still
        // have to agree with the entire atomic region.
        if mode == "v2" {
            let refs = try actions.map { try Self.outputReferences(Self.parameters($0), isActionParameters: true) }
            for index in unique.keys.sorted() where unique[index]?.statement != nil && ordinary.contains(index) {
                var start = index
                while start > 0 {
                    let prior = start - 1
                    guard unique[prior] == nil, ordinary.contains(prior),
                          scopes[prior] == scopes[index],
                          let uuid = try Self.parameters(actions[prior])["UUID"] as? String else { break }
                    let users = refs.indices.filter { refs[$0].contains(uuid.lowercased()) }
                    guard !users.isEmpty, users.allSatisfy({ (start...index).contains($0) }) else { break }
                    start = prior
                }
                ranges[index] = start..<(index + 1)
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
        if groupRegions[index] != nil { return true }
        guard ordinary.contains(index) else { return false }
        return (try? line(index)) != nil
    }

    func canDuplicate(_ index: Int) -> Bool {
        guard canEdit(index), let range = ranges[index] else { return false }
        if range.count > 1, groupRegions[index] != nil {
            // A group is duplicated as one exact authored region, including
            // branches and any exclusively owned generated header values.
            return true
        }
        guard ordinary.contains(index),
              let params = try? Self.parameters(actions[index]),
              params["CustomOutputName"] == nil else { return false }
        // UUID-producing statements require authored source and a subsequent
        // compiler proof. Keep the legacy graph-only contract unchanged.
        return params["UUID"] == nil || mode == "v2" || sourceRequired
    }

    /// Selection remains a source region, never a second workflow. Whole groups
    /// absorb their selected descendants. Separate statements must be adjacent
    /// siblings in both the native graph and the authored source.
    private struct SelectionRegion {
        let roots: [Int]
        let native: Range<Int>
        let source: (range: Range<Int>, indent: [UInt8])?
        let scope: [Frame]
    }

    private func selectionRegion(_ indices: [Int]) throws -> SelectionRegion {
        guard !indices.isEmpty, Set(indices).count == indices.count,
              indices.allSatisfy(canEdit) else { throw NativeStructureError.unsupported }
        let ordered = indices.sorted {
            let lhs = ranges[$0]!, rhs = ranges[$1]!
            return lhs.lowerBound == rhs.lowerBound ? lhs.upperBound > rhs.upperBound
                : lhs.lowerBound < rhs.lowerBound
        }
        var roots: [Int] = []
        for index in ordered {
            let range = ranges[index]!
            if let previous = roots.last, let outer = ranges[previous] {
                if outer.lowerBound <= range.lowerBound, outer.upperBound >= range.upperBound { continue }
                guard outer.upperBound == range.lowerBound, scopes[previous] == scopes[index] else {
                    throw NativeStructureError.unsupported
                }
            }
            roots.append(index)
        }
        guard let first = roots.first, let last = roots.last,
              let beginning = ranges[first], let end = ranges[last] else {
            throw NativeStructureError.unsupported
        }
        var source: (range: Range<Int>, indent: [UInt8])?
        if mode == "v2" || sourceRequired {
            let regions = try roots.map(sourceRegion)
            for (left, right) in zip(regions, regions.dropFirst()) {
                guard left.range.upperBound <= right.range.lowerBound, left.indent == right.indent,
                      let gap = String(bytes: sourceBytes[left.range.upperBound..<right.range.lowerBound],
                                       encoding: .utf8),
                      gap.split(separator: "\n", omittingEmptySubsequences: false).allSatisfy({
                          let line = $0.trimmingCharacters(in: .whitespacesAndNewlines)
                          return line.isEmpty || line.hasPrefix("//")
                      }) else { throw NativeStructureError.unsafeSource }
            }
            source = (regions[0].range.lowerBound..<regions[regions.count - 1].range.upperBound,
                      regions[0].indent)
        }
        return SelectionRegion(roots: roots, native: beginning.lowerBound..<end.upperBound,
                               source: source, scope: scopes[first])
    }

    func canEditSelection(_ indices: [Int]) -> Bool {
        (try? selectionRegion(indices)) != nil
    }

    func canDuplicateSelection(_ indices: [Int]) -> Bool {
        guard let selected = try? selectionRegion(indices) else { return false }
        return selected.roots.allSatisfy(canDuplicate)
    }

    func neighbor(ofSelection indices: [Int], after: Bool) -> Int? {
        guard let selected = try? selectionRegion(indices) else { return nil }
        let candidates = ranges.keys.filter {
            scopes[$0] == selected.scope && canEdit($0)
                && (after ? ranges[$0]!.lowerBound >= selected.native.upperBound
                    : ranges[$0]!.upperBound <= selected.native.lowerBound)
        }
        return after ? candidates.min() : candidates.max()
    }

    func neighbor(of index: Int, after: Bool) -> Int? {
        guard canEdit(index), let range = ranges[index] else { return nil }
        let candidates = ranges.keys.filter {
            $0 != index && scopes[$0] == scopes[index] && canEdit($0)
                && (after ? $0 >= range.upperBound : $0 < index)
        }
        return after ? candidates.min() : candidates.max()
    }

    /// Row hit testing chooses before/after by pointer location. Group markers
    /// resolve to actual branches, including an empty branch with proven source.
    func insertionBoundary(at actionIndex: Int, after: Bool) -> NativeStructureInsertionBoundary? {
        guard actions.indices.contains(actionIndex), let values = try? Self.parameters(actions[actionIndex]) else { return nil }
        let boundary: NativeStructureInsertionBoundary
        if let mode = (values["WFControlFlowMode"] as? NSNumber)?.intValue,
           let id = values["GroupingIdentifier"] as? String,
           let opener = ranges.keys.first(where: {
               guard ranges[$0]!.count > 1, let p = try? Self.parameters(actions[$0]) else { return false }
               return (p["WFControlFlowMode"] as? NSNumber)?.intValue == 0 && p["GroupingIdentifier"] as? String == id
           }) {
            switch mode {
            case 0:
                let firstBranch = (try? Self.identifier(actions[opener])) == "is.workflow.actions.choosefrommenu" ? 1 : 0
                boundary = after ? .inside(opener, branch: firstBranch, atEnd: false) : .before(opener)
            case 1:
                guard let previous = scopes[actionIndex].last?.branch else { return nil }
                boundary = .inside(opener, branch: after ? previous + 1 : previous, atEnd: !after)
            case 2:
                guard let last = scopes[actionIndex].last?.branch else { return nil }
                boundary = after ? .after(opener) : .inside(opener, branch: last, atEnd: true)
            default: return nil
            }
        } else {
            boundary = after ? .after(actionIndex) : .before(actionIndex)
        }
        return (try? insertionPoint(boundary)) == nil ? nil : boundary
    }

    private struct InsertionPoint {
        let action: Int
        let byte: Int?
        let scope: [Frame]
        let indent: [UInt8]?
    }

    private func insertionPoint(_ boundary: NativeStructureInsertionBoundary) throws -> InsertionPoint {
        switch boundary {
        case .end:
            guard sourceRequired else { throw NativeStructureError.unsupported }
            var index = actions.count
            // Only V2's unmapped, empty fallthrough boundary is kept after
            // appended source. An authored Nothing remains at its source order.
            if mode == "v2", let last = actions.last, origins[index - 1] == nil,
               try Self.identifier(last) == "is.workflow.actions.nothing", try Self.parameters(last).isEmpty {
                index -= 1
            }
            return InsertionPoint(action: index, byte: sourceBytes.count, scope: [], indent: [])
        case .before(let target), .after(let target):
            guard canEdit(target), let range = ranges[target] else { throw NativeStructureError.unsupported }
            let after: Bool
            if case .after = boundary { after = true } else { after = false }
            let region: (range: Range<Int>, indent: [UInt8])?
            if mode == "v2" || sourceRequired { region = try sourceRegion(target) }
            else { region = nil }
            return InsertionPoint(action: after ? range.upperBound : range.lowerBound,
                                  byte: region.map { after ? $0.range.upperBound : $0.range.lowerBound },
                                  scope: scopes[target], indent: region?.indent)
        case .inside(let opener, let requestedBranch, let atEnd):
            guard mode == "v2", sourceRequired, canEdit(opener),
                  let region = groupRegions[opener], let range = ranges[opener],
                  let id = try Self.parameters(actions[opener])["GroupingIdentifier"] as? String else {
                throw NativeStructureError.unsupported
            }
            let isMenu = try Self.identifier(actions[opener]) == "is.workflow.actions.choosefrommenu"
            guard requestedBranch >= (isMenu ? 1 : 0) else { throw NativeStructureError.unsupported }
            var branch = 0, start = opener + 1
            var branches: [Range<Int>] = []
            for index in (opener + 1)..<range.upperBound {
                let p = try Self.parameters(actions[index])
                guard p["GroupingIdentifier"] as? String == id,
                      let mode = (p["WFControlFlowMode"] as? NSNumber)?.intValue else { continue }
                if mode == 1 || mode == 2 {
                    branches.append(start..<index)
                    branch += 1
                    start = index + 1
                }
            }
            guard branches.indices.contains(requestedBranch), branch == branches.count else {
                throw NativeStructureError.unsupported
            }
            let native = branches[requestedBranch]
            let byte = try NativeStructureInsertionRegion.byteOffset(
                in: region, branch: requestedBranch, branchCount: branches.count,
                atEnd: atEnd, source: sourceBytes)
            return InsertionPoint(action: atEnd ? native.upperBound : native.lowerBound,
                                  byte: byte, scope: scopes[opener] + [Frame(id: id, branch: requestedBranch)],
                                  indent: nil)
        }
    }

    /// Bind restored view identity to the exact original complete graph, with
    /// the same UUID normalization and reference checks as structural plans.
    func originalGraphVerifier() throws -> (Data) throws -> Void {
        let expected = try Self.canonical(root)
        return { rebuilt in
            guard try Self.canonical(Self.read(rebuilt)) == expected else {
                throw NativeStructureError.changedGraph
            }
        }
    }

    /// Insert an exact shared-catalog snippet at an authenticated source boundary.
    /// Existing source bytes and literal contents are never reformatted.
    func planInsertion(_ snippet: String, boundary: NativeStructureInsertionBoundary) throws -> InsertionPlan {
        guard sourceRequired, !snippet.isEmpty, !snippet.utf8.contains(0) else {
            throw NativeStructureError.unsupported
        }
        let destination = try insertionPoint(boundary)
        guard let requestedByte = destination.byte else { throw NativeStructureError.unsafeSource }
        let original = Array(try decodeSource(sourceBytes).utf8)
        guard requestedByte <= sourceBytes.count else { throw NativeStructureError.unsafeSource }
        let offset = min(requestedByte, original.count)
        guard offset == original.count || original[offset] & 0xc0 != 0x80 else {
            throw NativeStructureError.unsafeSource
        }
        let newline: [UInt8]
        if let first = original.firstIndex(of: 10), first > 0, original[first - 1] == 13 { newline = [13, 10] }
        else { newline = [10] }
        var indent = destination.indent ?? []
        if case .inside(let opener, _, _) = boundary {
            let existing = ranges.keys.sorted().first {
                scopes[$0] == destination.scope && canEdit($0) && (try? sourceRegion($0)) != nil
            }
            if let existing { indent = try sourceRegion(existing).indent }
            else if let group = groupRegions[opener] {
                indent = group.indent + (group.indent.contains(9) ? [9] : [32, 32, 32, 32])
            }
        }
        var addition: [UInt8] = []
        if offset == original.count, !original.isEmpty, original.last != 10 { addition += newline }
        addition += indent + Array(snippet.utf8)
        if (offset < original.count || hadTrailingNewline), addition.last != 10 { addition += newline }
        var result = original
        result.insert(contentsOf: addition, at: offset)
        guard let source = String(bytes: result, encoding: .utf8) else { throw NativeStructureError.unsafeSource }

        // The original compiler determines the inserted action count. After it
        // completes, removing only that native interval must recover every old
        // action, reference and group. Workflow metadata may legitimately change
        // through an authored catalog syntax snippet.
        let expected = try Self.canonical(["WFWorkflowActions": actions])
        let numbered = try provenGeneratedNumberIndices()
        return InsertionPlan(source: source, resolve: { rebuilt in
            let rebuiltRoot = try Self.read(rebuilt)
            _ = try Self.canonical(rebuiltRoot)
            let rebuiltActions = try Self.actionArray(rebuiltRoot)
            let count = rebuiltActions.count - actions.count
            guard count >= 0, destination.action <= actions.count,
                  destination.action + count <= rebuiltActions.count else {
                throw NativeStructureError.changedGraph
            }
            var retained = rebuiltActions
            retained.removeSubrange(destination.action..<(destination.action + count))
            if let numbered { try rebaseGeneratedNumberNames(&retained, at: numbered) }
            guard try Self.canonical(["WFWorkflowActions": retained]) == expected else {
                throw NativeStructureError.changedGraph
            }
            return (0..<destination.action).map { Optional($0) }
                + Array(repeating: nil, count: count)
                + (destination.action..<actions.count).map { Optional($0) }
        })
    }

    /// A definition is visible at the destination only when original source,
    /// native order and lexical control scope independently agree. This admits
    /// explicit captured inputs without admitting sibling/forward definitions,
    /// function-only maps, unknown generated outputs or implicit Previous.
    private func dominatingAuthoredInputs(before nativeIndex: Int, sourceByte: Int,
                                          scope: [Frame], excluding moved: Range<Int>) throws -> Set<String> {
        var result = Set<String>()
        var referenced = Set<String>()
        for index in moved {
            referenced.formUnion(try Self.outputReferences(Self.parameters(actions[index]), isActionParameters: true))
        }
        for (index, origin) in origins {
            guard !moved.contains(index), index < nativeIndex,
                  origin.statement != nil, ordinary.contains(index),
                  !parameterOnlyIndices.contains(index), canEdit(index),
                  scopes[index].count <= scope.count,
                  Array(scope.prefix(scopes[index].count)) == scopes[index],
                  try sourceRegion(index).range.upperBound <= sourceByte,
                  let uuid = try Self.parameters(actions[index])["UUID"] as? String,
                  UUID(uuidString: uuid) != nil, referenced.contains(uuid.lowercased()) else { continue }
            result.insert(uuid.lowercased())
        }
        return result
    }

    private func planMove(_ index: Int, boundary: NativeStructureInsertionBoundary) throws -> Plan {
        try planMoveSelection([index], boundary: boundary)
    }

    private func planMoveSelection(_ indices: [Int], boundary: NativeStructureInsertionBoundary) throws -> Plan {
        let selected = try selectionRegion(indices)
        let moved = selected.native
        let destination = try insertionPoint(boundary)
        guard destination.action < moved.lowerBound || destination.action > moved.upperBound else {
            // Includes exact no-op boundaries and moving a parent into itself.
            throw NativeStructureError.unsupported
        }
        let crossesScope = selected.scope != destination.scope
        if crossesScope {
            guard mode == "v2", sourceRequired else { throw NativeStructureError.unsupported }
            guard let destinationByte = destination.byte else { throw NativeStructureError.unsafeSource }
            let inputs = try dominatingAuthoredInputs(before: destination.action, sourceByte: destinationByte,
                                                      scope: destination.scope, excluding: moved)
            try NativeStructureTransferSafety.requireClosedRegion(actions, range: moved, dominatingInputs: inputs)
        }
        var reordered = actions
        let slice = Array(reordered[moved])
        reordered.removeSubrange(moved)
        let offset = destination.action > moved.lowerBound ? destination.action - moved.count : destination.action
        reordered.insert(contentsOf: slice, at: offset)
        var originalIndices = Array(actions.indices)
        let movedIndices = Array(originalIndices[moved])
        originalIndices.removeSubrange(moved)
        originalIndices.insert(contentsOf: movedIndices, at: offset)
        try rebaseMovedGeneratedNumberNames(&reordered, originalIndices: originalIndices)
        var updatedSource: String?
        if mode == "v2" || sourceRequired {
            guard let region = selected.source, let targetByte = destination.byte,
                  targetByte < region.range.lowerBound || targetByte > region.range.upperBound,
                  (destination.action < moved.lowerBound) == (targetByte < region.range.lowerBound),
                  crossesScope || destination.indent == nil || region.indent == destination.indent else {
                throw NativeStructureError.unsafeSource
            }
            let block = Array(sourceBytes[region.range])
            var bytes = sourceBytes
            bytes.removeSubrange(region.range)
            let insertion = targetByte > region.range.lowerBound ? targetByte - region.range.count : targetByte
            bytes.insert(contentsOf: block, at: insertion)
            updatedSource = try decodeSource(bytes)
        }
        var expectedRoot = root
        expectedRoot["WFWorkflowActions"] = reordered
        let expected = try Self.canonical(expectedRoot)
        let plist = try PropertyListSerialization.data(fromPropertyList: expectedRoot, format: .binary, options: 0)
        return Plan(source: updatedSource, candidatePlist: plist,
                    identityOrder: originalIndices.map(Optional.some), expected: expected)
    }

    func plan(_ operation: NativeStructureOperation) throws -> Plan {
        var reordered = actions
        var identityOrder = actions.indices.map { Optional($0) }
        var updatedSource: String?
        switch operation {
        case .move(let index, let target, let after):
            return try planMove(index, boundary: after ? .after(target) : .before(target))
        case .moveTo(let index, let boundary):
            return try planMove(index, boundary: boundary)
        case .moveSelection(let indices, let boundary):
            return try planMoveSelection(indices, boundary: boundary)
        case .remove(let index):
            return try plan(.removeSelection([index]))
        case .duplicate(let index):
            return try plan(.duplicateSelection([index]))
        case .removeSelection(let indices):
            let selected = try selectionRegion(indices)
            let range = selected.native
            reordered.removeSubrange(range)
            identityOrder.removeSubrange(range)
            if let numbered = try provenGeneratedNumberIndices() {
                let retained = numbered.filter { !range.contains($0) }.map {
                    $0 >= range.upperBound ? $0 - range.count : $0
                }
                try rebaseGeneratedNumberNames(&reordered, at: retained)
            }
            if mode == "v2" || sourceRequired {
                var bytes = sourceBytes
                guard let region = selected.source else { throw NativeStructureError.unsafeSource }
                bytes.removeSubrange(region.range)
                updatedSource = try decodeSource(bytes)
            }
        case .duplicateSelection(let indices):
            let selected = try selectionRegion(indices)
            guard selected.roots.allSatisfy(canDuplicate) else { throw NativeStructureError.unsupported }
            let range = selected.native
            reordered.insert(contentsOf: try duplicatedActions(in: range), at: range.upperBound)
            identityOrder.insert(contentsOf: Array(repeating: nil, count: range.count), at: range.upperBound)
            try rebaseGeneratedNumberNames(&reordered, duplicating: range)
            if mode == "v2" || sourceRequired {
                guard let source = selected.source else { throw NativeStructureError.unsafeSource }
                let region = source.range
                var bytes = sourceBytes
                bytes.insert(contentsOf: Array(sourceBytes[region]), at: region.upperBound)
                updatedSource = try decodeSource(bytes)
            }
        }
        var expectedRoot = root
        expectedRoot["WFWorkflowActions"] = reordered
        let expected = try Self.canonical(expectedRoot)
        let plist = try PropertyListSerialization.data(fromPropertyList: expectedRoot, format: .binary, options: 0)
        return Plan(source: updatedSource, candidatePlist: plist, identityOrder: identityOrder, expected: expected)
    }

    /// The new wrapper is compiled independently by the original bridge.
    /// Keep the complete selected source region and the original graph;
    /// insert only that closed template's prefix/end actions.
    func planWrapping(_ index: Int, header: String, prefix: [[String: Any]],
                      suffix: [[String: Any]], generatedNumberPositions: [Int]) throws -> Plan {
        try planWrapping([index], openingLines: [header], closingLines: ["}"],
                         prefix: prefix, suffix: suffix,
                         generatedNumberPositions: generatedNumberPositions)
    }

    func planWrapping(_ indices: [Int], header: String, prefix: [[String: Any]],
                      suffix: [[String: Any]], generatedNumberPositions: [Int]) throws -> Plan {
        try planWrapping(indices, openingLines: [header], closingLines: ["}"],
                         prefix: prefix, suffix: suffix,
                         generatedNumberPositions: generatedNumberPositions)
    }

    /// Insert only newly authored delimiter lines. Existing payload bytes and
    /// the original full native graph proof stay unchanged.
    func planWrapping(_ index: Int, openingLines: [String], closingLines: [String],
                      prefix: [[String: Any]], suffix: [[String: Any]],
                      generatedNumberPositions: [Int]) throws -> Plan {
        try planWrapping([index], openingLines: openingLines, closingLines: closingLines,
                         prefix: prefix, suffix: suffix, generatedNumberPositions: generatedNumberPositions)
    }

    struct PreparedWrappingSource {
        let source: String
        fileprivate let selected: Range<Int>
        fileprivate let generatedNumbers: [Int]?
    }

    /// Author only the validated delimiters around the exact source-mapped
    /// payload. All origin, selection, scope, reference and Number-name guards
    /// run before publication; native template proof remains asynchronous.
    func prepareWrappingSource(_ indices: [Int], openingLines: [String], closingLines: [String],
                               introducesGeneratedNumber: Bool) throws -> PreparedWrappingSource {
        guard !openingLines.isEmpty, !closingLines.isEmpty,
              (openingLines + closingLines).allSatisfy({
                  !$0.utf8.contains(10) && !$0.utf8.contains(13)
              }) else { throw NativeStructureError.unsafeSource }
        guard mode == "v2", sourceRequired else { throw NativeStructureError.unsupported }
        let selection = try selectionRegion(indices)
        guard let region = selection.source else { throw NativeStructureError.unsafeSource }
        let selected = selection.native
        let inputs = try dominatingAuthoredInputs(before: selected.lowerBound, sourceByte: region.range.lowerBound,
                                                  scope: selection.scope, excluding: selected)
        try NativeStructureTransferSafety.requireClosedRegion(actions, range: selected, dominatingInputs: inputs)
        let generatedNumbers: [Int]?
        if introducesGeneratedNumber {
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
            generatedNumbers = originalNumbers ?? []
        } else {
            generatedNumbers = nil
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
        return PreparedWrappingSource(source: try decodeSource(bytes), selected: selected,
                                      generatedNumbers: generatedNumbers)
    }

    func planWrapping(_ indices: [Int], openingLines: [String], closingLines: [String],
                      prefix: [[String: Any]], suffix: [[String: Any]],
                      generatedNumberPositions: [Int]) throws -> Plan {
        let prepared = try prepareWrappingSource(indices, openingLines: openingLines, closingLines: closingLines,
                                                  introducesGeneratedNumber: !generatedNumberPositions.isEmpty)
        let selected = prepared.selected
        // Independent compiler requests can derive the same UUIDs for the
        // document and its wrapper template. Import only the wrapper-owned
        // identities; the retained document graph and its references stay exact.
        let wrapper = try actionsWithFreshIdentities(prefix + suffix)
        let wrapperPrefix = Array(wrapper.prefix(prefix.count))
        let wrapperSuffix = Array(wrapper.suffix(suffix.count))
        let originalGroups = Set(try actions.compactMap {
            try Self.parameters($0)["GroupingIdentifier"] as? String
        })
        let templateGroups = Set(try wrapper.compactMap {
            try Self.parameters($0)["GroupingIdentifier"] as? String
        })
        guard originalGroups.isDisjoint(with: templateGroups) else {
            throw NativeStructureError.invalidGraph
        }
        var reordered = Array(actions[..<selected.lowerBound]) + wrapperPrefix
            + Array(actions[selected]) + wrapperSuffix + Array(actions[selected.upperBound...])
        if !generatedNumberPositions.isEmpty {
            guard let originalNumbers = prepared.generatedNumbers else {
                throw NativeStructureError.unsafeSource
            }
            let shift = prefix.count + suffix.count
            var positions = originalNumbers.map {
                $0 < selected.lowerBound ? $0 :
                    ($0 < selected.upperBound ? $0 + prefix.count : $0 + shift)
            }
            positions += generatedNumberPositions.map { selected.lowerBound + $0 }
            try rebaseGeneratedNumberNames(&reordered, at: positions.sorted())
        }
        var expectedRoot = root
        expectedRoot["WFWorkflowActions"] = reordered
        let expected = try Self.canonical(expectedRoot)
        let plist = try PropertyListSerialization.data(fromPropertyList: expectedRoot,
                                                       format: .binary, options: 0)
        var identityOrder = (0..<selected.lowerBound).map { Optional($0) }
        identityOrder += Array(repeating: nil, count: prefix.count)
        identityOrder += selected.map { Optional($0) }
        identityOrder += Array(repeating: nil, count: suffix.count)
        identityOrder += (selected.upperBound..<actions.count).map { Optional($0) }
        return Plan(source: prepared.source, candidatePlist: plist, identityOrder: identityOrder, expected: expected)
    }

    /// This graph is only the expected result for verification. The app still
    /// recompiles the original source slice and publishes only that result.
    /// Remap owned identities and actual ActionOutput tokens; identity-named
    /// dictionary fields and references to actions outside the copy stay exact.
    private func duplicatedActions(in range: Range<Int>) throws -> [[String: Any]] {
        try actionsWithFreshIdentities(Array(actions[range]))
    }

    private func actionsWithFreshIdentities(_ imported: [[String: Any]]) throws -> [[String: Any]] {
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
        for action in imported {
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
        return try imported.map { action in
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
        let statement = origin.statement ?? (origin.start..<origin.end)
        let start = sourceBytes[..<statement.lowerBound].lastIndex(of: 10).map { $0 + 1 } ?? 0
        let indent = Array(sourceBytes[start..<statement.lowerBound])
        guard indent.allSatisfy({ $0 == 32 || $0 == 9 }) else { throw NativeStructureError.unsafeSource }
        // Require a whole statement and line ending; never move partial expressions.
        guard String(bytes: sourceBytes[statement], encoding: .utf8) != nil,
              let newline = sourceBytes[statement.upperBound...].firstIndex(of: 10) else {
            throw NativeStructureError.unsafeSource
        }
        let suffix = sourceBytes[statement.upperBound..<newline].drop(while: { $0 == 32 || $0 == 9 || $0 == 13 })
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
