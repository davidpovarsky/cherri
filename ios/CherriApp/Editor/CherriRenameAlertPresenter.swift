import SwiftUI
import UIKit

/// SwiftUI's native alert did not forward its TextField accessibility identifier
/// on the accepted device. Keep the system alert and set identity on its actual
/// UITextField, using only the presenter belonging to this editor's window.
@MainActor
struct CherriRenameAlertPresenter: UIViewControllerRepresentable {
    struct Identity: Equatable {
        let documentID: UUID
        let ownerID: UUID
        let revision: UInt64
        let sequence: UInt64

        init(request: CherriEditorActionRequest, ownerID: UUID) {
            documentID = request.documentID
            self.ownerID = ownerID
            revision = request.revision
            sequence = request.sequence
        }
    }

    @Binding var isPresented: Bool
    @Binding var name: String
    let identity: Identity?
    let isAuthorized: () -> Bool
    let confirm: () -> Void
    let cancel: () -> Void

    func makeCoordinator() -> Coordinator { Coordinator() }

    func makeUIViewController(context: Context) -> Presenter {
        let presenter = Presenter()
        presenter.appeared = { [weak coordinator = context.coordinator] in
            coordinator?.scheduleSynchronization()
        }
        return presenter
    }

    func updateUIViewController(_ presenter: Presenter, context: Context) {
        context.coordinator.update(self, presenter: presenter)
    }

    static func dismantleUIViewController(_ presenter: Presenter, coordinator: Coordinator) {
        presenter.appeared = nil
        coordinator.invalidate()
    }

    final class Presenter: UIViewController {
        var appeared: (() -> Void)?

        override func loadView() {
            let container = UIView()
            container.backgroundColor = .clear
            container.isUserInteractionEnabled = false
            view = container
        }


        /// Present only through this editor's existing, same-window parent chain.
        /// A zero-size representable remains an anchor, not the modal content host.
        func ownedPresentationHost() -> UIViewController? {
            guard let window = viewIfLoaded?.window else { return nil }
            var candidate: UIViewController? = self
            var host: UIViewController?
            while let current = candidate {
                guard let currentView = current.viewIfLoaded,
                      currentView.window === window,
                      current.presentedViewController == nil,
                      !current.isBeingDismissed, !current.isBeingPresented else { return nil }
                if !currentView.bounds.isEmpty && currentView.isUserInteractionEnabled {
                    host = current
                }
                candidate = current.parent
            }
            return host
        }

        override func viewDidAppear(_ animated: Bool) {
            super.viewDidAppear(animated)
            appeared?()
        }
    }

    @MainActor
    final class Coordinator: NSObject {
        private var configuration: CherriRenameAlertPresenter?
        private weak var presenter: Presenter?
        private var alert: UIAlertController?
        private var presentedIdentity: Identity?
        private var synchronizationScheduled = false
        private var invalidated = false

#if DEBUG
        private func traceRename(_ event: CherriSourceSelectionTrace.Event,
                                 flags: [String: Bool] = [:]) {
            guard configuration?.isPresented == true || alert != nil || presentedIdentity != nil
                || event == .renameActionReceived || event == .renameFinished else { return }
            let identity = presentedIdentity ?? configuration?.identity
            let owner = identity.map {
                CherriSourceNavigation.Owner(documentID: $0.documentID, languageOwnerID: $0.ownerID)
            }
            var state = flags
            state["invalidated"] = invalidated
            state["hasConfiguration"] = configuration != nil
            state["isPresented"] = configuration?.isPresented == true
            state["authorized"] = configuration?.isAuthorized() == true
            state["hasAlert"] = alert != nil
            state["presenterHasWindow"] = presenter?.viewIfLoaded?.window != nil
            state["presenterInteractionEnabled"] = presenter?.viewIfLoaded?.isUserInteractionEnabled == true
            state["alertHasWindow"] = alert?.viewIfLoaded?.window != nil
            CherriSourceSelectionTrace.record(event, revision: identity?.revision,
                view: alert?.viewIfLoaded, owner: owner, flags: state)
        }
#endif

        func update(_ configuration: CherriRenameAlertPresenter, presenter: Presenter) {
            guard !invalidated else { return }
            self.configuration = configuration
            self.presenter = presenter
            scheduleSynchronization()
        }

        func scheduleSynchronization() {
            guard !invalidated, !synchronizationScheduled else { return }
            synchronizationScheduled = true
            // Presentation is a UIKit event after the SwiftUI update, without a
            // timer, retry loop, global window lookup or another editor.
            DispatchQueue.main.async { [weak self] in
                guard let self, !self.invalidated else { return }
                self.synchronizationScheduled = false
                self.synchronize()
            }
        }

        func invalidate() {
            invalidated = true
            configuration = nil
            presenter = nil
            dismissOwnedAlert(animated: false)
        }

