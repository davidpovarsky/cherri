import CodeEditorView
import Foundation
import LanguageSupport
import SwiftUI
import UIKit
import XCTest
@testable import Cherri

@MainActor
private final class NavigationEditorState: ObservableObject {
    @Published var source: String
    @Published var position = CodeEditor.Position()
    @Published var messages: Set<TextLocated<Message>> = []
    @Published var navigation: CherriSourceNavigation?
    @Published var documentID: UUID? = UUID()
    @Published var resolutionSource: String?
    var revealed: ((UUID, Bool) -> Void)?
    var resolved: ((UITextView) -> Void)?

    init(source: String) { self.source = source }
}

private struct NavigationEditorFixture: View {
    @ObservedObject var state: NavigationEditorState

    var body: some View {
        CodeEditor(text: $state.source, position: $state.position, messages: $state.messages,
                   language: .cherri(), layout: .init(showMinimap: false, wrapText: true))
            .accessibilityIdentifier("cherriCodeEditor")
            .background {
                CherriSourceNavigationReveal(navigation: state.navigation, source: state.resolutionSource ?? state.source,
                    nativeEditorDocumentID: state.documentID, onNativeEditorResolved: { state.resolved?($0) }) { id, success in
                    state.revealed?(id, success)
                }.frame(width: 0, height: 0)
            }
    }
}

@MainActor
final class CherriSourceNavigationNativeTests: XCTestCase {
    func testNativeEditorDiscoveryUsesDocumentIdentityAndRejectsMismatchedSource() async throws {
        let scene = try XCTUnwrap(UIApplication.shared.connectedScenes.compactMap { $0 as? UIWindowScene }.first)
        let source = "let title = \"שלום 🌍\"\nshow(title)\n"
        let state = NavigationEditorState(source: source)
        let previousKeyWindow = scene.windows.first { $0.isKeyWindow }
        let window = UIWindow(windowScene: scene)
        let host = UIHostingController(rootView: NavigationEditorFixture(state: state).frame(width: 320, height: 240))
        window.rootViewController = host
        defer {
            window.isHidden = true
            window.rootViewController = nil
            previousKeyWindow?.makeKeyAndVisible()
        }
        let first = expectation(description: "Resolve the original native editor")
        var editors: [UITextView] = []
        state.resolved = { editor in
            editors.append(editor)
            first.fulfill()
        }
        window.makeKeyAndVisible()
        host.view.layoutIfNeeded()
        await fulfillment(of: [first], timeout: 5)
        let editor = try XCTUnwrap(editors.first)
        XCTAssertEqual(Array(editor.text.utf8), Array(source.utf8))

        let nextDocument = expectation(description: "A different document with identical text resolves again")
        state.resolved = { next in
            editors.append(next)
            nextDocument.fulfill()
        }
        state.documentID = UUID()
        await fulfillment(of: [nextDocument], timeout: 5)
        XCTAssertEqual(editors.count, 2)
        XCTAssertTrue(editors.allSatisfy { $0 === editor })

        let stale = expectation(description: "A mismatched source must never expose the native editor")
        stale.isInverted = true
        state.resolved = { _ in stale.fulfill() }
        state.resolutionSource = source + "// stale\n"
        state.documentID = UUID()
        await fulfillment(of: [stale], timeout: 1)

        let exact = expectation(description: "Exact source restores discovery for the current document")
        state.resolved = { next in
            editors.append(next)
            exact.fulfill()
        }
        state.resolutionSource = nil
        await fulfillment(of: [exact], timeout: 5)
        XCTAssertEqual(editors.count, 3)
        XCTAssertTrue(editors.allSatisfy { $0 === editor })
        XCTAssertEqual(Array(state.source.utf8), Array(source.utf8))
        XCTAssertEqual(Array(editor.text.utf8), Array(source.utf8))
        print("[CHERRI_NATIVE_EDITOR_DISCOVERY] callbacks=\(editors.count) originalEditorRetained=\(editors.allSatisfy { $0 === editor }) sourceUnchanged=\(state.source.utf8.elementsEqual(source.utf8))")
    }

