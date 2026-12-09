import Foundation
import XCTest
@testable import Cherri

/// Original Core proof and existing Foundation UndoManager contracts. These
/// tests cannot qualify real sheet dismissal, code focus, drag or IME behavior.
@MainActor
final class CherriWrapSourcePublicationTests: XCTestCase {
    private func compile(_ source: String) async throws -> CompiledShortcut {
        try await CherriCompiler.compile(request: .init(source: source, mode: "v2", name: "WrapSource"))
    }

    private func operations(_ compile: @escaping (CherriEditorBuildRequest) async throws -> CompiledShortcut)
        -> CherriPreviewEditTransaction.Operations {
        let live = CherriPreviewEditTransaction.Operations.live
        return .init(editSource: live.editSource, decompile: live.decompile, compile: compile)
    }

    private func call(_ spelling: String, in compiled: CompiledShortcut) throws -> Int {
        let bytes = Array(compiled.sourceRequest.source.utf8)
        let entries = try XCTUnwrap(compiled.previewSourceMap).entries.filter {
            $0.callStart >= 0 && $0.callStart < $0.callEnd && $0.callEnd <= bytes.count
                && bytes[$0.callStart..<$0.callEnd].elementsEqual(spelling.utf8)
        }
        XCTAssertEqual(entries.count, 1)
        return try XCTUnwrap(entries.first).actionIndex
    }

    func testAllWrappersPrepareExactUnicodeEOFSourceBeforeAnyCompilerCall() async throws {
        let source = "show(\"שָׁלוֹם 👩‍💻\")"
        let original = try await compile(source)
        let index = try call(source, in: original)
        let cases: [(NativeStructureWrapRequest, String)] = [
            (.conditional(true), "if true {\n" + source + "\n}"),
            (.repeatCount(3), "repeat 3 {\n" + source + "\n}"),
            (.repeatEach(["א", "B"]), "for _ in [\"א\", \"B\"] {\n" + source + "\n}"),
            (.menu(.init(prompt: "בחר", choices: ["A", "ב"], selectedChoice: 1)),
             "menu(\"בחר\") {\ncase \"A\" {\nnothing()\n}\ncase \"ב\" {\n" + source + "\n}\n}")
        ]
        for (request, expected) in cases {
            var calls = 0
            let prepared = try request.prepareSource(actionIndex: index, original: original,
                operations: operations { request in
                    calls += 1
                    return try await CherriCompiler.compile(request: request)
                })
            XCTAssertEqual(calls, 0, "Exact source is available before starting template compilation")
            XCTAssertTrue(prepared.source.utf8.elementsEqual(expected.utf8))
            XCTAssertThrowsError(try prepared.verify(original.plist), "An unprepared template must not authorize a preview")
            try await prepared.prepareVerification()
            XCTAssertEqual(calls, 1)
            let rebuilt = try await CherriCompiler.compile(request: original.sourceRequest.replacingSource(prepared.source))
            try prepared.verify(rebuilt.plist)
            XCTAssertEqual(try prepared.identityOrder(for: rebuilt.plist).count,
                           try NativeShortcutAction.decode(rebuilt.plist).count)
            try await prepared.prepareVerification()
            XCTAssertEqual(calls, 1, "Repeated history adoption reuses the one exact template proof")
        }
    }

    func testNestedCRLFSelectionUsesTheOriginalDelimiterAndGraphProof() async throws {
        let source = "if true {\r\n  show(\"שלום\")\r\n  wait(2)\r\n}\r\nwait(3)"
        let original = try await compile(source)
        let indices = try [call("show(\"שלום\")", in: original), call("wait(2)", in: original)]
        let prepared = try NativeStructureWrapRequest.conditional(false).prepareSource(
            actionIndex: indices[0], actionIndices: indices, original: original)
        let expected = "if true {\r\n  if false {\r\n  show(\"שלום\")\r\n  wait(2)\r\n  }\r\n}\r\nwait(3)"
        XCTAssertTrue(prepared.source.utf8.elementsEqual(expected.utf8))
        try await prepared.prepareVerification()
        let rebuilt = try await CherriCompiler.compile(request: original.sourceRequest.replacingSource(prepared.source))
        try prepared.verify(rebuilt.plist)
    }

