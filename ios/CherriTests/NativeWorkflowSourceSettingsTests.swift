import Foundation
import XCTest
@testable import Cherri

@MainActor
final class NativeWorkflowSourceSettingsTests: XCTestCase {
    private func compile(_ source: String, mode: String = "v2") async throws -> CompiledShortcut {
        let document = CherriDocumentCompileContext(uri: "", documentID: UUID(), revision: 0, assetRevision: 0)
        return try await CherriCompiler.compile(request: .init(
            source: source, mode: mode, name: "Native Workflow Settings", document: document))
    }

    private func workflow(_ compiled: CompiledShortcut) throws -> [String: Any] {
        try XCTUnwrap(PropertyListSerialization.propertyList(from: compiled.plist,
                                                              options: [], format: nil) as? [String: Any])
    }

    private func plan(_ original: CompiledShortcut, _ value: String, enabled: Bool) throws
        -> NativeShortcutStructureEditor.Plan {
        try NativeShortcutStructureEditor.planWorkflowMetadata(.workflowType(value: value, enabled: enabled),
            compiled: original, current: original.sourceRequest)
    }

    private func verify(_ plan: NativeShortcutStructureEditor.Plan, original: CompiledShortcut,
                        expected: String) async throws -> CompiledShortcut {
        let proposed = try XCTUnwrap(plan.source)
        XCTAssertEqual(Array(proposed.utf8), Array(expected.utf8),
                       "Authored source is ready before a replacement compiler result exists")
        let actions = try NativeShortcutAction.decode(original.plist)
        XCTAssertEqual(plan.identityOrder, actions.indices.map(Optional.some),
                       "Metadata edits preserve every original action identity and selection")
        let rebuilt = try await CherriCompiler.compile(request: original.sourceRequest.replacingSource(proposed))
        try plan.verify(rebuilt.plist)
        return rebuilt
    }

    func testImplicitDefaultsPreserveUTF8CRLFAndCompleteWorkflow() async throws {
        let source = "// שָׁלוֹם 👩‍💻\r\nshow(\"Keep\")\r\nwait(7)"
        let original = try await compile(source)
        XCTAssertEqual(try workflow(original)["WFWorkflowTypes"] as? [String],
                       ["Watch", "WFWorkflowTypeShowInSearch"])
        let edit = try plan(original, "ActionExtension", enabled: true)
        let expected = "// שָׁלוֹם 👩‍💻\r\nshortcut \"Native Workflow Settings\" {\r\n from: [\"watch\", \"search\", \"sharesheet\"]\r\n}\r\nshow(\"Keep\")\r\nwait(7)"
        let rebuilt = try await verify(edit, original: original, expected: expected)
        XCTAssertEqual(rebuilt.sourceRequest.document?.revision, 1)
        XCTAssertEqual(try workflow(rebuilt)["WFWorkflowTypes"] as? [String],
                       ["Watch", "WFWorkflowTypeShowInSearch", "ActionExtension"])
        XCTAssertEqual(Array(original.sourceRequest.source.utf8), Array(source.utf8))
        let unrelated = try await CherriCompiler.compile(request:
            rebuilt.sourceRequest.replacingSource(expected.replacingOccurrences(of: "wait(7)", with: "wait(8)")))
        XCTAssertThrowsError(try edit.verify(unrelated.plist),
                             "A correct metadata field cannot hide a changed original action")
    }

    func testSevenExistingWorkflowControlsPreserveLiteralTriviaAndWireContract() async throws {
        let prefix = "shortcut \"Native Workflow Settings\" {\n from: "
        let suffix = " // keep metadata comment\n}\nshow(\"Keep\")\nwait(7)\n"
        let source = prefix + "[\"watch\", /* שָׁלוֹם 👩‍💻 */ \"search\"]" + suffix
        let original = try await compile(source)
        let cases: [(String, Bool, String)] = [
            ("ActionExtension", true, "[\"watch\", /* שָׁלוֹם 👩‍💻 */ \"search\", \"sharesheet\"]"),
            ("WFWorkflowTypeShowInSearch", false, "[\"watch\" /* שָׁלוֹם 👩‍💻 */ ]"),
            ("MenuBar", true, "[\"watch\", /* שָׁלוֹם 👩‍💻 */ \"search\", \"menubar\"]"),
            ("ReceivesOnScreenContent", true, "[\"watch\", /* שָׁלוֹם 👩‍💻 */ \"search\", \"onscreen\"]"),
            ("QuickActions", true, "[\"watch\", /* שָׁלוֹם 👩‍💻 */ \"search\", \"quickactions\"]"),
            ("WFWorkflowTypeReceivesInputFromSearch", true, "[\"watch\", /* שָׁלוֹם 👩‍💻 */ \"search\", \"spotlight\"]"),
            ("Watch", false, "[ /* שָׁלוֹם 👩‍💻 */ \"search\"]"),
        ]
        for (wire, enabled, expression) in cases {
            let edit = try plan(original, wire, enabled: enabled)
            let rebuilt = try await verify(edit, original: original, expected: prefix + expression + suffix)
            let root = try workflow(rebuilt)
            XCTAssertEqual((root["WFWorkflowTypes"] as? [String])?.contains(wire), enabled)
            if wire == "QuickActions" {
                XCTAssertEqual(root["WFQuickActionSurfaces"] as? [String], ["Finder", "Services"],
                               "The original source contract controls both surfaces together")
            } else {
                XCTAssertNil(root["WFQuickActionSurfaces"])
            }
        }
    }