    func testOriginalCodeEditorBindingSelectsAndRevealsWrappedUnicodeTarget() async throws {
        let scene = try XCTUnwrap(UIApplication.shared.connectedScenes.compactMap { $0 as? UIWindowScene }.first)
        let source = "// " + String(repeating: "שלום 🌍 wrapped ", count: 80)
            + "\nlet target = \"value\"\n" + String(repeating: "// spacer\n", count: 70) + "show(target)\n"
        let state = NavigationEditorState(source: source)
        let window = UIWindow(windowScene: scene)
        let host = UIHostingController(rootView: NavigationEditorFixture(state: state).frame(width: 320, height: 240))
        window.rootViewController = host
        window.makeKeyAndVisible()
        defer { window.isHidden = true; window.rootViewController = nil }
        host.view.layoutIfNeeded()

        func nativeEditor() -> UITextView? {
            var pending = [host.view!]
            var editors: [UITextView] = []
            while let view = pending.popLast() {
                if let editor = view as? UITextView, editor.isSelectable { editors.append(editor) }
                pending.append(contentsOf: view.subviews)
            }
            return editors.count == 1 ? editors[0] : nil
        }
        let ready = expectation(for: NSPredicate { _, _ in
            MainActor.assumeIsolated { nativeEditor()?.text?.utf16.elementsEqual(source.utf16) == true }
        }, evaluatedWith: nil)
        await fulfillment(of: [ready], timeout: 5)
        let editor = try XCTUnwrap(nativeEditor())
        print("[CHERRI_DEFINITION_NATIVE_VIEW] type=\(type(of: editor)) AXIdentifier=\(editor.accessibilityIdentifier ?? "nil")")
        var descendants: [UIView] = [editor]
        while let view = descendants.popLast() {
            if let textView = view as? UITextView {
                print("[CHERRI_DEFINITION_NATIVE_CHILD] type=\(type(of: textView)) selectable=\(textView.isSelectable) editable=\(textView.isEditable) utf16=\((textView.text ?? "").utf16.count)")
            }
            descendants.append(contentsOf: view.subviews)
        }
        state.position.selections = [NSRange(location: source.utf16.count, length: 0)]
        let caretReady = expectation(for: NSPredicate { _, _ in
            MainActor.assumeIsolated { editor.selectedRange.location == source.utf16.count }
        }, evaluatedWith: nil)
        await fulfillment(of: [caretReady], timeout: 5)
        editor.scrollRangeToVisible(editor.selectedRange)
        editor.layoutIfNeeded()
        let atEnd = expectation(for: NSPredicate { _, _ in
            MainActor.assumeIsolated { editor.contentOffset.y > 0 }
        }, evaluatedWith: nil)
        await fulfillment(of: [atEnd], timeout: 5)
        let previousOffset = editor.contentOffset.y
        XCTAssertGreaterThan(previousOffset, 0, "The real native editor must first be scrolled away from the declaration")

        let response = try await CherriCompiler.definition(source: source, line: 73, column: 7)
        let request = CherriCompletionRequest(source: source, selection: editor.selectedRange)
        let target = try CherriSourceNavigation.resolve(response, requested: request, current: request).get()
        XCTAssertEqual(target.selection, (source as NSString).range(of: "target"))
        let revealed = expectation(description: "The original UITextView revealed its selected definition")
        state.revealed = { id, success in
            XCTAssertEqual(id, target.id)
            XCTAssertTrue(success)
            revealed.fulfill()
        }
        state.navigation = target
        state.position.selections = [target.selection]
        await fulfillment(of: [revealed], timeout: 5)
        let start = try XCTUnwrap(editor.position(from: editor.beginningOfDocument, offset: target.selection.location))
        let visible = expectation(for: NSPredicate { _, _ in
            MainActor.assumeIsolated { editor.bounds.intersects(editor.caretRect(for: start)) }
        }, evaluatedWith: nil)
        await fulfillment(of: [visible], timeout: 5)
        XCTAssertEqual(editor.selectedRange, target.selection)
        XCTAssertEqual(Array((editor.text ?? "").utf16), Array(source.utf16))
        XCTAssertLessThan(editor.contentOffset.y, previousOffset)
        XCTAssertTrue(editor.bounds.intersects(editor.caretRect(for: start)), "The actual wrapped target must be inside the native viewport")
        print("[CHERRI_DEFINITION_NATIVE] selection=\(editor.selectedRange) offsetBefore=\(previousOffset) offsetAfter=\(editor.contentOffset.y) sourceUnchanged=true")
    }
}
