import CodeEditorView
import Combine
import Foundation
import LanguageSupport
import SwiftUI
import UIKit
import XCTest
@testable import Cherri

@MainActor
private final class VisualUndoState: ObservableObject {
    let documentID = UUID()
    @Published var source: String
    @Published var position = CodeEditor.Position()
    @Published var messages: Set<TextLocated<Message>> = []
    @Published var mode: CherriWorkspaceDisplayMode = .code
    @Published var fraction = 0.5
    @Published var publication = 0
    var renderedMode: CherriWorkspaceDisplayMode?
    var renderedPublication = -1
    var renderedSource = ""
    var restored = 0
    var rejected: [String] = []
    let session = CherriSourceEditorSession()
    weak var nativeView: UITextView?
    private var rejectionObservation: AnyCancellable?
    init(source: String) {
        self.source = source
        rejectionObservation = session.$notice.compactMap { $0 }.sink { [weak self] notice in
            self?.rejected.append(notice)
        }
    }
    var snapshot: CherriSourceUndoHistory.Snapshot { .init(documentID: documentID, source: source) }
}

private struct VisualUndoRenderWitness: UIViewRepresentable {
    let state: VisualUndoState
    let source: String
    let mode: CherriWorkspaceDisplayMode
    let publication: Int
    func makeUIView(context: Context) -> UIView { UIView() }
    func updateUIView(_ view: UIView, context: Context) {
        DispatchQueue.main.async {
            state.renderedSource = source
            state.renderedMode = mode
            state.renderedPublication = publication
        }
    }
}

private struct VisualUndoFixture: View {
    @ObservedObject var state: VisualUndoState
    var body: some View {
        CherriWorkspaceLayout(mode: state.mode, horizontal: false, fraction: $state.fraction) {
            CodeEditor(text: $state.source, position: $state.position, messages: $state.messages,
                       language: .cherri(), layout: .init(showMinimap: false, wrapText: true))
                .environment(\.codeEditorNativeViewObserver, { view, attached in
                    if attached { state.nativeView = view }
                    else if state.nativeView === view { state.nativeView = nil }
                    state.session.bind(view, attached: attached,
                        current: { [weak state] in state?.snapshot },
                        write: { [weak state] source in
                            state?.source = source
                            state?.publication += 1
                        }, restored: { [weak state] in state?.restored += 1 })
                })
        } preview: {
            Color(uiColor: .secondarySystemBackground)
        }
        .background {
            VisualUndoRenderWitness(state: state, source: state.source, mode: state.mode,
                                    publication: state.publication).frame(width: 0, height: 0)
        }
    }
}

/// The shipped layout keeps the original CodeView in its window in Visual mode.
/// Exercise that actual hiding path before ever focusing or typing in the editor.
@MainActor
final class CherriNativeSourceUndoVisualModeTests: XCTestCase {
    func testVisualModeCanUndoAndRedoSourceBeforeFirstResponderOrTyping() async throws {
        let scene = try XCTUnwrap(UIApplication.shared.connectedScenes.compactMap { $0 as? UIWindowScene }.first)
        let original = "let title = \"שלום 🌍\"\nshow(title)\n"
        let changed = "let title = \"changed 🌍\"\nshow(title)\n"
        let state = VisualUndoState(source: original)
        let previousKeyWindow = scene.windows.first { $0.isKeyWindow }
        let window = UIWindow(windowScene: scene)
        let host = UIHostingController(rootView: VisualUndoFixture(state: state).frame(width: 320, height: 280))
        window.rootViewController = host
        window.makeKeyAndVisible()
        defer {
            window.isHidden = true
            window.rootViewController = nil
            previousKeyWindow?.makeKeyAndVisible()
        }
        host.view.layoutIfNeeded()

        func editors(in view: UIView) -> [UITextView] {
            if let editor = view as? UITextView { return editor.isSelectable ? [editor] : [] }
            return view.subviews.flatMap { editors(in: $0) }
        }
        let ready = expectation(for: NSPredicate { _, _ in
            MainActor.assumeIsolated {
                let values = editors(in: host.view)
                return values.count == 1 && values[0].text.utf8.elementsEqual(original.utf8)
                    && state.renderedMode == .code && state.nativeView === values[0]
            }
        }, evaluatedWith: nil)
        await fulfillment(of: [ready], timeout: 5)
        let editor = try XCTUnwrap(editors(in: host.view).first)
        XCTAssertFalse(editor.isFirstResponder)
        state.mode = .preview
        let hidden = expectation(for: NSPredicate { _, _ in
            MainActor.assumeIsolated { state.renderedMode == .preview }
        }, evaluatedWith: nil)
        await fulfillment(of: [hidden], timeout: 5)
        // This is the same public window-scoped operation used by the existing
        // WorkspacePaneInputBoundary on the Code-to-Visual transition.
        let endEditingResult = window.endEditing(true)
        XCTAssertFalse(editor.isFirstResponder)
        XCTAssertTrue(editor.window === window)
        XCTAssertTrue(editors(in: host.view).first === editor)

        let session = state.session
        XCTAssertTrue(state.nativeView === editor)
        let manager = try XCTUnwrap(editor.undoManager,
                                   "Visual source editing needs the original manager before any code typing")
        defer { session.detach() }
        XCTAssertTrue(manager === editor.undoManager)
        XCTAssertFalse(manager.canUndo)
        XCTAssertFalse(manager.canRedo)

        func settled(_ expected: String, undo: Bool, redo: Bool) async {
            let publication = state.publication
            let update = expectation(for: NSPredicate { _, _ in
                MainActor.assumeIsolated {
                    state.renderedMode == .preview && state.renderedPublication == publication
                        && state.renderedSource.utf8.elementsEqual(expected.utf8)
                        && session.canUndo == undo && session.canRedo == redo
                }
            }, evaluatedWith: nil)
            await fulfillment(of: [update], timeout: 5)
            XCTAssertEqual(Array(state.source.utf8), Array(expected.utf8))
            XCTAssertEqual(Array(editor.text.utf8), Array(expected.utf8))
            XCTAssertTrue(editor.undoManager === manager)
            XCTAssertFalse(editor.isFirstResponder, "Undo/redo must not focus the hidden editor")
            XCTAssertEqual(session.canUndo, undo)
            XCTAssertEqual(session.canRedo, redo)
            XCTAssertEqual(manager.canUndo, undo)
            XCTAssertEqual(manager.canRedo, redo)
            XCTAssertTrue(state.rejected.isEmpty)
        }
        XCTAssertTrue(try session.publish(changed, actionName: "Synthetic validated visual edit"))
        await settled(changed, undo: true, redo: false)
        XCTAssertTrue(session.canUndo)
        session.undo()
        await settled(original, undo: false, redo: true)
        XCTAssertTrue(session.canRedo)
        session.redo()
        await settled(changed, undo: true, redo: false)
        XCTAssertEqual(state.restored, 2)
        print("[CHERRI_NATIVE_VISUAL_UNDO] endEditingResult=\(endEditingResult) firstResponder=\(editor.isFirstResponder) restored=\(state.restored) rejected=\(state.rejected.count) canUndo=\(session.canUndo) canRedo=\(session.canRedo) exactDocument=\(state.source.utf8.elementsEqual(changed.utf8)) exactEditor=\(editor.text.utf8.elementsEqual(changed.utf8))")
    }
}
