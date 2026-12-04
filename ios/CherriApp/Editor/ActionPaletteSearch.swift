import Foundation

/// Search-only projections of the compiler/provider rows supplied to the view.
/// Results are original array indices: aliases are never collapsed by identifier.
enum ActionPaletteSearch {
    struct Entry: Equatable, Sendable {
        let name: String
        let identifier: String?
        let title: String?
        let description: String?
        let category: String?
        let subcategory: String?
        let keywords: [String]

        init(name: String, identifier: String? = nil, title: String? = nil,
             description: String? = nil, category: String? = nil,
             subcategory: String? = nil, keywords: [String] = []) {
            self.name = name
            self.identifier = identifier
            self.title = title
            self.description = description
            self.category = category
            self.subcategory = subcategory
            self.keywords = keywords
        }
    }

    struct Group: Identifiable, Equatable, Sendable {
        let category: String?
        var indices: [Int]
        var id: String? { category }
    }

    static func isEmpty(_ query: String) -> Bool {
        normalized(query).split(whereSeparator: \.isWhitespace).isEmpty
    }

    static func matchingIndices(in entries: [Entry], query: String) -> [Int] {
        let tokens = normalized(query).split(whereSeparator: \.isWhitespace).map(String.init)
        guard !tokens.isEmpty else { return Array(entries.indices) }
        let phrase = tokens.joined(separator: " ")
        var matches: [(index: Int, rank: Int)] = []
        for (index, entry) in entries.enumerated() {
            let fields = ([entry.name, entry.identifier, entry.title, entry.description,
                           entry.category, entry.subcategory].compactMap { $0 } + entry.keywords)
                .map(normalized)
            guard tokens.allSatisfy({ token in fields.contains { $0.contains(token) } }) else { continue }
            let name = normalized(entry.name)
            let identifier = entry.identifier.map(normalized)
            let title = entry.title.map(normalized)
            let rank: Int
            if name == phrase { rank = 0 }
            else if identifier == phrase { rank = 1 }
            else if title == phrase { rank = 2 }
            else if name.hasPrefix(phrase) { rank = 3 }
            else if title?.hasPrefix(phrase) == true { rank = 4 }
            else { rank = 5 }
            matches.append((index, rank))
        }
        return matches.sorted {
            $0.rank == $1.rank ? $0.index < $1.index : $0.rank < $1.rank
        }.map(\.index)
    }

    /// Return is deliberately conservative across the combined compiler/provider
    /// rows. A second alias or an unavailable discovery row is still a match.
    /// Callers must recheck the selected provider's live insertion guard.
    static func uniqueMatchIndex(in entries: [Entry], query: String) -> Int? {
        guard !isEmpty(query) else { return nil }
        let matches = matchingIndices(in: entries, query: query)
        return matches.count == 1 ? matches[0] : nil
    }

    /// Browse by metadata already in the compiler catalog, in first-seen order.
    /// Missing categories remain nil; this does not infer action capabilities.
    static func groups(in entries: [Entry]) -> [Group] {
        var groups: [Group] = []
        var positions: [String?: Int] = [:]
        for (index, entry) in entries.enumerated() {
            let category = entry.category.flatMap { $0.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty ? nil : $0 }
            if let position = positions[category] {
                groups[position].indices.append(index)
            } else {
                positions[category] = groups.count
                groups.append(Group(category: category, indices: [index]))
            }
        }
        return groups
    }

    private static func normalized(_ value: String) -> String {
        let folded = value.folding(options: [.caseInsensitive, .diacriticInsensitive, .widthInsensitive],
                                   locale: Locale(identifier: "en_US_POSIX"))
        // Foundation retains Hebrew pointing. Ignore only Hebrew nonspacing
        // marks during lookup, preserving letters, punctuation and all original
        // metadata. Unicode generalCategory avoids a separate mark-name table.
        return String(String.UnicodeScalarView(folded.unicodeScalars.filter {
            !((0x0590...0x05FF).contains($0.value) && $0.properties.generalCategory == .nonspacingMark)
        }))
    }
}
