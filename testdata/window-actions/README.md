# iTorah iPad window action fixture

This fixture uses the current iTorah Cherri action catalog and the generated App Intents metadata from a Swift 6, MainActor-default validation host on Xcode 27.2. The native IDs and getter keys came from the SDK's generated adapter. Catalog source links identify the actual host configuration used for each bundle. Full host builds and live Shortcuts execution are separate verification steps.

Use the canonical Cherri names starting with asufa, maayanot, navon, niv, notebook, pinkha, or tosafim. The asufa prefix targets the owner TestFlight app (com.itorah.vreader). Use asufaStandard only when the installed app was built with its ordinary com.vreader.app identity. Pinkha targets the owner distribution configuration.

    cherri testdata/window-actions/window-actions.cherri --mode=v2 --skip-sign --output=/tmp/window-actions.shortcut
    python3 testdata/window-actions/verify.py /tmp/window-actions.shortcut

The fixture verifies App Intent descriptors for all eight app configurations. It also checks that the compiled native Open App action references its own source step's output UUID and the stable openAppWindowingFormat property. The example's position and width references resolve against their respective result entities. Shortcuts still resolves these native references at runtime. The compiled wire check does not replace import or replay testing on an iPad.

To refresh a row from a real host build, run tools/shortcut-runtime/window_action_catalog.py with the path of its built app, the original selector prefix and its exact source URL. Then regenerate the schema with tools/language-schema. The standalone probe data in this fixture establishes the shared contract and supplies no cross-app bundle authority.
