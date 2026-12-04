import CodeEditorView
import Foundation
import LanguageSupport
import SwiftUI
import UIKit
import XCTest
@testable import Cherri

final class CherriSourceNavigationTests: XCTestCase {
    private func response(_ start: CherriWirePosition, _ end: CherriWirePosition,
                          uri: String? = "file:///mobile.cherri", ok: Bool = true) -> CherriDefinitionResponse {
        CherriDefinitionResponse(ok: ok, uri: uri, range: CherriWireRange(start: start, end: end))
    }

    private func snapshot(_ source: String, selection: NSRange? = nil) -> CherriCompletionRequest {
        CherriCompletionRequest(source: source, selection: selection ?? NSRange(location: source.utf16.count, length: 0))
    }

    private func failure(_ result: Result<CherriSourceNavigation, CherriSourceNavigation.Failure>,
                         _ expected: CherriSourceNavigation.Failure,
                         file: StaticString = #filePath, line: UInt = #line) {
        switch result {
        case .failure(let actual): XCTAssertEqual(actual, expected, file: file, line: line)
        case .success: XCTFail("An unsupported location must not produce a selection", file: file, line: line)
        }
    }

    func testHebrewEmojiCombiningMarksAndCRLFMapToExactOriginalSelection() throws {
        let source = "// שָׁלוֹם 🌍\r\nlet שלום = \"ערך\"\r\nshow(שלום)\r\n"
        let original = Array(source.utf16)
        let request = snapshot(source)
        let target = try CherriSourceNavigation.resolve(
            response(.init(line: 1, character: 4), .init(line: 1, character: 8)),
            requested: request, current: request).get()
        XCTAssertEqual(target.selection, (source as NSString).range(of: "שלום"))
        XCTAssertEqual((source as NSString).substring(with: target.selection), "שלום")
        XCTAssertEqual(Array(target.source.utf16), original)
        XCTAssertEqual(Array(request.source.utf16), original)
        XCTAssertEqual(target.message, "Definition at 2:5")
        XCTAssertTrue(target.matches(snapshot(source, selection: target.selection)))
    }

    func testInvalidBoundsReversedEmptyAndLineBreakRangesAreRejected() {
        let request = snapshot("let x = 1\r\nshow(x)")
        let invalid: [(CherriWirePosition, CherriWirePosition)] = [
            (.init(line: -1, character: 0), .init(line: 0, character: 1)),
            (.init(line: Int.max, character: 0), .init(line: Int.max, character: 1)),
            (.init(line: 0, character: -1), .init(line: 0, character: 1)),
            (.init(line: 0, character: 4), .init(line: 0, character: Int.max)),
            (.init(line: 0, character: 5), .init(line: 0, character: 4)),
            (.init(line: 0, character: 4), .init(line: 0, character: 4)),
            (.init(line: 0, character: 9), .init(line: 0, character: 10)),
            (.init(line: 1, character: 4), .init(line: 2, character: 0)),
        ]
        for (start, end) in invalid {
            failure(CherriSourceNavigation.resolve(response(start, end), requested: request, current: request), .invalidRange)
        }
    }

    func testNeitherTargetBoundaryMaySplitASurrogatePair() {
        let request = snapshot("🌍 name")
        for (start, end) in [(1, 2), (0, 1)] {
            failure(CherriSourceNavigation.resolve(
                response(.init(line: 0, character: start), .init(line: 0, character: end)),
                requested: request, current: request), .invalidRange)
        }
    }

    func testMovedCaretSourceEditAndCanonicalUnicodeChangeInvalidateResponse() {
        let source = "// e\u{301}\nlet name = 1\nshow(name)"
        let request = snapshot(source, selection: NSRange(location: 0, length: 0))
        let result = response(.init(line: 1, character: 4), .init(line: 1, character: 8))
        let normalized = "// \u{e9}\nlet name = 1\nshow(name)"
        XCTAssertEqual(source, normalized, "Swift equality alone cannot establish UTF-16 identity")
        for current in [snapshot(source, selection: NSRange(location: 1, length: 0)),
                        snapshot(source + "\n", selection: request.selection),
                        snapshot(normalized, selection: request.selection)] {
            failure(CherriSourceNavigation.resolve(result, requested: request, current: current), .stale)
        }
    }

