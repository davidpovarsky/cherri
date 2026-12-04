import CodeEditorView
import Foundation
import LanguageSupport
import SwiftUI
import UIKit
import XCTest
@testable import Cherri

@MainActor
private final class NativeSourceUndoState: ObservableObject {
    let documentID = UUID()
    @Published var source: String
    @Published var position = CodeEditor.Position()
    @Published var messages: Set<TextLocated<Message>> = []
    @Published var publication = 0
    var renderedPublication = -1
    var renderedSource = ""
    var restored: [String] = []
    var rejected: [CherriSourceUndoHistory.Failure] = []

    init(source: String) { self.source = source }
    var snapshot: CherriSourceUndoHistory.Snapshot { .init(documentID: documentID, source: source) }
}

/// Observe a completed SwiftUI update turn, including the original CodeEditor's
/// updateUIView. The counter also distinguishes canonically equal Unicode edits.
private struct NativeUndoRenderWitness: UIViewRepresentable {
    let source: String
    let publication: Int
    let rendered: (String, Int) -> Void

    func makeUIView(context: Context) -> UIView { UIView() }
    func updateUIView(_ uiView: UIView, context: Context) {
        DispatchQueue.main.async { rendered(source, publication) }
    }
}

private struct NativeSourceUndoFixture: View {
    @ObservedObject var state: NativeSourceUndoState

    var body: some View {
        CodeEditor(text: $state.source, position: $state.position, messages: $state.messages,
                   language: .cherri(), layout: .init(showMinimap: false, wrapText: true))
            .background {
                NativeUndoRenderWitness(source: state.source, publication: state.publication) { source, publication in
                    state.renderedSource = source
                    state.renderedPublication = publication
                }.frame(width: 0, height: 0)
            }
    }
}