    func testNonadjacentCrossBranchAndEscapingReferenceSelectionsFailBeforeCompilation() async throws {
        let cases: [(String, [String])] = [
            ("wait(1)\nwait(2)\nwait(3)", ["wait(1)", "wait(3)"]),
            ("if true {\n wait(1)\n} else {\n wait(2)\n}", ["wait(1)", "wait(2)"]),
            ("let greeting = text(\"שלום\")\nshow(greeting)", ["text(\"שלום\")"])
        ]
        var calls = 0
        let observed = operations { request in
            calls += 1
            return try await CherriCompiler.compile(request: request)
        }
        for (source, spellings) in cases {
            let original = try await compile(source)
            let indices = try spellings.map { try call($0, in: original) }
            XCTAssertThrowsError(try NativeStructureWrapRequest.conditional(true).prepareSource(
                actionIndex: indices[0], actionIndices: indices, original: original, operations: observed))
        }
        XCTAssertEqual(calls, 0, "Unsafe source must never be published while awaiting a template")
    }

    func testGeneratedOriginsAndInvalidWrapperInputsRemainRejectedSynchronously() async throws {
        let original = try await compile("wait(1)")
        let actions = try NativeShortcutAction.decode(original.plist)
        let generated = try XCTUnwrap(actions.last { $0.identifier == "is.workflow.actions.nothing" }).id
        XCTAssertThrowsError(try NativeStructureWrapRequest.conditional(true).prepareSource(
            actionIndex: generated, original: original))
        for request: NativeStructureWrapRequest in [
            .repeatCount(0), .repeatCount(1_000_001), .repeatEach([]),
            .menu(.init(prompt: "", choices: ["same", "same"], selectedChoice: 0))
        ] {
            XCTAssertThrowsError(try request.prepareSource(actionIndex: 0, original: original))
        }
    }

    @MainActor
    private final class Gate {
        var arrival: (() -> Void)?
        private var continuation: CheckedContinuation<Void, Never>?
        private var opened = false
        func pause() async {
            if opened { return }
            await withCheckedContinuation { continuation in
                self.continuation = continuation
                arrival?()
            }
        }
        func release() {
            opened = true
            continuation?.resume()
            continuation = nil
        }
    }

    func testConcurrentHistoryWaitersShareOneRealTemplateCompilation() async throws {
        let original = try await compile("wait(1)\nwait(2)")
        let gate = Gate()
        defer { gate.release() }
        let started = expectation(description: "Original template compile requested")
        gate.arrival = { started.fulfill() }
        var calls = 0
        let prepared = try NativeStructureWrapRequest.repeatCount(2).prepareSource(
            actionIndex: 0, original: original, operations: operations { request in
                calls += 1
                await gate.pause()
                return try await CherriCompiler.compile(request: request)
            })
        let first = Task { try await prepared.prepareVerification() }
        await fulfillment(of: [started], timeout: 3)
        let second = Task { try await prepared.prepareVerification() }
        gate.release()
        try await first.value
        try await second.value
        XCTAssertEqual(calls, 1)
        let rebuilt = try await CherriCompiler.compile(request: original.sourceRequest.replacingSource(prepared.source))
        try prepared.verify(rebuilt.plist)
    }

    func testDifferentRealTemplateRequestCannotAuthorizeThePublishedSource() async throws {
        let original = try await compile("wait(1)")
        let unrelated = try await compile("wait(0)")
        let prepared = try NativeStructureWrapRequest.conditional(true).prepareSource(
            actionIndex: 0, original: original, operations: operations { _ in unrelated })
        do {
            try await prepared.prepareVerification()
            XCTFail("A different real compile request must be rejected")
        } catch {
            guard case .stale? = error as? NativeStructureError else {
                return XCTFail("Expected the exact template request guard, got: \(error)")
            }
        }
        XCTAssertEqual(prepared.source, "if true {\nwait(1)\n}")
        XCTAssertThrowsError(try prepared.verify(unrelated.plist))
    }

