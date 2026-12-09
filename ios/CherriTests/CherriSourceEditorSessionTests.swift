import CodeEditorView
import LanguageSupport
import SwiftUI
import UIKit
import XCTest
@testable import Cherri

@MainActor
final class CherriSourceEditorSessionTests: XCTestCase {
    @MainActor
    private final class DocumentBox: ObservableObject {
        @Published var document: CherriDocument
        @Published var position = CodeEditor.Position()
        @Published var messages: Set<TextLocated<Message>> = []
        let session = CherriSourceEditorSession()
        weak var nativeView: UITextView?
        var restores = 0
        init(_ source: String) { document = CherriDocument(text: source) }
    }

    private struct EditorHost: View {
        @ObservedObject var box: DocumentBox
        var body: some View {
            CodeEditor(text: $box.document.text, position: $box.position,
                       messages: $box.messages, language: .cherri(),
                       layout: CodeEditor.LayoutConfiguration(showMinimap: false, wrapText: true))
                .environment(\.codeEditorNativeViewObserver, { view, attached in
                    if attached { box.nativeView = view }
                    else if box.nativeView === view { box.nativeView = nil }
                    box.session.bind(view, attached: attached,
                        current: { [weak box] in box?.document.sourceUndoSnapshot },
                        write: { [weak box] in box?.document.text = $0 },
                        restored: { [weak box] in box?.restores += 1 })
                })
        }
    }

    @MainActor
    private struct Host {
        let box: DocumentBox
        let window: UIWindow
        let priorWindow: UIWindow?
        let editor: UITextView
        let manager: UndoManager
        func close() {
            box.session.detach()
            window.isHidden = true
            window.rootViewController = nil
            priorWindow?.makeKey()
        }
    }

    private func wait(_ predicate: @escaping @MainActor () -> Bool) async -> Bool {
        let deadline = ProcessInfo.processInfo.systemUptime + 5
        while ProcessInfo.processInfo.systemUptime < deadline {
            if predicate() { return true }
            try? await Task.sleep(for: .milliseconds(25))
        }
        return predicate()
    }

    private func host(_ source: String) async throws -> Host {
        let scene = try XCTUnwrap(UIApplication.shared.connectedScenes.compactMap { $0 as? UIWindowScene }.first)
        let prior = scene.windows.first { $0.isKeyWindow }
        let window = UIWindow(windowScene: scene)
        let box = DocumentBox(source)
        window.rootViewController = UIHostingController(rootView: EditorHost(box: box))
        window.makeKeyAndVisible()
        let ready = await wait {
            guard let editor = box.nativeView, editor.window === window else { return false }
            return (editor.text ?? "").utf8.elementsEqual(source.utf8) && editor.undoManager != nil
        }
        guard ready, let editor = box.nativeView, let manager = editor.undoManager else {
            box.session.detach(); window.isHidden = true; window.rootViewController = nil; prior?.makeKey()
            XCTFail("The actual pinned CodeEditor must report its own attached native view and manager")
            throw CocoaError(.coderReadCorrupt)
        }
        return Host(box: box, window: window, priorWindow: prior, editor: editor, manager: manager)
    }

    private func exact(_ host: Host, _ source: String, file: StaticString = #filePath, line: UInt = #line) {
        XCTAssertEqual(Array(host.box.document.text.utf8), Array(source.utf8), file: file, line: line)
        XCTAssertEqual(Array((host.editor.text ?? "").utf8), Array(source.utf8), file: file, line: line)
        XCTAssertTrue(host.box.nativeView === host.editor, file: file, line: line)
        XCTAssertTrue(host.editor.undoManager === host.manager, file: file, line: line)
    }

    func testActualEditorUndoRedoRestoresExactSourceAndSelection() async throws {
        let before = "// שָׁלוֹם 👩‍💻\r\ntext(\"e\u{301}\")\r\n"
        let after = before + "// preserved identity 1234\r\n"
        let h = try await host(before)
        defer { h.close() }
        let selection = NSRange(location: 3, length: 8)
        h.editor.selectedRange = selection
        let action = h.box.document.beginEditorAction()
        XCTAssertTrue(try h.box.session.publish(after, actionName: "Edit Source"))
        exact(h, after)
        XCTAssertEqual(h.editor.selectedRange, selection)
        XCTAssertTrue(h.manager.canUndo)
        h.manager.undo()
        exact(h, before)
        XCTAssertEqual(h.editor.selectedRange, selection)
        XCTAssertFalse(h.box.document.acceptsEditorAction(action), "Returning to the same bytes must not revive an old revision")
        XCTAssertTrue(h.manager.canRedo)
        h.manager.redo()
        exact(h, after)
        XCTAssertEqual(h.editor.selectedRange, selection)
        XCTAssertEqual(h.box.restores, 2)
    }

