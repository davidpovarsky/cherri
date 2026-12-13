import Foundation

/// A source-range adapter, not a second semantic parser. It never interprets
/// Cherri types or generates Apple wire values. The existing Cherri parser
/// validates every replacement and the compiler owns the rebuilt shortcut.
struct NativeSourceExpressionIndex {
    struct Region: Identifiable, Hashable, Sendable {
        enum Origin: Hashable, Sendable {
            case binding
            case argument(call: Range<Int>)
        }
        let label: String
        let context: String
        let range: Range<Int>
        let line: Int
        let origin: Origin
        var id: String { "\(range.lowerBound):\(range.upperBound)" }
    }

    struct Token {
        let range: Range<Int>
        let spelling: String
        let quoted: Bool
    }

    enum Failure: LocalizedError {
        case ambiguousSource, stale, invalidRange, invalidExpression, commentsInEntry, unresolvedDictionaryKey
        var errorDescription: String? {
            switch self {
            case .ambiguousSource: return "This source expression cannot be located unambiguously."
            case .stale: return "The script changed. Reopen its parameters before editing."
            case .invalidRange: return "The selected source range is no longer valid."
            case .invalidExpression: return "Enter a single valid Cherri expression."
            case .commentsInEntry: return "This entry contains comments. Edit its source to preserve them."
            case .unresolvedDictionaryKey:
                return "Use Source Expression to add an entry when a key cannot be resolved without evaluating the script."
            }
        }
    }

    let source: String
    let bytes: [UInt8]
    let tokens: [Token]
    let pairs: [Int: Int]
    let comments: [Range<Int>]

    init(_ source: String) throws {
        self.source = source
        let bytes = Array(source.utf8)
        self.bytes = bytes
        var scanner = Scanner(bytes: bytes)
        let result = try scanner.scan()
        tokens = result.tokens
        comments = result.comments
        var stack: [(String, Int)] = []
        var pairs: [Int: Int] = [:]
        for (index, token) in tokens.enumerated() where !token.quoted {
            switch token.spelling {
            case "(", "[", "{":
                stack.append((token.spelling, index))
                guard stack.count <= 256 else { throw Failure.ambiguousSource }
            case ")", "]", "}":
                let expected = token.spelling == ")" ? "(" : token.spelling == "]" ? "[" : "{"
                guard let opener = stack.popLast(), opener.0 == expected else {
                    throw Failure.ambiguousSource
                }
                pairs[opener.1] = index
            default: break
            }
        }
        guard stack.isEmpty else { throw Failure.ambiguousSource }
        self.pairs = pairs
    }

    func text(_ range: Range<Int>) -> String {
        String(decoding: bytes[range], as: UTF8.self)
    }

    func line(at offset: Int) -> Int {
        1 + bytes.prefix(offset).filter { $0 == 10 }.count
    }

    /// Enumerate actual authored expressions rather than pairing native rows
    /// heuristically with source statements. Catalog names are reused for
    /// action arguments; parameter labels are display metadata only.
    func regions(actionNames: Set<String>, labels: [String: [String]] = [:]) -> [Region] {
        var result: [Region] = []
        var seen = Set<Range<Int>>()
        func add(_ range: Range<Int>, label: String, context: String, origin: Region.Origin) {
            guard seen.insert(range).inserted else { return }
            result.append(Region(label: label, context: context, range: range,
                                 line: line(at: range.lowerBound), origin: origin))
        }
        for i in tokens.indices where !tokens[i].quoted {
            let token = tokens[i]
            if ["let", "var"].contains(token.spelling),
               i + 3 < tokens.count, Self.identifier(tokens[i+1].spelling),
               tokens[i+2].spelling == "=" {
                let start = i+3
                // A whole literal collection must finish the binding. A
                // suffix such as indexing/member access is not that literal.
                if ["[", "{"].contains(tokens[start].spelling),
                   let end = pairs[start], isStatementBoundary(after: end) {
                    add(tokens[start].range.lowerBound..<tokens[end].range.upperBound,
                        label: tokens[i+1].spelling, context: token.spelling, origin: .binding)
                }
            }
            guard Self.identifier(token.spelling), actionNames.contains(token.spelling),
                  i+1 < tokens.count, tokens[i+1].spelling == "(",
                  let end = pairs[i+1] else { continue }
            if i > 0, ["func", "fn", "function", "action", "macro", "type", "enum"].contains(tokens[i-1].spelling) {
                continue
            }
            let start = i > 1 && tokens[i-1].spelling == "." && Self.identifier(tokens[i-2].spelling) ? i-2 : i
            let call = tokens[start].range.lowerBound..<tokens[end].range.upperBound
            guard let arguments = segments(from: i+1, to: end) else { continue }
            for (position, segment) in arguments.enumerated() {
                var first = segment.lowerBound
                var label = labels[token.spelling].flatMap { $0.indices.contains(position) ? $0[position] : nil }
                    ?? "Argument \(position+1)"
                if first+1 < segment.upperBound, Self.identifier(tokens[first].spelling),
                   tokens[first+1].spelling == ":" {
                    label = tokens[first].spelling
                    first += 2
                }
                guard first < segment.upperBound else { continue }
                add(tokens[first].range.lowerBound..<tokens[segment.upperBound-1].range.upperBound,
                    label: label, context: text(tokens[start].range.lowerBound..<token.range.upperBound),
                    origin: .argument(call: call))
            }
        }
        return result.sorted { a, b in
            a.range.lowerBound == b.range.lowerBound
                ? a.range.upperBound > b.range.upperBound
                : a.range.lowerBound < b.range.lowerBound
        }
    }

