import Foundation

/// A conservative lexical locator for complete authored control
/// regions. It is not a compiler parser: mapped interior actions must prove a
/// unique join, and the existing compiler must subsequently prove the graph.
struct NativeStructureSourceRegion: Equatable {
    enum Kind: Equatable {
        case conditional, repeating, menu

        init?(identifier: String) {
            switch identifier {
            case "is.workflow.actions.conditional": self = .conditional
            case "is.workflow.actions.repeat.count", "is.workflow.actions.repeat.each": self = .repeating
            case "is.workflow.actions.choosefrommenu": self = .menu
            default: return nil
            }
        }
    }

    let kind: Kind
    let range: Range<Int>
    let indent: [UInt8]

    /// A v3 control statement comes from the original AST and actual native
    /// opener append. Expand only its line trivia; never infer ownership from
    /// the presence/absence or ordering of child actions.
    static func authored(kind: Kind, statement: Range<Int>, bytes: [UInt8]) -> Self? {
        guard statement.lowerBound >= 0, !statement.isEmpty, statement.upperBound <= bytes.count,
              String(bytes: bytes[statement], encoding: .utf8) != nil else { return nil }
        let start = bytes[..<statement.lowerBound].lastIndex(of: 10).map { $0 + 1 } ?? 0
        let indent = Array(bytes[start..<statement.lowerBound])
        guard indent.allSatisfy({ $0 == 32 || $0 == 9 }),
              let newline = bytes[statement.upperBound...].firstIndex(of: 10) else { return nil }
        let suffix = bytes[statement.upperBound..<newline].drop(while: { $0 == 32 || $0 == 9 || $0 == 13 })
        guard suffix.isEmpty || suffix.starts(with: [47, 47]) else { return nil }
        return Self(kind: kind, range: start..<(newline + 1), indent: indent)
    }