    func testCoalescedParameterSessionPreservesExactSourceAndNativePositions() async throws {
        let before = "// שָׁלוֹם 👩‍💻\r\nshow(\"first\")\r\n"
        let h = try await host(before)
        defer { h.close() }
        let closed = await wait { h.manager.groupingLevel == 0 }
        XCTAssertTrue(closed)
        guard closed else { return }
        let automatic = h.manager.groupsByEvent
        h.manager.groupsByEvent = false
        defer { h.manager.groupsByEvent = automatic }
        let selection = NSRange(location: before.utf16.count, length: 0)
        h.editor.selectedRange = selection
        let owner = UUID()
        let sources = [
            before.replacingOccurrences(of: "\"first\"", with: "\"\""),
            before.replacingOccurrences(of: "\"first\"", with: "[\"ש"),
            before.replacingOccurrences(of: "\"first\"", with: "[\"שלום e\u{301}\", \"👩‍💻\"]")
        ]
        for source in sources {
            XCTAssertTrue(try h.box.session.publish(source, actionName: "Edit Parameter", coalescingID: owner))
            exact(h, source)
        }
        let final = try XCTUnwrap(sources.last)
        let finalSelection = h.editor.selectedRange
        XCTAssertEqual(finalSelection, NSRange(location: final.utf16.count, length: 0))
        h.manager.undo()
        exact(h, before)
        XCTAssertEqual(h.editor.selectedRange, selection)
        h.manager.redo()
        exact(h, final)
        XCTAssertEqual(h.editor.selectedRange, finalSelection)

        // A later presentation is a separate native Undo target even though
        // it edits the same parameter and has the same user-facing action name.
        let later = final + "// next presentation\r\n"
        XCTAssertTrue(try h.box.session.publish(later, actionName: "Edit Parameter", coalescingID: UUID()))
        h.manager.undo()
        exact(h, final)
        h.manager.undo()
        exact(h, before)
        h.manager.redo()
        exact(h, final)
        h.manager.redo()
        exact(h, later)
    }

    func testProgrammaticHistoryInterleavesWithActualKeyboardUndo() async throws {
        let before = "text(\"before\")\n"
        let h = try await host(before)
        defer { h.close() }
        XCTAssertTrue(h.editor.becomeFirstResponder())
        let closed = await wait { h.manager.groupingLevel == 0 }
        XCTAssertTrue(closed)
        guard closed else { return }
        let automatic = h.manager.groupsByEvent
        h.manager.groupsByEvent = false
        defer { h.manager.groupsByEvent = automatic }
        h.editor.selectedRange = NSRange(location: before.utf16.count, length: 0)
        h.manager.beginUndoGrouping()
        h.editor.insertText("// keyboard\n")
        h.manager.endUndoGrouping()
        let typed = before + "// keyboard\n"
        exact(h, typed)
        XCTAssertTrue(try h.box.session.publish(typed + "// action\n", actionName: "Edit Source"))
        h.manager.undo()
        exact(h, typed)
        h.manager.undo()
        exact(h, before)
        h.manager.redo()
        exact(h, typed)
        h.manager.redo()
        exact(h, typed + "// action\n")
    }

    func testCanonicalEquivalentNativeAndProgrammaticEditsRemainByteExact() async throws {
        let composed = "text(\"é\")\n", decomposed = "text(\"e\u{301}\")\n"
        XCTAssertEqual(composed, decomposed)
        let h = try await host(composed)
        defer { h.close() }
        XCTAssertTrue(try h.box.session.publish(decomposed, actionName: "Edit Source"))
        exact(h, decomposed)
        h.manager.undo(); exact(h, composed)
        h.manager.redo(); exact(h, decomposed)
        XCTAssertTrue(h.editor.becomeFirstResponder())
        let value = ((h.editor.text ?? "") as NSString).range(of: "e\u{301}")
        h.editor.selectedRange = value
        h.editor.insertText("é")
        exact(h, composed)
    }

    func testDocumentSwitchAndDetachedEditorCannotReceiveOldUndo() async throws {
        let h = try await host("text(\"first\")\n")
        defer { h.close() }
        try h.box.session.publish("text(\"second\")\n", actionName: "Edit Source")
        h.box.document = CherriDocument(text: "text(\"different document\")\n")
        h.manager.undo()
        XCTAssertEqual(h.box.document.text, "text(\"different document\")\n")
        let synchronized = await wait {
            (h.editor.text ?? "").utf8.elementsEqual(h.box.document.text.utf8)
        }
        XCTAssertTrue(synchronized)
        h.box.session.detach()
        XCTAssertThrowsError(try h.box.session.publish("replacement", actionName: "Edit Source"))
        XCTAssertEqual(h.box.document.text, "text(\"different document\")\n")
    }