    @MainActor
    private final class HistoryState {
        var document = CherriDocument(text: "wait(1)\nwait(2)")
        var pending: CherriActionIdentityRevision?
        let manager = UndoManager()
        let history = CherriSourceUndoHistory()
        var failures: [CherriSourceUndoHistory.Failure] = []
        var request: CherriEditorBuildRequest {
            .init(source: document.text, mode: "v2", name: "WrapHistory",
                  document: document.compileContext(fileURL: nil, assetRevision: 0))
        }
    }

    func testUndoRedoDuringTemplatePreparationRejectsLateRequestsAndKeepsWrapperIDs() async throws {
        let s = HistoryState()
        s.manager.groupsByEvent = false
        let original = try await CherriCompiler.compile(request: s.request)
        let ids = Dictionary(uniqueKeysWithValues: try NativeShortcutAction.decode(original.plist).map { ($0.id, UUID()) })
        let selected = Set([try XCTUnwrap(ids[0]).uuidString])
        let gate = Gate()
        defer { gate.release() }
        let started = expectation(description: "Template pending while source is already published")
        gate.arrival = { started.fulfill() }
        var calls = 0
        let prepared = try NativeStructureWrapRequest.conditional(true).prepareSource(
            actionIndex: 0, original: original, operations: operations { request in
                calls += 1
                await gate.pause()
                return try await CherriCompiler.compile(request: request)
            })
        let before = s.document.sourceUndoSnapshot
        let change = try CherriActionIdentityChange(documentID: before.documentID,
            original: original, identities: ids, selectedActionIDs: selected,
            updatedRequest: s.request.replacingSource(prepared.source),
            prepareVerification: prepared.prepareVerification,
            identityOrder: prepared.identityOrder(for:), verify: prepared.verify)
        try s.history.registerChange(from: before,
            to: .init(documentID: before.documentID, source: prepared.source), using: s.manager,
            actionName: "Wrap", current: { s.document.sourceUndoSnapshot },
            restore: { snapshot in
                s.document.text = snapshot.source
                s.pending = change.revision(restoring: snapshot)?.restoringVerifiedHistory(
                    s.request, documentID: snapshot.documentID)
            }, rejected: { s.failures.append($0) })
        s.document.text = prepared.source
        s.pending = change.after
        let obsoleteRequest = s.request
        XCTAssertEqual(s.document.text, "if true {\nwait(1)\n}\nwait(2)")
        let first = Task { try await change.after.prepareVerification() }
        await fulfillment(of: [started], timeout: 3)
        s.manager.undo()
        XCTAssertEqual(s.document.text, before.source)
        let restored = try XCTUnwrap(s.pending)
        try await restored.prepareVerification()
        let restoredCompile = try await CherriCompiler.compile(request: s.request)
        XCTAssertEqual(try restored.identities(for: restoredCompile, documentID: before.documentID), ids)
        s.manager.redo()
        gate.release()
        try await first.value
        let current = try XCTUnwrap(s.pending)
        try await current.prepareVerification()
        let obsolete = try await CherriCompiler.compile(request: obsoleteRequest)
        XCTAssertThrowsError(try current.identities(for: obsolete, documentID: before.documentID))
        let rebuilt = try await CherriCompiler.compile(request: s.request)
        let allocated = try current.identities(for: rebuilt, documentID: before.documentID)
        XCTAssertEqual(current.selection(for: allocated), selected)
        s.manager.undo()
        s.manager.redo()
        let redo = try XCTUnwrap(s.pending)
        try await redo.prepareVerification()
        let repeated = try await CherriCompiler.compile(request: s.request)
        XCTAssertEqual(try redo.identities(for: repeated, documentID: before.documentID), allocated)
        XCTAssertEqual(calls, 1)
        XCTAssertTrue(s.failures.isEmpty)
    }
}
