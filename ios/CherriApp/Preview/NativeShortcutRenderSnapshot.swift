import Foundation
import Combine

struct NativePreviewActionMetadata: Decodable {
    let title: String?
    let params: [String: String]?
}

/// One immutable view of one compiler result. Scalar draft changes do not
/// change its source-map authority, parse the plist again, or decode the full
/// action catalog for every visible card.
@MainActor
final class NativeShortcutRenderSnapshot {
    let actions: [NativeShortcutAction]
    let workflow: [String: Any]
    let planner: NativeShortcutStructureEditor?
    let workflowSettings: NativeWorkflowSourceSettings?
    let workflowSettingsIssue: String?
    let sourceRegions: [NativeSourceExpressionIndex.Region]
    let mapped: [Int: [NativeSourceExpressionIndex.Region]]
    let referenceContext: NativeRichValue.Context
    let metadata: [String: NativePreviewActionMetadata]
    let catalogByIdentifier: [String: [CherriActionInfo]]

    init(compiled: CompiledShortcut, catalog: [CherriActionInfo], metadataJSON: String?) throws {
        let decodedActions = try NativeShortcutAction.decode(compiled.plist)
        actions = decodedActions
        guard let root = try PropertyListSerialization.propertyList(
            from: compiled.plist, options: [], format: nil) as? [String: Any] else {
            throw CocoaError(.fileReadCorruptFile)
        }
        workflow = root
        planner = try? NativeShortcutStructureEditor(compiled: compiled)
        do {
            guard planner != nil else { throw NativeWorkflowSourceSettings.Failure.source }
            workflowSettings = try NativeWorkflowSourceSettings(compiled: compiled, workflow: root)
            workflowSettingsIssue = nil
        } catch {
            workflowSettings = nil
            workflowSettingsIssue = error.localizedDescription
        }
        let regions = NativeSourceParameterTransaction.regions(compiled: compiled, catalog: catalog)
        sourceRegions = regions
        mapped = NativeSourceParameterTransaction.mappedRegions(
            compiled: compiled, all: regions, actions: decodedActions)
        referenceContext = NativeRichValue.Context(actions: decodedActions)
        if let data = metadataJSON?.data(using: .utf8) {
            metadata = (try? JSONDecoder().decode(
                [String: NativePreviewActionMetadata].self, from: data)) ?? [:]
        } else {
            metadata = [:]
        }
        catalogByIdentifier = Dictionary(grouping: catalog.filter { $0.shortcutIdentifier != nil },
                                         by: { $0.shortcutIdentifier! })
    }
}

/// The document keeps this cache alive while its derived compilation changes.
/// It holds only one result, keyed by every input used to construct that result.
/// It never publishes UI state or reuses source authority across compilations.
@MainActor
final class NativeShortcutRenderCache: ObservableObject {
    private var compilationID: UUID?
    private var catalog: [CherriActionInfo] = []
    private var metadataJSON: String?
    private var snapshot: NativeShortcutRenderSnapshot?

    func value(compiled: CompiledShortcut, catalog: [CherriActionInfo],
               metadataJSON: String?) -> NativeShortcutRenderSnapshot? {
        if compilationID == compiled.id, self.catalog == catalog, self.metadataJSON == metadataJSON {
            return snapshot
        }
        compilationID = compiled.id
        self.catalog = catalog
        self.metadataJSON = metadataJSON
        snapshot = try? NativeShortcutRenderSnapshot(
            compiled: compiled, catalog: catalog, metadataJSON: metadataJSON)
        return snapshot
    }
}
