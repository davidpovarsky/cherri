import SwiftUI

@main
struct CherriApp: App {
    @UIApplicationDelegateAdaptor(AppOpeningDelegate.self) private var openingDelegate

    init() {
        AppOpening.shared.install(.cherri)
        CherriStartupLifecycleObserver.shared?.record(.appInitialized)
    }

    var body: some Scene {
        DocumentGroup(newDocument: CherriDocument()) { configuration in
            WorkspaceView(
                document: configuration.$document,
                fileURL: configuration.fileURL
            )
        }
    }
}