    func testExplicitDefaultsScalarAndCoupledSurfacesKeepOriginalMeaning() async throws {
        let source = "shortcut \"Native Workflow Settings\" {\n from: [/* keep defaults */ ]\n}\nwait(7)\n"
        let original = try await compile(source)
        let edit = try plan(original, "Watch", enabled: false)
        let expected = source.replacingOccurrences(of: "[/* keep defaults */ ]",
                                                   with: "[/* keep defaults */ \"search\"]")
        let rebuilt = try await verify(edit, original: original, expected: expected)
        let settings = try NativeWorkflowSourceSettings(compiled: rebuilt, workflow: workflow(rebuilt))
        XCTAssertNotNil(settings.unavailability(value: "WFWorkflowTypeShowInSearch", surface: false))
        XCTAssertThrowsError(try plan(rebuilt, "WFWorkflowTypeShowInSearch", enabled: false),
                             "Removing the last destination would silently restore Watch and Search")

        let scalarSource = "shortcut \"Native Workflow Settings\" {\n from: watch // keep scalar comment\n}\nwait(7)\n"
        let scalar = try await compile(scalarSource)
        _ = try await verify(plan(scalar, "MenuBar", enabled: true), original: scalar,
                             expected: scalarSource.replacingOccurrences(of: "from: watch", with: "from: [watch, \"menubar\"]"))

        let explicit = "shortcut \"Native Workflow Settings\" {\n from: [\"watch\", \"quickactions\"]\n quickActions: [\"finder\"] // retain original coupled contract\n}\nwait(7)\n"
        let coupled = try await compile(explicit)
        let removed = try await verify(plan(coupled, "QuickActions", enabled: false), original: coupled,
            expected: explicit.replacingOccurrences(of: "[\"watch\", \"quickactions\"]", with: "[\"watch\" ]"))
        XCTAssertEqual(try workflow(removed)["WFQuickActionSurfaces"] as? [String], ["Finder", "Services"],
                       "An explicit quickActions field must retain its existing compiler meaning")
    }

    func testUnsupportedMetadataOriginsAndStaleRevisionsNeverPublishGuesses() async throws {
        let source = "shortcut \"Native Workflow Settings\" {\n from: [\"watch\", \"watch\", \"search\"]\n}\nwait(7)\n"
        let original = try await compile(source)
        let settings = try NativeWorkflowSourceSettings(compiled: original, workflow: workflow(original))
        XCTAssertNotNil(settings.unavailability(value: "Watch", surface: false))
        XCTAssertThrowsError(try plan(original, "Watch", enabled: false))
        for surface in ["Finder", "Services"] {
            XCTAssertNotNil(settings.unavailability(value: surface, surface: true))
            XCTAssertThrowsError(try settings.change(.quickActionSurface(value: surface, enabled: true),
                                                     current: original.sourceRequest))
        }
        let stale = original.sourceRequest.replacingSource(source + "// newer source\n")
        XCTAssertThrowsError(try NativeShortcutStructureEditor.planWorkflowMetadata(
            .workflowType(value: "MenuBar", enabled: true), compiled: original, current: stale))
        let mismatched = CompiledShortcut(name: original.name, actualMode: original.actualMode,
            plist: original.plist, signedShortcut: Data([1, 2, 3]), sourceRequest: stale,
            previewSourceMap: original.previewSourceMap)
        XCTAssertThrowsError(try plan(mismatched, "MenuBar", enabled: true))
        XCTAssertEqual(mismatched.signedShortcut, Data([1, 2, 3]))
        XCTAssertEqual(mismatched.plist, original.plist)

        // These wire-looking strings are ignored by the original source parser;
        // its fallback happens to produce the same two defaults. Matching the
        // displayed strings alone must not authorize a metadata rewrite.
        let ignoredSource = "shortcut \"Native Workflow Settings\" {\n from: [\"Watch\", \"WFWorkflowTypeShowInSearch\"]\n}\nwait(7)\n"
        let ignored = try await compile(ignoredSource)
        XCTAssertEqual(try workflow(ignored)["WFWorkflowTypes"] as? [String],
                       ["Watch", "WFWorkflowTypeShowInSearch"])
        XCTAssertThrowsError(try NativeWorkflowSourceSettings(compiled: ignored, workflow: workflow(ignored)))
        let legacy = try await compile("// cherri: legacy\nwait(7)\n", mode: "legacy")
        XCTAssertThrowsError(try plan(legacy, "MenuBar", enabled: true))
        XCTAssertEqual(Array(original.sourceRequest.source.utf8), Array(source.utf8))
    }
}
