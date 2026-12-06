import Foundation

extension CherriPreviewSourceMap {
    /// Opaque ownership from the original compiler. Swift preserves these
    /// bytes and bounds; the C edit API validates the actual declaration.
    struct FunctionOwner: Codable, Sendable {
        let name: String
        let declarationStart: Int
        let declarationEnd: Int
    }
}

enum CherriPreviewFunctionOrigins {
    /// Check only envelope consistency and UTF-8 containment. This does not
    /// parse a function or infer ownership from the compiled action graph.
    static func declarationRanges(in map: CherriPreviewSourceMap, source: String) -> [Range<Int>]? {
        let bytes = Array(source.utf8)
        func validRange(_ start: Int, _ end: Int) -> Bool {
            guard start >= 0, start < end, end <= bytes.count else { return false }
            return bytes[start] & 0xc0 != 0x80
                && (end == bytes.count || bytes[end] & 0xc0 != 0x80)
        }
        var owners: [Range<Int>: Data] = [:]
        var declarations: [Data: Range<Int>] = [:]
        for entry in map.entries {
            guard let owner = entry.function else { continue }
            let name = Data(owner.name.utf8)
            guard map.version == 3, map.mode == "v2",
                  !name.isEmpty, !name.contains(0),
                  validRange(owner.declarationStart, owner.declarationEnd),
                  validRange(entry.callStart, entry.callEnd),
                  owner.declarationStart <= entry.callStart,
                  entry.callEnd <= owner.declarationEnd,
                  !entry.parameters.isEmpty,
                  entry.parameters.allSatisfy({
                      validRange($0.argumentStart, $0.argumentEnd)
                          && entry.callStart <= $0.argumentStart
                          && $0.argumentEnd <= entry.callEnd
                  }) else { return nil }
            let range = owner.declarationStart..<owner.declarationEnd
            if let previous = owners[range], previous != name { return nil }
            if let previous = declarations[name], previous != range { return nil }
            owners[range] = name
            declarations[name] = range
        }
        let ranges = owners.keys.sorted { $0.lowerBound < $1.lowerBound }
        for index in ranges.indices where index > 0 {
            guard !ranges[index - 1].overlaps(ranges[index]) else { return nil }
        }
        return ranges
    }
}