    func testMissingInvalidAndOverflowingCurrentSelectionsAreRejected() {
        let source = "🌍 name"
        let result = response(.init(line: 0, character: 3), .init(line: 0, character: 7))
        let selections: [NSRange?] = [nil, NSRange(location: NSNotFound, length: 0),
            NSRange(location: -1, length: 0), NSRange(location: 1, length: 0),
            NSRange(location: 8, length: 0), NSRange(location: 0, length: Int.max)]
        for selection in selections {
            let request = CherriCompletionRequest(source: source, selection: selection)
            failure(CherriSourceNavigation.resolve(result, requested: request, current: request), .invalidSelection)
        }
    }

    func testExternalMissingAndDecoratedURIsCannotSelectTheCurrentDocument() {
        let request = snapshot("name")
        for uri in [nil, "", "file:///include.cherri", "https://example.invalid/mobile.cherri",
                    "file://localhost/mobile.cherri", "file:///mobile.cherri?x=1", "file:///mobile.cherri#name"] as [String?] {
            failure(CherriSourceNavigation.resolve(
                response(.init(line: 0, character: 0), .init(line: 0, character: 4), uri: uri),
                requested: request, current: request), .unsupportedTarget)
        }
    }

    func testNotFoundAndMalformedSuccessRemainDistinct() {
        let request = snapshot("name")
        failure(CherriSourceNavigation.resolve(
            response(.init(line: 0, character: 0), .init(line: 0, character: 4), ok: false),
            requested: request, current: request), .notFound)
        failure(CherriSourceNavigation.resolve(CherriDefinitionResponse(ok: true, uri: "file:///mobile.cherri", range: nil),
            requested: request, current: request), .invalidRange)
    }

    func testActualCompilerDefinitionUsesTheSameUTF16SnapshotWithoutEditingIt() async throws {
        let source = "let title = \"שלום 🌍\"\r\nlet greeting = \"Cherri\"\r\nshow(greeting)\r\n"
        let request = snapshot(source)
        let result = try await CherriCompiler.definition(source: source, line: 3, column: 7)
        let target = try CherriSourceNavigation.resolve(result, requested: request, current: request).get()
        XCTAssertEqual(target.selection, (source as NSString).range(of: "greeting"))
        XCTAssertEqual(Array(target.source.utf16), Array(source.utf16))
    }

    func testPackagedEnglishAndHebrewNavigationResourcesPreserveCoordinatesAndMessages() throws {
        let english = try XCTUnwrap(Bundle(path: try XCTUnwrap(Bundle.main.path(forResource: "en", ofType: "lproj"))))
        let hebrew = try XCTUnwrap(Bundle(path: try XCTUnwrap(Bundle.main.path(forResource: "he", ofType: "lproj"))))
        XCTAssertEqual(CherriEditorNavigationText.location(line: 1, column: 4, bundle: english), "Definition at 2:5")
        XCTAssertEqual(CherriEditorNavigationText.location(line: 1, column: 4, bundle: hebrew), "ההגדרה בשורה 2, עמודה 5")
        for key in ["action", "hint", "dismiss", "lookupFailed", "revealFailed", "stale", "invalidSelection",
                    "notFound", "unsupportedTarget", "invalidRange"] {
            let en = CherriEditorNavigationText.localized("definition." + key, "MISSING", bundle: english)
            let he = CherriEditorNavigationText.localized("definition." + key, "MISSING", bundle: hebrew)
            XCTAssertNotEqual(en, "MISSING", key)
            XCTAssertNotEqual(he, "MISSING", key)
            XCTAssertNotEqual(en, he, key)
            XCTAssertTrue(he.unicodeScalars.contains { (0x0590...0x05FF).contains($0.value) }, key)
        }
    }
}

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
