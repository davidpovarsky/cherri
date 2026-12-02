import Foundation
import XCTest
@testable import Cherri

/// Pure page/request state controls; no WebKit, compiler, or native UI acceptance.
final class CherriPreviewPageStateTests: XCTestCase {
    private let metadataA = "{\"actions\":[\"A\"]}"
    private let metadataB = "{\"actions\":[\"B\"]}"

    @discardableResult
    private func makePreviewReady(
        _ state: inout CherriPreviewPageState,
        file: StaticString = #filePath,
        line: UInt = #line
    ) -> CherriPreviewPageState.Navigation {
        state.beginPreviewLoad()
        let navigation = state.navigationStarted()
        XCTAssertTrue(state.navigationFinished(navigation), file: file, line: line)
        XCTAssertTrue(state.isReady, file: file, line: line)
        return navigation
    }

    func testMetadataRegistrationWaitsForPreviewNavigationFinish() throws {
        var state = CherriPreviewPageState()
        XCTAssertFalse(state.isReady)
        XCTAssertNil(state.beginMetadataRegistration(metadataA))
        let unknownPage = state.navigationStarted()
        XCTAssertFalse(state.navigationFinished(unknownPage))
        XCTAssertFalse(state.isReady)

        state.beginPreviewLoad()
        XCTAssertNil(state.beginMetadataRegistration(metadataA))
        let preview = state.navigationStarted()
        XCTAssertNil(state.beginMetadataRegistration(metadataA))
        XCTAssertFalse(state.hasPendingMetadataRegistration)
        XCTAssertTrue(state.navigationFinished(preview))
        let registration = try XCTUnwrap(state.beginMetadataRegistration(metadataA))
        XCTAssertEqual(registration.text, metadataA)
        XCTAssertTrue(state.hasPendingMetadataRegistration)
    }

    func testNilAndEmptyMetadataDoNotChangeSuccessfulOrPendingRegistration() throws {
        var state = CherriPreviewPageState()
        makePreviewReady(&state)
        XCTAssertNil(state.beginMetadataRegistration(nil))
        XCTAssertNil(state.beginMetadataRegistration(""))
        XCTAssertFalse(state.hasPendingMetadataRegistration)

        let first = try XCTUnwrap(state.beginMetadataRegistration(metadataA))
        XCTAssertTrue(state.completeMetadataRegistration(first, succeeded: true))
        XCTAssertNil(state.beginMetadataRegistration(nil))
        XCTAssertNil(state.beginMetadataRegistration(""))
        XCTAssertNil(state.beginMetadataRegistration(metadataA))
        XCTAssertFalse(state.hasPendingMetadataRegistration)

        let next = try XCTUnwrap(state.beginMetadataRegistration(metadataB))
        XCTAssertNil(state.beginMetadataRegistration(nil))
        XCTAssertNil(state.beginMetadataRegistration(""))
        XCTAssertTrue(state.hasPendingMetadataRegistration)
        XCTAssertTrue(state.completeMetadataRegistration(next, succeeded: true))
        XCTAssertNil(state.beginMetadataRegistration(metadataB))
    }

    func testPendingAndSuccessfulMetadataDuplicatesAreSuppressed() throws {
        var state = CherriPreviewPageState()
        makePreviewReady(&state)
        let first = try XCTUnwrap(state.beginMetadataRegistration(metadataA))
        XCTAssertNil(state.beginMetadataRegistration(metadataA))
        XCTAssertTrue(state.hasPendingMetadataRegistration)
        XCTAssertTrue(state.completeMetadataRegistration(first, succeeded: true))
        XCTAssertFalse(state.hasPendingMetadataRegistration)
        XCTAssertNil(state.beginMetadataRegistration(metadataA))
        XCTAssertFalse(state.completeMetadataRegistration(first, succeeded: true))
        XCTAssertNotNil(state.beginMetadataRegistration(metadataB))
    }

    func testFailedRegistrationCanRetryOnLaterUpdate() throws {
        var state = CherriPreviewPageState()
        makePreviewReady(&state)
        let failed = try XCTUnwrap(state.beginMetadataRegistration(metadataA))
        XCTAssertTrue(state.completeMetadataRegistration(failed, succeeded: false))
        XCTAssertTrue(state.isReady)
        XCTAssertFalse(state.hasPendingMetadataRegistration)
        XCTAssertFalse(state.completeMetadataRegistration(failed, succeeded: true))

        let retry = try XCTUnwrap(state.beginMetadataRegistration(metadataA))
        XCTAssertNotEqual(retry, failed)
        XCTAssertTrue(state.completeMetadataRegistration(retry, succeeded: true))
        XCTAssertNil(state.beginMetadataRegistration(metadataA))
    }