    func testDetachingRemovesOnlySessionEntriesFromActualNativeManager() async throws {
        final class ForeignTarget { var value = 0 }
        let h = try await host("text(\"before\")\n")
        defer { h.close() }
        let closed = await wait { h.manager.groupingLevel == 0 }
        XCTAssertTrue(closed)
        guard closed else { return }
        let automatic = h.manager.groupsByEvent
        h.manager.groupsByEvent = false
        defer { h.manager.groupsByEvent = automatic }
        let other = ForeignTarget()
        h.manager.beginUndoGrouping()
        h.manager.registerUndo(withTarget: other) { $0.value = 1 }
        h.manager.endUndoGrouping()
        try h.box.session.publish("text(\"after\")\n", actionName: "Edit Source")
        h.box.session.detach()
        XCTAssertTrue(h.manager.canUndo)
        h.manager.undo()
        XCTAssertEqual(other.value, 1)
        exact(h, "text(\"after\")\n")
    }

    func testRejectedPublicationRollsBackOnlyTheSameDocument() async throws {
        let before = "text(\"before\")\n", after = "text(\"after\")\n"
        let h = try await host(before)
        defer { h.close() }
        let selection = NSRange(location: 2, length: 3)
        h.editor.selectedRange = selection
        var mode = 0
        h.box.session.bind(h.editor, attached: true,
            current: { h.box.document.sourceUndoSnapshot },
            write: { source in
                if source == after {
                    if mode == 0 { return }
                    if mode == 1 {
                        h.box.document.text = source
                        h.editor.textStorage.replaceCharacters(
                            in: NSRange(location: 0, length: h.editor.textStorage.length), with: "unexpected native source")
                    } else {
                        h.box.document = CherriDocument(text: "new document")
                    }
                } else { h.box.document.text = source }
            }, restored: {})
        XCTAssertThrowsError(try h.box.session.publish(after, actionName: "Rejected Writer"))
        exact(h, before)
        XCTAssertEqual(h.editor.selectedRange, selection)
        mode = 1
        XCTAssertThrowsError(try h.box.session.publish(after, actionName: "Native Mismatch"))
        exact(h, before)
        XCTAssertEqual(h.editor.selectedRange, selection)
        mode = 2
        XCTAssertThrowsError(try h.box.session.publish(after, actionName: "Changed Document"))
        XCTAssertEqual(h.box.document.text, "new document", "Rollback must never write into a replacement document")
    }
    func testActualNativeFindReplacePublishesSourceAndRetainsKeyboardUndo() async throws {
        let before = "text(\"before before שלום 🌍\")\n"
        let after = "text(\"after after שלום 🌍\")\n"
        let h = try await host(before)
        defer { h.close() }
        let action = h.box.document.beginEditorAction()
        XCTAssertTrue(h.box.session.showFind(replacing: true,
            documentID: h.box.document.sourceUndoSnapshot.documentID))
        let find = try XCTUnwrap(h.editor.findInteraction)
        let visible = await wait { find.isFindNavigatorVisible && find.activeFindSession != nil }
        XCTAssertTrue(visible, "The original UIKit Find panel must actually be presented")
        let search = try XCTUnwrap(find.activeFindSession)
        XCTAssertTrue(search.supportsReplacement)
        find.searchText = "before"
        search.performSearch(query: "before", options: nil)
        let found = await wait { search.resultCount == 2 }
        XCTAssertTrue(found, "The actual native search must locate both original matches")
        exact(h, before)
        search.replaceAll(searchQuery: "before", replacementString: "after", options: nil)
        let replaced = await wait { h.box.document.text.utf8.elementsEqual(after.utf8) }
        XCTAssertTrue(replaced, "Native replacement must publish through the real CodeEditor binding")
        exact(h, after)
        XCTAssertFalse(h.box.document.acceptsEditorAction(action))
        XCTAssertTrue(h.editor.undoManager === h.manager)
        h.box.session.dismissFind()
        let closed = await wait { !find.isFindNavigatorVisible && h.manager.groupingLevel == 0 }
        XCTAssertTrue(closed)
        XCTAssertTrue(h.manager.canUndo)
        h.box.session.undo()
        exact(h, before)
        XCTAssertTrue(h.manager.canRedo)
        h.box.session.redo()
        exact(h, after)
    }

    func testNativeFindRejectsStaleDocumentDetachedViewAndReadOnlyReplacement() async throws {
        let source = "text(\"original\")\n"
        let h = try await host(source)
        defer { h.close() }
        let identity = h.box.document.sourceUndoSnapshot.documentID
        XCTAssertFalse(h.box.session.showFind(replacing: false, documentID: UUID()))
        h.editor.isEditable = false
        XCTAssertFalse(h.box.session.showFind(replacing: true, documentID: identity))
        XCTAssertTrue(h.box.session.showFind(replacing: false, documentID: identity))
        let find = try XCTUnwrap(h.editor.findInteraction)
        let visible = await wait { find.isFindNavigatorVisible }
        XCTAssertTrue(visible)
        exact(h, source)
        h.box.session.dismissFind()
        h.editor.isEditable = true
        h.editor.isSelectable = false
        XCTAssertFalse(h.box.session.showFind(replacing: false, documentID: identity))
        h.editor.isSelectable = true
        h.box.session.detach()
        XCTAssertFalse(h.box.session.showFind(replacing: false, documentID: identity))
        exact(h, source)
    }

}