        private func synchronize() {
#if DEBUG
            traceRename(.renameSynchronization)
#endif
            guard let configuration else { return }
            guard configuration.isPresented else {
                dismissOwnedAlert(animated: true)
                return
            }
            guard let identity = configuration.identity, configuration.isAuthorized() else {
                configuration.isPresented = false
                configuration.cancel()
                dismissOwnedAlert(animated: true)
                return
            }
            if alert != nil {
                if presentedIdentity != identity {
                    dismissOwnedAlert(animated: true)
                }
                return
            }
            guard let presenter, presenter.viewIfLoaded?.window != nil,
                  presenter.presentedViewController == nil,
                  !presenter.isBeingDismissed,
                  let host = presenter.ownedPresentationHost() else { return }
#if DEBUG
            CherriSourceSelectionTrace.record(.renamePresentationHost, revision: identity.revision,
                view: host.viewIfLoaded,
                owner: .init(documentID: identity.documentID, languageOwnerID: identity.ownerID),
                flags: ["usesAncestor": host !== presenter,
                        "sameWindow": host.viewIfLoaded?.window === presenter.viewIfLoaded?.window,
                        "hostInteractionEnabled": host.viewIfLoaded?.isUserInteractionEnabled == true])
#endif

            let alert = UIAlertController(
                title: NSLocalizedString("Rename Symbol", comment: "Rename source symbol"),
                message: nil, preferredStyle: .alert)
            alert.addTextField { [weak self] field in
                field.placeholder = NSLocalizedString("New Name", comment: "New source symbol name")
                field.accessibilityLabel = field.placeholder
                field.accessibilityIdentifier = "renameTextField"
                field.text = configuration.name
                field.autocorrectionType = .no
                field.autocapitalizationType = .none
                field.addTarget(self, action: #selector(Coordinator.nameChanged(_:)), for: .editingChanged)
            }
            alert.addAction(UIAlertAction(
                title: NSLocalizedString("Rename", comment: "Confirm symbol rename"), style: .default
            ) { [weak self, weak alert] _ in
#if DEBUG
                CherriSourceSelectionTrace.record(.renameCallbackEntered, revision: identity.revision,
                    owner: .init(documentID: identity.documentID, languageOwnerID: identity.ownerID),
                    flags: ["confirmed": true, "hasCoordinator": self != nil, "hasAlert": alert != nil])
#endif
                guard let self, let alert else { return }
                self.finish(alert, identity: identity, confirmed: true)
            })
            alert.addAction(UIAlertAction(
                title: NSLocalizedString("Cancel", comment: "Cancel symbol rename"), style: .cancel
            ) { [weak self, weak alert] _ in
#if DEBUG
                CherriSourceSelectionTrace.record(.renameCallbackEntered, revision: identity.revision,
                    owner: .init(documentID: identity.documentID, languageOwnerID: identity.ownerID),
                    flags: ["confirmed": false, "hasCoordinator": self != nil, "hasAlert": alert != nil])
#endif
                guard let self, let alert else { return }
                self.finish(alert, identity: identity, confirmed: false)
            })
            self.alert = alert
            presentedIdentity = identity
#if DEBUG
            host.present(alert, animated: true) { [weak self] in
                self?.traceRename(.renamePresented)
            }
#else
            host.present(alert, animated: true)
#endif
        }

        @objc private func nameChanged(_ field: UITextField) {
#if DEBUG
            traceRename(.renameFieldChanged, flags: ["ownedField": alert?.textFields?.first === field])
#endif
            guard !invalidated, let configuration, configuration.isPresented,
                  configuration.identity == presentedIdentity, configuration.isAuthorized(),
                  alert?.textFields?.first === field else { return }
            configuration.name = field.text ?? ""
        }

        private func finish(_ finished: UIAlertController, identity: Identity, confirmed: Bool) {
#if DEBUG
            traceRename(.renameActionReceived, flags: ["confirmed": confirmed,
                "ownedAlert": alert === finished, "identityMatches": presentedIdentity == identity])
#endif
            guard !invalidated, alert === finished, presentedIdentity == identity else { return }
            alert = nil
            presentedIdentity = nil
            guard let configuration, configuration.identity == identity else { return }
            configuration.isPresented = false
#if DEBUG
            traceRename(.renameFinished, flags: ["confirmed": confirmed])
#endif
            guard configuration.isAuthorized() else {
                configuration.cancel()
                return
            }
            if confirmed {
                configuration.name = finished.textFields?.first?.text ?? ""
                configuration.confirm()
            } else {
                configuration.cancel()
            }
        }

        private func dismissOwnedAlert(animated: Bool) {
            guard let owned = alert else { return }
            alert = nil
            presentedIdentity = nil
            owned.dismiss(animated: animated) { [weak self] in
                self?.scheduleSynchronization()
            }
        }
    }
}
