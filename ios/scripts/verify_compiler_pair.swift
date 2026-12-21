import Foundation

/// Link this probe with CherriCore and the real editor compiler sources.
/// No sign request is forwarded to a service. The Go bridge must reject it.
@main
struct CompilerPairProbe {
    struct Failure: Error { let message: String }

    static func main() async throws {
        let context = CherriDocumentCompileContext(
            uri: "", documentID: UUID(), revision: 17, assetRevision: 3
        )
        let request = CherriEditorBuildRequest(
            source: "@title = \"Official\"\nshow(@title)\n",
            mode: "upstream-2.4", name: "Official", document: context
        )
        let result = try await CherriCompiler.compile(request: request)
        let object = try PropertyListSerialization.propertyList(from: result.plist, format: nil)
        guard let workflow = object as? [String: Any],
              let actions = workflow["WFWorkflowActions"] as? [[String: Any]],
              actions.last?["WFWorkflowActionIdentifier"] as? String == "is.workflow.actions.showresult",
              result.sourceRequest == request, result.actualMode == request.mode,
              result.signedShortcut == nil, result.previewSourceMap == nil else {
            throw Failure(message: "Invalid official build or document binding")
        }
        print("PASS: official compiler and document binding")
        for (source, expected) in [("show(\n", "Value expected"), ("#include 'private.cherri'\n", "Local includes")] {
            do {
                _ = try await CherriCompiler.compile(source: source, name: "Invalid", mode: request.mode)
                throw Failure(message: "Unexpected success")
            } catch let diagnostic as CompilationDiagnostic {
                guard diagnostic.message.contains(expected) else { throw diagnostic }
            }
        }
        print("PASS: syntax and local include errors")
        do {
            _ = try await CherriCompiler.compile(request: request, signed: true)
            throw Failure(message: "Unexpected signature")
        } catch let diagnostic as CompilationDiagnostic {
            guard diagnostic.message.contains("unsigned") else { throw diagnostic }
        }
        print("PASS: signing refused")
        let v2 = try await CherriCompiler.compile(source: "show(\"Default\")\n", name: "Default")
        guard v2.actualMode == "v2", !v2.plist.isEmpty else { throw Failure(message: "V2 regression") }
        print("PASS: V2 default after parser error")
    }
}