    static func scan(_ bytes: [UInt8]) -> [Self] {
        guard let pairs = bracePairs(bytes) else { return [] }
        let byOpen = Dictionary(uniqueKeysWithValues: pairs.map { ($0.open, $0.close) })
        func startOfLine(_ i: Int) -> Int {
            bytes[..<i].lastIndex(of: 10).map { $0 + 1 } ?? 0
        }
        func endOfLine(_ i: Int) -> Int? { bytes[i...].firstIndex(of: 10) }
        func trimmed(_ range: Range<Int>) -> String {
            String(decoding: bytes[range], as: UTF8.self).trimmingCharacters(in: .whitespacesAndNewlines)
        }
        func whitespace(_ b: UInt8) -> Bool { b == 32 || b == 9 || b == 13 }
        func terminal(_ range: Range<Int>) -> Bool {
            let tail = bytes[range].drop(while: whitespace)
            return tail.isEmpty || tail.starts(with: [47,47])
        }
        func hasKeyword(_ head: String, _ keyword: String) -> Bool {
            guard head.hasPrefix(keyword) else { return false }
            let tail = head.dropFirst(keyword.count)
            return tail.first.map { $0.isWhitespace || $0 == "(" } ?? true
        }
        var result: [Self] = []
        for pair in pairs {
            let start = startOfLine(pair.open)
            let head = trimmed(start..<pair.open)
            let kind: Kind
            if hasKeyword(head, "if") { kind = .conditional }
            else if hasKeyword(head, "repeat") || hasKeyword(head, "for") { kind = .repeating }
            else if hasKeyword(head, "menu") { kind = .menu }
            else { continue }
            guard let openLineEnd = endOfLine(pair.open), openLineEnd < pair.close,
                  terminal((pair.open+1)..<openLineEnd) else { continue }
            let indent = Array(bytes[start..<pair.open].prefix(while: { $0 == 32 || $0 == 9 }))
            var close = pair.close
            guard let closeLineEnd = endOfLine(close),
                  Array(bytes[startOfLine(close)..<close]) == indent else { continue }

            // Recognize a complete simple else region, whether its header is
            // on the closing-brace line or immediately on the next line.
            if kind == .conditional {
                let sameLine = (close+1)..<closeLineEnd
                let tail = trimmed(sameLine)
                var elseLine: Range<Int>?
                if hasKeyword(tail, "else") || tail == "else{" {
                    elseLine = sameLine
                } else if terminal(sameLine), closeLineEnd + 1 < bytes.count,
                          let nextEnd = endOfLine(closeLineEnd+1) {
                    let next = (closeLineEnd+1)..<nextEnd
                    let text = trimmed(next)
                    let nextIndent = Array(bytes[next].prefix(while: { $0 == 32 || $0 == 9 }))
                    if nextIndent == indent && (hasKeyword(text, "else") || text == "else{") {
                        elseLine = next
                    }
                }
                if let elseLine {
                    let candidates = byOpen.keys.filter {
                        elseLine.contains($0) && trimmed(elseLine.lowerBound..<$0) == "else"
                            && terminal(($0+1)..<elseLine.upperBound)
                    }
                    guard candidates.count == 1, let opening = candidates.first,
                          let elseClose = byOpen[opening],
                          Array(bytes[startOfLine(elseClose)..<elseClose]) == indent else { continue }
                    close = elseClose
                } else if !terminal(sameLine) { continue }
            }
            guard let finalEnd = endOfLine(close), terminal((close+1)..<finalEnd) else { continue }
            result.append(Self(kind: kind, range: start..<(finalEnd+1), indent: indent))
        }

        // Compact and mixed-layout statements still own complete source lines.
        // Only the first real opening brace on a line can introduce that line's
        // control statement; an inner same-line group is not independently moved.
        var firstOpening: [Int: Int] = [:]
        for pair in pairs {
            let line = startOfLine(pair.open)
            firstOpening[line] = min(firstOpening[line] ?? pair.open, pair.open)
        }
        let openings = byOpen.keys.sorted()
        func significant(after offset: Int) -> Int? {
            var cursor = offset
            while cursor < bytes.count {
                if whitespace(bytes[cursor]) || bytes[cursor] == 10 {
                    cursor += 1
                } else if cursor + 1 < bytes.count, bytes[cursor] == 47, bytes[cursor + 1] == 47 {
                    cursor = endOfLine(cursor).map { $0 + 1 } ?? bytes.count
                } else if cursor + 1 < bytes.count, bytes[cursor] == 47, bytes[cursor + 1] == 42 {
                    var depth = 1
                    cursor += 2
                    while cursor < bytes.count, depth > 0 {
                        if cursor + 1 < bytes.count, bytes[cursor] == 47, bytes[cursor + 1] == 42 {
                            depth += 1; cursor += 2
                        } else if cursor + 1 < bytes.count, bytes[cursor] == 42, bytes[cursor + 1] == 47 {
                            depth -= 1; cursor += 2
                        } else { cursor += 1 }
                    }
                    guard depth == 0 else { return nil }
                } else { return cursor }
            }
            return cursor
        }
        for pair in pairs {
            let start = startOfLine(pair.open)
            guard firstOpening[start] == pair.open else { continue }
            let head = trimmed(start..<pair.open)
            let kind: Kind
            if hasKeyword(head, "if") { kind = .conditional }
            else if hasKeyword(head, "repeat") || hasKeyword(head, "for") { kind = .repeating }
            else if hasKeyword(head, "menu") { kind = .menu }
            else { continue }
            let indent = Array(bytes[start..<pair.open].prefix(while: { $0 == 32 || $0 == 9 }))
            var close = pair.close
            var invalidBranch = false
            var finalElse = false
            if kind == .conditional {
                while let next = significant(after: close + 1), next < bytes.count {
                    guard let nextEnd = endOfLine(next) else { break }
                    let tail = trimmed(next..<nextEnd)
                    guard hasKeyword(tail, "else") || tail.hasPrefix("else{") else { break }
                    guard !finalElse,
                          startOfLine(next) == startOfLine(close)
                            || Array(bytes[startOfLine(next)..<next]) == indent,
                          let opening = openings.first(where: { $0 >= next && $0 < nextEnd }),
                          let branchClose = byOpen[opening] else {
                        invalidBranch = true; break
                    }
                    let prefix = trimmed(next..<opening)
                    let remainder = String(prefix.dropFirst(4)).trimmingCharacters(in: .whitespacesAndNewlines)
                    guard prefix == "else" || hasKeyword(remainder, "if") else {
                        invalidBranch = true; break
                    }
                    finalElse = prefix == "else"
                    close = branchClose
                }
            }
            guard !invalidBranch, let finalEnd = endOfLine(close),
                  terminal((close + 1)..<finalEnd) else { continue }
            let region = Self(kind: kind, range: start..<(finalEnd + 1), indent: indent)
            // Prefer the complete conditional chain if comments separate its
            // branches. Mapped source ownership and rebuilt-graph equality are
            // still required by the unchanged structural editor.
            result.removeAll { $0.kind == kind && $0.range.lowerBound == start }
            result.append(region)
        }
        return result
    }

    struct Pair { let open: Int; let close: Int }

    /// Ignore strings and comments; if lexical balance is uncertain, return no
    /// candidates instead of guessing a source boundary.
    static func bracePairs(_ bytes: [UInt8]) -> [Pair]? {
        var stack: [Int] = [], result: [Pair] = []
        var quote: UInt8?
        var commentDepth = 0
        var lineComment = false
        var index = 0
        while index < bytes.count {
            let byte = bytes[index]
            let next = index+1 < bytes.count ? bytes[index+1] : nil
            if lineComment {
                if byte == 10 { lineComment = false }
                index += 1; continue
            }
            if commentDepth > 0 {
                if byte == 47 && next == 42 { commentDepth += 1; index += 2; continue }
                if byte == 42 && next == 47 { commentDepth -= 1; index += 2; continue }
                index += 1; continue
            }
            if let delimiter = quote {
                if byte == 92 && delimiter != 96 {
                    guard index+1 < bytes.count else { return nil }
                    index += 2; continue
                }
                if byte == delimiter { quote = nil }
                index += 1; continue
            }
            if byte == 47 && next == 47 { lineComment = true; index += 2; continue }
            if byte == 47 && next == 42 { commentDepth = 1; index += 2; continue }
            if byte == 34 || byte == 39 || byte == 96 {
                // Ambiguous triple-delimiter literals are left to the editor.
                if index+2 < bytes.count && next == byte && bytes[index+2] == byte { return nil }
                quote = byte; index += 1; continue
            }
            if byte == 123 { stack.append(index) }
            if byte == 125 {
                guard let opening = stack.popLast() else { return nil }
                result.append(Pair(open: opening, close: index))
            }
            index += 1
        }
        guard quote == nil, commentDepth == 0, stack.isEmpty else { return nil }
        return result
    }
}