    func testFailureAfterDifferentPayloadDoesNotCertifyEarlierMetadata() throws {
        var state = CherriPreviewPageState()
        makePreviewReady(&state)
        let first = try XCTUnwrap(state.beginMetadataRegistration(metadataA))
        XCTAssertTrue(state.completeMetadataRegistration(first, succeeded: true))
        let different = try XCTUnwrap(state.beginMetadataRegistration(metadataB))
        XCTAssertTrue(state.completeMetadataRegistration(different, succeeded: false))

        // A failed script may have partially changed the page; old success is not proof.
        let restore = try XCTUnwrap(state.beginMetadataRegistration(metadataA))
        XCTAssertNotEqual(restore, first)
        XCTAssertTrue(state.completeMetadataRegistration(restore, succeeded: true))
        XCTAssertNil(state.beginMetadataRegistration(metadataA))
    }

    func testNavigationReloadRegistersUnchangedMetadataAgain() throws {
        var state = CherriPreviewPageState()
        makePreviewReady(&state)
        let first = try XCTUnwrap(state.beginMetadataRegistration(metadataA))
        XCTAssertTrue(state.completeMetadataRegistration(first, succeeded: true))

        state.beginPreviewLoad()
        XCTAssertFalse(state.isReady)
        XCTAssertFalse(state.hasPendingMetadataRegistration)
        XCTAssertNil(state.beginMetadataRegistration(metadataA))
        let reload = state.navigationStarted()
        XCTAssertTrue(state.navigationFinished(reload))
        let repeated = try XCTUnwrap(state.beginMetadataRegistration(metadataA))
        XCTAssertNotEqual(repeated, first)
        XCTAssertFalse(state.completeMetadataRegistration(first, succeeded: true))
        XCTAssertTrue(state.hasPendingMetadataRegistration)
        XCTAssertTrue(state.completeMetadataRegistration(repeated, succeeded: true))
    }

    func testDocumentInvalidationRejectsPendingCallbacksAndAllowsReload() throws {
        var state = CherriPreviewPageState()
        makePreviewReady(&state)
        let old = try XCTUnwrap(state.beginMetadataRegistration(metadataA))
        state.invalidateDocument()
        XCTAssertFalse(state.isReady)
        XCTAssertFalse(state.hasPendingMetadataRegistration)
        XCTAssertFalse(state.completeMetadataRegistration(old, succeeded: true))
        XCTAssertNil(state.beginMetadataRegistration(metadataA))

        // A content-process reload retains the intended preview kind.
        let reload = state.navigationStarted()
        XCTAssertTrue(state.navigationFinished(reload))
        let current = try XCTUnwrap(state.beginMetadataRegistration(metadataA))
        XCTAssertNotEqual(current, old)
        XCTAssertFalse(state.completeMetadataRegistration(old, succeeded: false))
        XCTAssertTrue(state.hasPendingMetadataRegistration)
        XCTAssertTrue(state.completeMetadataRegistration(current, succeeded: true))
    }

    func testOldNavigationCannotMarkNewPageReady() {
        var state = CherriPreviewPageState()
        state.beginPreviewLoad()
        let old = state.navigationStarted()
        let current = state.navigationStarted()
        XCTAssertNotEqual(old, current)
        XCTAssertFalse(state.navigationFinished(old))
        XCTAssertFalse(state.isReady)
        XCTAssertTrue(state.navigationFinished(current))
        XCTAssertTrue(state.isReady)
        XCTAssertFalse(state.navigationFinished(current))

        state.beginPreviewLoad()
        XCTAssertFalse(state.navigationFinished(current))
        XCTAssertFalse(state.isReady)
        XCTAssertNil(state.beginMetadataRegistration(metadataA))
    }

    func testSupersededSuccessAndFailureCannotConsumeCurrentRegistration() throws {
        var state = CherriPreviewPageState()
        makePreviewReady(&state)
        let old = try XCTUnwrap(state.beginMetadataRegistration(metadataA))
        let current = try XCTUnwrap(state.beginMetadataRegistration(metadataB))
        XCTAssertFalse(state.completeMetadataRegistration(old, succeeded: true))
        XCTAssertTrue(state.hasPendingMetadataRegistration)
        XCTAssertFalse(state.completeMetadataRegistration(old, succeeded: false))
        XCTAssertTrue(state.hasPendingMetadataRegistration)
        XCTAssertTrue(state.completeMetadataRegistration(current, succeeded: true))
        XCTAssertNil(state.beginMetadataRegistration(metadataB))
        XCTAssertNotNil(state.beginMetadataRegistration(metadataA))
    }

    func testPendingPayloadReversalQueuesLatestA() throws {
        var state = CherriPreviewPageState()
        makePreviewReady(&state)
        let firstA = try XCTUnwrap(state.beginMetadataRegistration(metadataA))
        let pendingB = try XCTUnwrap(state.beginMetadataRegistration(metadataB))
        let latestA = try XCTUnwrap(state.beginMetadataRegistration(metadataA))
        XCTAssertNotEqual(latestA, firstA)
        XCTAssertNotEqual(latestA, pendingB)
        XCTAssertNil(state.beginMetadataRegistration(metadataA))
        XCTAssertFalse(state.completeMetadataRegistration(firstA, succeeded: true))
        XCTAssertFalse(state.completeMetadataRegistration(pendingB, succeeded: false))
        XCTAssertTrue(state.hasPendingMetadataRegistration)
        XCTAssertTrue(state.completeMetadataRegistration(latestA, succeeded: true))
        XCTAssertNil(state.beginMetadataRegistration(metadataA))
    }