    /// Only compiler-named, unique, top-level immutable literal bindings
    /// are candidates for a generated collection card. Generic output names,
    /// shadowed names, raw/native escape hatches and authored definitions
    /// have no reliable name-only provenance and stay in the source browser.
    func uniqueTopLevelCollectionBindings(in regions: [Region]) -> [Data: Region] {
        let unsafe = Set(["native", "raw", "rawAction", "action", "func", "fn", "function", "macro", "import"])
        guard !tokens.contains(where: { !$0.quoted && unsafe.contains($0.spelling) }) else { return [:] }
        let reserved = Set(["Dictionary", "List", "Text", "Number", "Result", "Variable"])
        var names: [Data: Int] = [:]
        var topLevel: [Int: String] = [:]
        var depth = 0
        for i in tokens.indices {
            let token = tokens[i]
            guard !token.quoted else { continue }
            if ["let", "var"].contains(token.spelling), i + 1 < tokens.count,
               Self.identifier(tokens[i + 1].spelling) {
                let name = tokens[i + 1].spelling
                names[Data(name.utf8), default: 0] += 1
                if token.spelling == "let", depth == 0, i + 3 < tokens.count,
                   tokens[i + 2].spelling == "=",
                   ["[", "{"].contains(tokens[i + 3].spelling) {
                    topLevel[tokens[i + 3].range.lowerBound] = name
                }
            }
            if ["(", "[", "{"].contains(token.spelling) { depth += 1 }
            if [")", "]", "}"].contains(token.spelling) { depth -= 1 }
        }
        var result: [Data: Region] = [:]
        for region in regions where region.origin == .binding {
            guard let name = topLevel[region.range.lowerBound] else { continue }
            let key = Data(name.utf8)
            guard key == Data(region.label.utf8),
                  names[key] == 1, !reserved.contains(name), !name.hasPrefix("_"),
                  result[key] == nil else { continue }
            result[key] = region
        }
        return result
    }

    private func isStatementBoundary(after index: Int) -> Bool {
        guard index+1 < tokens.count else { return true }
        let next = tokens[index+1]
        if [";", "}"].contains(next.spelling) { return true }
        // A next-line operator can still extend a binding. Do not guess.
        guard bytes[tokens[index].range.upperBound..<next.range.lowerBound].contains(10) else { return false }
        return Self.identifier(next.spelling) && !["as", "is", "in", "else"].contains(next.spelling)
    }

    static func identifier(_ s: String) -> Bool {
        guard let first = s.unicodeScalars.first,
              first == "_" || CharacterSet.letters.contains(first) else { return false }
        return s.unicodeScalars.dropFirst().allSatisfy {
            $0 == "_" || CharacterSet.alphanumerics.contains($0) || CharacterSet.nonBaseCharacters.contains($0)
        }
    }

    /// Split only at commas on this exact delimiter level; comments, strings
    /// and nested expressions remain untouched source slices.
    func segments(from open: Int, to close: Int) -> [Range<Int>]? {
        guard pairs[open] == close else { return nil }
        if open+1 == close { return [] }
        var result: [Range<Int>] = []
        var start = open+1, i = start
        while i < close {
            if let end = pairs[i] {
                guard end < close else { return nil }
                i = end+1
                continue
            }
            if !tokens[i].quoted && tokens[i].spelling == "," {
                guard start < i else { return nil }
                result.append(start..<i)
                start = i+1
            }
            i += 1
        }
        if start < close { result.append(start..<close) }
        return result
    }