@MainActor
final class CherriNativeSourceUndoTests: XCTestCase {
    private func exercise(_ versions: [String]) async throws {
        XCTAssertEqual(versions.count, 3)
        let scene = try XCTUnwrap(UIApplication.shared.connectedScenes.compactMap { $0 as? UIWindowScene }.first)
        let state = NativeSourceUndoState(source: versions[0])
        let previousKeyWindow = scene.windows.first { $0.isKeyWindow }
        let window = UIWindow(windowScene: scene)
        let host = UIHostingController(rootView: NativeSourceUndoFixture(state: state).frame(width: 320, height: 240))
        window.rootViewController = host
        window.makeKeyAndVisible()
        defer {
            window.isHidden = true
            window.rootViewController = nil
            previousKeyWindow?.makeKeyAndVisible()
        }
        host.view.layoutIfNeeded()

        func editors(in root: UIView) -> [UITextView] {
            if let editor = root as? UITextView { return editor.isSelectable ? [editor] : [] }
            return root.subviews.flatMap { editors(in: $0) }
        }
        let ready = expectation(for: NSPredicate { _, _ in
            MainActor.assumeIsolated {
                let found = editors(in: host.view)
                return found.count == 1 && found[0].text.utf8.elementsEqual(versions[0].utf8)
                    && state.renderedPublication == 0
            }
        }, evaluatedWith: nil)
        await fulfillment(of: [ready], timeout: 5)
        let found = editors(in: host.view)
        XCTAssertEqual(found.count, 1)
        let editor = try XCTUnwrap(found.first)
        XCTAssertTrue(editor.becomeFirstResponder())
        let session = CherriNativeEditorSession()
        XCTAssertTrue(session.attach(editor, documentID: state.documentID, source: state.source))
        let manager = try XCTUnwrap(session.undoManager(for: state.documentID, source: state.source))
        XCTAssertTrue(editor.undoManager === manager)
        XCTAssertFalse(manager.canUndo, "The isolated original editor starts with no source edits")
        XCTAssertFalse(manager.canRedo)
        let history = session.sourceHistory
        defer { session.detach(documentID: state.documentID) }

        func publish(_ source: String) {
            // Public UIKit text assignment must complete in the same undo event
            // before SwiftUI's later binding update. Position is untouched.
            guard session.replaceNativeSource(from: state.source, to: source, documentID: state.documentID) else {
                XCTFail("The original session must accept this exact validated source transition")
                return
            }
            state.source = source
            state.publication += 1
        }
        func checkSettled(_ expected: String) async {
            let publication = state.publication
            let settled = expectation(for: NSPredicate { _, _ in
                MainActor.assumeIsolated {
                    state.renderedPublication == publication
                        && state.renderedSource.utf8.elementsEqual(expected.utf8)
                        && state.source.utf8.elementsEqual(expected.utf8)
                        && editor.text.utf8.elementsEqual(expected.utf8)
                }
            }, evaluatedWith: nil)
            await fulfillment(of: [settled], timeout: 5)
            XCTAssertEqual(Array(state.source.utf8), Array(expected.utf8))
            XCTAssertEqual(Array(editor.text.utf8), Array(expected.utf8))
            XCTAssertTrue(editor.undoManager === manager)
            XCTAssertTrue(manager.isUndoRegistrationEnabled)
            XCTAssertTrue(state.rejected.isEmpty)
        }
        for source in versions.dropFirst() {
            XCTAssertTrue(try history.registerChange(
                from: state.snapshot, to: .init(documentID: state.documentID, source: source),
                using: manager, actionName: "Synthetic validated source edit",
                current: { state.snapshot }, restore: { snapshot in
                    state.restored.append(snapshot.source)
                    publish(snapshot.source)
                }, rejected: { state.rejected.append($0) }))
            publish(source)
            await checkSettled(source)
        }

        XCTAssertTrue(session.undo(documentID: state.documentID, source: state.source))
        await checkSettled(versions[1])
        XCTAssertTrue(manager.canUndo)
        XCTAssertTrue(manager.canRedo)
        XCTAssertTrue(session.undo(documentID: state.documentID, source: state.source))
        await checkSettled(versions[0])
        XCTAssertFalse(manager.canUndo, "Two source edits must produce exactly two undo entries")
        XCTAssertTrue(manager.canRedo)
        XCTAssertTrue(session.redo(documentID: state.documentID, source: state.source))
        await checkSettled(versions[1])
        XCTAssertTrue(manager.canRedo)
        XCTAssertTrue(session.redo(documentID: state.documentID, source: state.source))
        await checkSettled(versions[2])
        XCTAssertFalse(manager.canRedo, "UIKit must not add duplicate inverse entries")
        XCTAssertTrue(manager.canUndo)
        XCTAssertEqual(state.restored.map { Array($0.utf8) },
                       [versions[1], versions[0], versions[1], versions[2]].map { Array($0.utf8) })
        print("[CHERRI_NATIVE_SOURCE_UNDO] callbacks=\(state.restored.count) rejected=\(state.rejected.count) canUndo=\(manager.canUndo) canRedo=\(manager.canRedo) exactDocument=\(state.source.utf8.elementsEqual(versions[2].utf8)) exactEditor=\(editor.text.utf8.elementsEqual(versions[2].utf8)) renderedPublication=\(state.renderedPublication)")
    }

    func testOriginalAdapterRestoresTwoEditsAndRedoesAfterNativeBindingUpdates() async throws {
        let original = "// שלום 🌍\r\nlet title = \"A\"\r\nshow(title)\r\n"
        let second = original.replacingOccurrences(of: "\"A\"", with: "\"B\"")
        let third = original.replacingOccurrences(of: "\"A\"", with: "\"C\"")
        try await exercise([original, second, third])
    }

    func testCanonicalUnicodeChangesPreserveExactDocumentAndNativeEditorBytesAcrossUndoRedo() async throws {
        let composed = "let title = \"café שלום 🌍\"\r\nshow(title)\r\n"
        let decomposed = "let title = \"cafe\u{301} שלום 🌍\"\r\nshow(title)\r\n"
        XCTAssertEqual(composed, decomposed)
        XCTAssertNotEqual(Array(composed.utf8), Array(decomposed.utf8))
        try await exercise([composed, decomposed, composed])
    }
}
