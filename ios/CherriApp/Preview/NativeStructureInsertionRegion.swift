import Foundation

/// Resolves a branch delimiter only inside an already proved source group.
/// It reuses the source scanner's string/comment-aware brace pairs; neither
/// native action order nor displayed text is used to invent source provenance.
enum NativeStructureInsertionRegion {
    static func byteOffset(in region: NativeStructureSourceRegion, branch: Int,
                           branchCount: Int, atEnd: Bool, source: [UInt8]) throws -> Int {
        guard let all = NativeStructureSourceRegion.bracePairs(source),
              region.range.lowerBound >= 0, region.range.upperBound <= source.count else {
            throw NativeStructureError.unsafeSource
        }
        let pairs = all.filter { region.range.contains($0.open) && region.range.contains($0.close) }
        func directlyContained(_ candidates: [NativeStructureSourceRegion.Pair])
            -> [NativeStructureSourceRegion.Pair] {
            candidates.filter { child in
                !candidates.contains { parent in parent.open < child.open && child.close < parent.close }
            }.sorted { $0.open < $1.open }
        }
        let outer = directlyContained(pairs)
        let selected: NativeStructureSourceRegion.Pair
        switch region.kind {
        case .conditional:
            guard outer.count == branchCount, outer.indices.contains(branch) else {
                throw NativeStructureError.unsafeSource
            }
            // A simple else owns a branch. An else-if condition and generated
            // nested group must not be treated as an ordinary branch delimiter.
            for index in outer.indices where index > 0 {
                let header = String(decoding: source[(outer[index - 1].close + 1)..<outer[index].open], as: UTF8.self)
                    .trimmingCharacters(in: .whitespacesAndNewlines)
                guard header == "else" else { throw NativeStructureError.unsafeSource }
            }
            selected = outer[branch]
        case .repeating:
            guard outer.count == 1, branchCount == 1, branch == 0 else {
                throw NativeStructureError.unsafeSource
            }
            selected = outer[0]
        case .menu:
            guard outer.count == 1 else { throw NativeStructureError.unsafeSource }
            let cases = directlyContained(pairs.filter { outer[0].open < $0.open && $0.close < outer[0].close })
            guard cases.count == branchCount - 1, branch > 0, cases.indices.contains(branch - 1) else {
                throw NativeStructureError.unsafeSource
            }
            for index in cases.indices {
                let start = index == 0 ? outer[0].open + 1 : cases[index - 1].close + 1
                let header = String(decoding: source[start..<cases[index].open], as: UTF8.self)
                    .trimmingCharacters(in: .whitespacesAndNewlines)
                guard header.hasPrefix("case ") || header.hasPrefix("case\t") else {
                    throw NativeStructureError.unsafeSource
                }
            }
            selected = cases[branch - 1]
        }
        guard let openLineEnd = source[(selected.open + 1)...].firstIndex(of: 10),
              openLineEnd < selected.close else { throw NativeStructureError.unsafeSource }
        let afterOpen = source[(selected.open + 1)..<openLineEnd].drop(while: { $0 == 32 || $0 == 9 || $0 == 13 })
        guard afterOpen.isEmpty || afterOpen.starts(with: [47, 47]) else {
            throw NativeStructureError.unsafeSource
        }
        let closeLineStart = source[..<selected.close].lastIndex(of: 10).map { $0 + 1 } ?? 0
        guard source[closeLineStart..<selected.close].allSatisfy({ $0 == 32 || $0 == 9 }) else {
            throw NativeStructureError.unsafeSource
        }
        return atEnd ? closeLineStart : openLineEnd + 1
    }
}