    func topLevelColons(_ segment: Range<Int>) -> [Int] {
        var result: [Int] = [], i = segment.lowerBound
        while i < segment.upperBound {
            if let end = pairs[i] { i = end+1; continue }
            if !tokens[i].quoted && tokens[i].spelling == ":" { result.append(i) }
            i += 1
        }
        return result
    }

    static func replacing(_ source: String, range: Range<Int>, with value: String) throws -> String {
        let bytes = Array(source.utf8)
        // A valid Swift String has well-formed UTF-8; a continuation byte
        // cannot be the beginning or end of a source splice.
        func scalarBoundary(_ offset: Int) -> Bool {
            offset == bytes.count || (bytes.indices.contains(offset) && bytes[offset] & 0xc0 != 0x80)
        }
        guard range.lowerBound >= 0, range.upperBound <= bytes.count,
              scalarBoundary(range.lowerBound), scalarBoundary(range.upperBound) else {
            throw Failure.invalidRange
        }
        var updated = bytes
        updated.replaceSubrange(range, with: value.utf8)
        guard let result = String(bytes: updated, encoding: .utf8) else { throw Failure.invalidRange }
        return result
    }

    struct CompletionContext: Sendable {
        let source: String
        let offset: Int
    }

    /// Completion observes the current enclosing draft at the child's exact
    /// UTF-8 position. This temporary source never publishes a document edit.
    static func completionContext(_ context: String, offset: Int, original: String,
                                  draft: String, selection: Range<Int>) throws -> CompletionContext {
        let contextBytes = Array(context.utf8), originalBytes = Array(original.utf8)
        let draftBytes = Array(draft.utf8)
        guard offset >= 0, offset <= contextBytes.count,
              originalBytes.count <= contextBytes.count - offset,
              contextBytes[offset..<(offset + originalBytes.count)].elementsEqual(originalBytes) else {
            throw Failure.stale
        }
        guard selection.lowerBound >= 0, selection.upperBound <= draftBytes.count,
              String(bytes: draftBytes[..<selection.lowerBound], encoding: .utf8) != nil,
              String(bytes: draftBytes[selection.upperBound...], encoding: .utf8) != nil else {
            throw Failure.invalidRange
        }
        let source = try replacing(context, range: offset..<(offset + originalBytes.count), with: draft)
        return CompletionContext(source: source, offset: offset + selection.lowerBound)
    }

    /// Cherri's string escape vocabulary, not JSON's broader escape grammar.
    static func quoted(_ value: String) -> String {
        var result = "\""
        for scalar in value.unicodeScalars {
            switch scalar.value {
            case 0x22: result += "\\\""
            case 0x5c: result += "\\\\"
            case 0x0a: result += "\\n"
            case 0x0d: result += "\\r"
            case 0x09: result += "\\t"
            case 0x00: result += "\\0"
            case 0..<0x20, 0x7f: result += String(format: "\\u%04x", scalar.value)
            default: result.unicodeScalars.append(scalar)
            }
        }
        return result + "\""
    }

    private struct Scanner {
        let bytes: [UInt8]
        var i = 0
        var comments: [Range<Int>] = []
        var tokens: [Token] = []

