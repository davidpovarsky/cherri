import Foundation
import XCTest
@main
struct Driver {
    @MainActor static func main() {
        let suite = NativeShortcutLayoutParityTests.defaultTestSuite
        suite.run()
        let run = suite.testRun!
        print("ACTUAL_TEST_COUNT=\(run.executionCount) FAILURES=\(run.totalFailureCount)")
        exit(run.executionCount == 6 && run.totalFailureCount == 0 ? 0 : 1)
    }
}