    func testReturnToPreviouslyRegisteredPayloadSupersedesPendingB() throws {
        var state = CherriPreviewPageState()
        makePreviewReady(&state)
        let registeredA = try XCTUnwrap(state.beginMetadataRegistration(metadataA))
        XCTAssertTrue(state.completeMetadataRegistration(registeredA, succeeded: true))
        let pendingB = try XCTUnwrap(state.beginMetadataRegistration(metadataB))
        let latestA = try XCTUnwrap(state.beginMetadataRegistration(metadataA))
        XCTAssertNotEqual(latestA, registeredA)
        XCTAssertFalse(state.completeMetadataRegistration(pendingB, succeeded: true))
        XCTAssertTrue(state.hasPendingMetadataRegistration)
        XCTAssertNil(state.beginMetadataRegistration(metadataA))
        XCTAssertTrue(state.completeMetadataRegistration(latestA, succeeded: true))
        XCTAssertFalse(state.completeMetadataRegistration(registeredA, succeeded: false))
        XCTAssertFalse(state.hasPendingMetadataRegistration)
        XCTAssertNil(state.beginMetadataRegistration(metadataA))
    }

    func testErrorNavigationNeverMakesPreviewReady() throws {
        var state = CherriPreviewPageState()
        makePreviewReady(&state)
        let old = try XCTUnwrap(state.beginMetadataRegistration(metadataA))
        let failedCompilation = UUID()
        state.showError(compilationID: failedCompilation)
        XCTAssertFalse(state.isReady)
        XCTAssertFalse(state.hasPendingMetadataRegistration)
        let errorNavigation = state.navigationStarted()
        XCTAssertFalse(state.navigationFinished(errorNavigation))
        XCTAssertFalse(state.navigationFinished(errorNavigation))
        XCTAssertFalse(state.isReady)
        XCTAssertNil(state.beginMetadataRegistration(metadataA))
        XCTAssertFalse(state.completeMetadataRegistration(old, succeeded: true))
        XCTAssertFalse(state.needsPreviewReload(for: failedCompilation))
    }

    func testOnlyNewCompilationRecoversDisplayedError() throws {
        var state = CherriPreviewPageState()
        let failedCompilation = UUID()
        let newCompilation = UUID()
        XCTAssertFalse(state.needsPreviewReload(for: failedCompilation))
        makePreviewReady(&state)
        XCTAssertFalse(state.needsPreviewReload(for: newCompilation))

        state.showError(compilationID: failedCompilation)
        XCTAssertFalse(state.needsPreviewReload(for: failedCompilation))
        XCTAssertTrue(state.needsPreviewReload(for: newCompilation))
        XCTAssertFalse(state.isReady)
        XCTAssertNil(state.beginMetadataRegistration(metadataA))

        state.beginPreviewLoad()
        XCTAssertFalse(state.needsPreviewReload(for: failedCompilation))
        XCTAssertFalse(state.needsPreviewReload(for: newCompilation))
        XCTAssertFalse(state.isReady)
        let preview = state.navigationStarted()
        XCTAssertTrue(state.navigationFinished(preview))
        let registration = try XCTUnwrap(state.beginMetadataRegistration(metadataA))
        XCTAssertTrue(state.completeMetadataRegistration(registration, succeeded: true))
    }

    func testErrorInvalidationRetainsCompilationIdentity() {
        var state = CherriPreviewPageState()
        let failedCompilation = UUID()
        state.showError(compilationID: failedCompilation)
        let oldErrorNavigation = state.navigationStarted()
        state.invalidateDocument()
        XCTAssertFalse(state.navigationFinished(oldErrorNavigation))
        XCTAssertFalse(state.needsPreviewReload(for: failedCompilation))
        XCTAssertTrue(state.needsPreviewReload(for: UUID()))

        let errorReload = state.navigationStarted()
        XCTAssertFalse(state.navigationFinished(errorReload))
        XCTAssertFalse(state.isReady)
        XCTAssertNil(state.beginMetadataRegistration(metadataA))
    }

    func testPendingPreviewCallbacksAreRejectedAfterError() throws {
        var state = CherriPreviewPageState()
        let preview = makePreviewReady(&state)
        let pending = try XCTUnwrap(state.beginMetadataRegistration(metadataA))
        state.showError(compilationID: UUID())
        let errorNavigation = state.navigationStarted()
        XCTAssertFalse(state.navigationFinished(preview))
        XCTAssertFalse(state.completeMetadataRegistration(pending, succeeded: true))
        XCTAssertFalse(state.completeMetadataRegistration(pending, succeeded: false))
        XCTAssertFalse(state.hasPendingMetadataRegistration)
        XCTAssertFalse(state.navigationFinished(errorNavigation))
        XCTAssertFalse(state.isReady)
    }
}