        func b(_ offset: Int = 0) -> UInt8? {
            let position = i+offset
            return bytes.indices.contains(position) ? bytes[position] : nil
        }
        func word(_ byte: UInt8) -> Bool {
            (65...90).contains(byte) || (97...122).contains(byte) ||
                (48...57).contains(byte) || byte == 95 || byte >= 128
        }
        mutating func skipComment() throws -> Bool {
            guard b() == 47 else { return false }
            let start = i
            if b(1) == 47 {
                i += 2
                while let c = b(), c != 10 { i += 1 }
            } else if b(1) == 42 {
                i += 2
                var depth = 1
                while depth > 0 {
                    guard b() != nil else { throw Failure.ambiguousSource }
                    if b() == 47 && b(1) == 42 { depth += 1; i += 2 }
                    else if b() == 42 && b(1) == 47 { depth -= 1; i += 2 }
                    else { i += 1 }
                }
            } else { return false }
            comments.append(start..<i)
            return true
        }
        mutating func skipQuote(raw: Bool, formatted: Bool, nesting: Int) throws {
            guard nesting < 64, b() == 34 else { throw Failure.ambiguousSource }
            let triple = !formatted && b(1) == 34 && b(2) == 34
            i += triple ? 3 : 1
            while let c = b() {
                if c == 34 && (!triple || (b(1) == 34 && b(2) == 34)) {
                    i += triple ? 3 : 1
                    return
                }
                if c == 92 && !raw {
                    guard b(1) != nil else { throw Failure.ambiguousSource }
                    i += 2
                    continue
                }
                if formatted && c == 123 {
                    if b(1) == 123 { i += 2; continue }
                    i += 1
                    try skipInterpolation(nesting: nesting+1)
                    continue
                }
                if formatted && c == 125 {
                    guard b(1) == 125 else { throw Failure.ambiguousSource }
                    i += 2
                    continue
                }
                i += 1
            }
            throw Failure.ambiguousSource
        }
        mutating func skipInterpolation(nesting: Int) throws {
            guard nesting < 64 else { throw Failure.ambiguousSource }
            var depth = 1
            while let c = b() {
                if try skipComment() { continue }
                if c == 34 { try skipQuote(raw: false, formatted: false, nesting: nesting+1); continue }
                if word(c) {
                    let start = i
                    while let n = b(), word(n) { i += 1 }
                    if i-start == 1, b() == 34, c == 114 || c == 102 {
                        try skipQuote(raw: c == 114, formatted: c == 102, nesting: nesting+1)
                    }
                    continue
                }
                if c == 123 { depth += 1 }
                if c == 125 {
                    depth -= 1
                    i += 1
                    if depth == 0 { return }
                    continue
                }
                i += 1
            }
            throw Failure.ambiguousSource
        }
        mutating func scan() throws -> (tokens: [Token], comments: [Range<Int>]) {
            if bytes.starts(with: [0xef,0xbb,0xbf]) { i = 3 }
            while let c = b() {
                if [9,10,13,32].contains(c) { i += 1; continue }
                if try skipComment() { continue }
                let start = i
                var quoted = false
                if c == 34 {
                    try skipQuote(raw: false, formatted: false, nesting: 0)
                    quoted = true
                } else if word(c) {
                    while let n = b(), word(n) { i += 1 }
                    if i-start == 1, b() == 34, c == 114 || c == 102 {
                        try skipQuote(raw: c == 114, formatted: c == 102, nesting: 0)
                        quoted = true
                    }
                } else {
                    i += 1
                    // Never confuse assignment with comparisons or compound assignments.
                    if let next = b(), next == 61, [33,37,42,43,45,47,60,61,62].contains(c) { i += 1 }
                    else if c == 61 && b() == 62 { i += 1 }
                }
                tokens.append(Token(range: start..<i, spelling: String(decoding: bytes[start..<i], as: UTF8.self), quoted: quoted))
            }
            return (tokens, comments)
        }
    }
}

/// Swift String equality normalizes Unicode. Completion identity must retain
/// the exact authored spelling, including distinct NFC and NFD identifiers.
struct NativeSourceVariableChoice: Identifiable, Sendable {
    let name: String
    var id: Data { Data(name.utf8) }

    static func choices(from completions: [CherriCompletionItem]) -> [Self] {
        // CherriComplete preserves the service's mobile kind values, not LSP
        // CompletionItemKind. Lexical bindings (including function arguments)
        // are Variable=1; Parameter=2 is an argument label, not a value.
        choices(from: completions.filter { $0.kind == 1 }.map(\.label))
    }

    static func choices(from names: [String]) -> [Self] {
        var seen = Set<Data>()
        return names.filter { NativeSourceExpressionIndex.identifier($0) && seen.insert(Data($0.utf8)).inserted }
            .sorted { $0.utf8.lexicographicallyPrecedes($1.utf8) }
            .map { Self(name: $0) }
    }
}

/// Manipulates a single source literal. Each edit replaces only a selected
/// entry/key/value slice; no plist reconstruction or dictionary reordering.
struct NativeSourceCollection {
    enum Kind { case list, dictionary }
    struct Row: Identifiable {
        let key: Range<Int>?
        let value: Range<Int>
        let entry: Range<Int>
        let commaAfter: Range<Int>?
        var id: Int { entry.lowerBound }
    }
    let index: NativeSourceExpressionIndex
    let kind: Kind
    let rows: [Row]
    let closeOffset: Int

