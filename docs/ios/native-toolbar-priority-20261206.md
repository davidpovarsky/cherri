# Native Build and Options visibility

The original References UI run on source `9ae5578db47d9360b06ca46f1bf54b24acee20d3` successfully obtained symbol usages, toggled declarations, navigated to the declaration, and typed through the actual native selection. It then failed to find Options for source history. The retained accessibility snapshot (SHA-256 `3a8f136c8567da2e713ccbb8afbf1c3e3b50249eab2fc872e32cb9a6e8b42fb2`) and original screenshot (SHA-256 `552431aab7764b320d11e7c329e90b16862a19511ba335507b55e7defecaaba6`) contain Sign and Build, with no Options control and no overflow control.

Both Build and Options previously used separate `topBarPinnedTrailing` items. This change preserves one pinned Options menu and gives the original Build item high native visibility priority on iOS 27. Older systems retain the original trailing placement. Button actions, labels, identifiers, disabled conditions, the entire Options menu, and every existing test remain unchanged.

The API and its availability were verified against the installed Xcode 27 SwiftUI interface and Apple's documentation:
- https://developer.apple.com/documentation/SwiftUI/ToolbarContent/visibilityPriority(_:)
- https://developer.apple.com/documentation/SwiftUI/ToolbarItemPlacement/topBarPinnedTrailing

Native UI qualification remains required. This source correction grants no execution or release acceptance by itself.
