import Foundation

/// Runs the unchanged original timing consumer against retained receipt data.
/// This is a pure Foundation protocol witness, not XCTest, import or runtime.
@main
struct DispatchTimingWitness {
    static func date(_ raw: String) throws -> Date {
        let formatter = ISO8601DateFormatter()
        formatter.formatOptions = [.withInternetDateTime, .withFractionalSeconds]
        guard let value = formatter.date(from: raw) else {
            throw NSError(domain: "TimingWitnessDate", code: 1)
        }
        return value
    }

    static func main() throws {
        guard CommandLine.arguments.count == 2 else {
            throw NSError(domain: "TimingWitnessArguments", code: 1)
        }
        let input = try Data(contentsOf: URL(fileURLWithPath: CommandLine.arguments[1]))
        let cases = try JSONSerialization.jsonObject(with: input) as! [[String: Any]]
        var results: [[String: Any]] = []
        for item in cases {
            let record = item["receipt"] as! [String: Any]
            let data = try JSONSerialization.data(withJSONObject: record)
            var timing = QADifferentialImportTiming(
                searchStartedAt: try date(item["searchStartedUTC"] as! String))
            let state = timing.observeDispatch(data, now: try date(item["observedUTC"] as! String))
            let actual: String
            switch state {
            case .pending: actual = "PENDING"
            case .exited: actual = "EXITED"
            case .rejected(let reason): actual = "REJECTED:" + reason
            }
            let expected = item["expected"] as! String
            let passed = actual == expected
            results.append(["name": item["name"] as! String, "expected": expected,
                            "actual": actual, "pass": passed,
                            "timeoutSeconds": record["timeoutSeconds"]!])
        }
        let output = try JSONSerialization.data(withJSONObject: results, options: [.prettyPrinted, .sortedKeys])
        FileHandle.standardOutput.write(output)
        FileHandle.standardOutput.write(Data([10]))
        guard results.allSatisfy({ $0["pass"] as? Bool == true }) else {
            throw NSError(domain: "TimingWitnessMismatch", code: 1)
        }
    }
}