    init?(_ expression: String) {
        guard let index = try? NativeSourceExpressionIndex(expression),
              let first = index.tokens.first, let last = index.tokens.last,
              first.range.lowerBound == 0, last.range.upperBound == index.bytes.count,
              let close = index.pairs[0], close == index.tokens.count-1,
              let segments = index.segments(from: 0, to: close) else { return nil }
        let kind: Kind
        if first.spelling == "[" { kind = .list }
        else if first.spelling == "{" { kind = .dictionary }
        else { return nil }
        var rows: [Row] = []
        for segment in segments {
            let tokens = index.tokens
            let entry = tokens[segment.lowerBound].range.lowerBound..<tokens[segment.upperBound-1].range.upperBound
            var key: Range<Int>?
            var value = entry
            if kind == .dictionary {
                let colons = index.topLevelColons(segment)
                guard colons.count == 1, let colon = colons.first,
                      colon > segment.lowerBound, colon+1 < segment.upperBound else { return nil }
                key = entry.lowerBound..<tokens[colon-1].range.upperBound
                value = tokens[colon+1].range.lowerBound..<entry.upperBound
            }
            let comma = segment.upperBound < close && tokens[segment.upperBound].spelling == ","
                ? tokens[segment.upperBound].range : nil
            rows.append(Row(key: key, value: value, entry: entry, commaAfter: comma))
        }
        self.index = index
        self.kind = kind
        self.rows = rows
        self.closeOffset = last.range.lowerBound
    }

    /// A rendered Add/Remove control captures these source ranges. Admit its
    /// edit only while the live draft still has the exact same authored bytes.
    func checked(against draft: String) throws -> NativeSourceCollection {
        guard index.source.utf8.elementsEqual(draft.utf8) else {
            throw NativeSourceExpressionIndex.Failure.stale
        }
        return self
    }

    func replacing(_ range: Range<Int>, with expression: String) throws -> String {
        guard rows.contains(where: { $0.value == range || $0.key == range }) else {
            throw NativeSourceExpressionIndex.Failure.invalidRange
        }
        return try NativeSourceExpressionIndex.replacing(index.source, range: range, with: expression)
    }

    func removing(_ row: Row) throws -> String {
        guard let i = rows.firstIndex(where: { $0.id == row.id && $0.entry == row.entry }) else {
            throw NativeSourceExpressionIndex.Failure.invalidRange
        }
        guard !index.comments.contains(where: { $0.overlaps(row.entry) }) else {
            throw NativeSourceExpressionIndex.Failure.commentsInEntry
        }
        var ranges = [row.entry]
        if let comma = row.commaAfter { ranges.append(comma) }
        else if i > 0, let comma = rows[i-1].commaAfter { ranges.append(comma) }
        var result = index.source
        for range in ranges.sorted(by: { $0.lowerBound > $1.lowerBound }) {
            result = try NativeSourceExpressionIndex.replacing(result, range: range, with: "")
        }
        return result
    }

    func appending() throws -> String {
        let expression: String
        if kind == .dictionary {
            // Only resolve literal strings whose meaning is unambiguous.
            // Computed/formatted keys may equal any proposed name at runtime.
            // Refuse automatic insertion instead of silently shadowing one.
            let keys = try Set(rows.map { row -> Data in
                guard let range = row.key, let key = literalKey(index.text(range)) else {
                    throw NativeSourceExpressionIndex.Failure.unresolvedDictionaryKey
                }
                return Data(key.utf8)
            })
            var key = "key", number = 2
            while keys.contains(Data(key.utf8)) {
                key = "key\(number)"; number += 1
            }
            expression = NativeSourceExpressionIndex.quoted(key) + ": \"\""
        } else { expression = "\"\"" }
        // Insert after the last token or its existing trailing comma, before
        // trailing comments. Never delete/reformat existing trivia.
        if let last = rows.last {
            let end = last.commaAfter?.upperBound ?? last.entry.upperBound
            let prefix = last.commaAfter == nil ? ", " : " "
            return try NativeSourceExpressionIndex.replacing(index.source, range: end..<end, with: prefix + expression)
        }
        return try NativeSourceExpressionIndex.replacing(index.source, range: closeOffset..<closeOffset, with: expression)
    }

    private func literalKey(_ source: String) -> String? {
        let bytes = Array(source.utf8)
        if bytes.starts(with: [114, 34]), bytes.count >= 3, bytes.last == 34 {
            let contents = bytes[2..<(bytes.count - 1)]
            // A single raw string has no internal quote. Triple strings and
            // composed expressions remain the compiler's responsibility.
            guard !contents.contains(34) else { return nil }
            return String(bytes: contents, encoding: .utf8)
        }
        guard bytes.first == 34, bytes.last == 34,
              let value = try? JSONSerialization.jsonObject(with: Data(bytes), options: .fragmentsAllowed) else {
            return nil
        }
        return value as? String
    }
}
