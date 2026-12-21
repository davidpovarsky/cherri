# iTorah action coverage

Snapshot of 21 December 2026 for the [14-host source audit](https://app.asana.com/1/1219597879016953/project/1220973088114721/task/1221637608665593). The snapshot contains 175 product bindings and 22 shared Kit bindings in ActionsLab. The 14 products below account for 165 bindings. Another 10 come from five additional host labels, including two Asufa builds. Each catalog entry links to a pinned declaration or built metadata. A binding identifies an intent in a specific host. Several hosts can register one shared implementation.

These are authoring candidates from multiple revisions. A source pin does not establish that every binding is installed, enabled or available together in one release. Check the installed host, its permissions, and the user’s account before running a workflow. The catalog records exact Swift types. Native values such as entities, files and dates require a compatible previous result or Shortcut Input. A successful compile does not prove on-device execution.

| Product | Bindings | Checked source and availability |
|---|---:|---|
| Maktabah / Otzaria | 36 | Maktabah `4003f1d98d018d33122ab774496b1231e8aba254`. Native iOS target `com.davidpovarsky.chavrusatext`, SystemIntegration and ChavrusaUIRoutingHost. |
| Hanlin AI | 13 | hanlin-ai `356866ad5cb9dbd8dd923cbee553f4ce44c07d7e` for Ask, plus the application and shared registrations below. Ask was also identified by the source audit in build 149220. |
| Notebook | 6 | Window pair at `0ff48ddf`. notebook-hebrew `260cf0273b7fe12a08efc7a8687a0a3a11eecdb4`. NotebookCapture, Apple Notes and generated Bridge. New Note opens the foreground app. |
| Pinkha / Anytype | 2 | Window pair at `4c689c4b`. Earlier audit of anytype-swift `5a8f3f95f6152c4ec7034e89c98244c6c25cd430`. Checked the tree and PinkhaAnyHost. The document store and structural intent journal do not establish a registered Shortcut. |
| Readr | 0 | Upstream readr-ai/readr `fdf46a239948a410c6f4552fcdbdf3e53b7fabe6` defines its own `com.readrai.app` target. The separate Readr interface in vreader `9e7a1d487653d56fd4623bcf77e8587d5f890be5` builds into VReader. Neither source exposes an independent Readr App Intent. |
| Lorvex | 84 | lorvex-private `11d12402a60c9cd0a1d9302309afb0314c4796a4`. MobileAppIntentsPackage includes MobileShortcutsPackage. Includes the draft intent and secured system intents. Authentication rules still apply. |
| Zmanim | 2 | Zmanim-iOS `ab57f0e3a55083aba97e3f55f8e2c7fafe139eb7`. AppStore bundle, Get and Open. Hidden and widget-specific controls excluded. |
| Niv | 3 | Window pair at `4c0a73fe`. iikb `bfa3d1134dd2d0773a9381fe4149f71858eca4b5`. OpenNivTemplateLibraryIntent in the app, with a native target value. |
| iTorah Settings / Account | 6 | Settings-iOS `d70bc50df7e600141dd5b65e0a25cb2463989c6b`. PublicSettings/Integrations contains the generated Bridge and five SMCP intents. Target membership and team are in iTorahSettings.xcodeproj, display name in PublicSettings/Info.plist. |
| VReader | 0 | vreader `f4879419473971fbc5e21717e852d4177868533b`. The app target uses `com.vreader.app` or the TestFlight configuration `com.itorah.vreader`. ReadrNoteDraftSession is a host API. No Shortcut provider found in the app or vendored sources. |
| GSD Tasks | 4 | gsd-iosapp `438fcd47a2c2d3b9a645021a96bb8ca2b81a24dc`. App/Intents/GSDAppIntents.swift. Watch-only Capture excluded. |
| Nim | 0 | hanlin-ai-private `d6c8c664490afbf1dc27c7d4a9a6c8507fe82d87`. HanlinMessagesController handles Messages events in the embedded `com.itorah.chavrusachat.messages` extension. Neither this extension nor HanlinMessagesAgent declares a Nim App Intent. |
| iTorah Meetings | 0 | Maktabah `f27e0a7131ffe65de0374b0c706db5417b804f6c`. The iOS reader links iTorahCommunicationKit. CommunicationSession.join is a service method. No meeting invitation App Intent found in the reader, kit or Meetings sources. |
| Hanlin MiniApps | 9 | hanlin-ai-private `9026630f5c2f1e3e6d1cca95d5ba946e70206b70` for Run MiniApp and Scripts/ProductSplit/register_miniapps_bundle.py, plus the shared registrations below. |

## Window actions

Each window pair exports `GetAppWindowLocation` and `GetAppWindowDetails` with an optional `windowID`. The additional host labels are Maayanot (`9342fcee`), Asufa TestFlight and standard builds (`fedd3937`), Navon (`45ee5982`) and Tosafim (`c92b6e1d`). See [catalog.json](catalog.json) for the exact host bundle identifiers and pinned source paths.

## Shared sources

Hanlin AI and MiniApps both include the widget and native presentation packages. Checked AI_HLY.swift, HanlinMiniAppsApp.swift and their included packages at hanlin-ai `ca71b8d8111f62ad79ae8ed393f040897166ad1a`. The two hosts share eight bindings each, including the Prepare Share, Cancel and Get Result candidates from `28d2dc4ba4ebbb91f540b7cf12a424bf7803253f`. The newer optional Return Invocation ID proposal at `445ade7d97edf76e5ff4673767a7be083325647b` was unavailable at the GitHub source ref. The catalog keeps the verified Run signature.

For iTorahShortcutsKit, [ActionsLab product metadata](https://github.com/davidpovarsky/iTorahShortcutsKit/blob/d33a17b089bc1813bdd3d491d1306903789e220a/Evidence/ActionsLabCI-20261212/simulator-entitlements/actual/selected/logs/products/ActionsLab.app/Metadata.appintents/extract.actionsdata) exposes 22 of 25 actions. The adjacent Info.plist fixes the QA bundle and app name. The host templates at `d78ee2cbc68249c154f348d57a52a279f171c61b` supply the Swift signatures. The catalog excludes hidden content, refresh and record-choice helpers. Mixed Menu and the other `kit.` entries require this specific QA host. A product’s Bridge registration alone does not enable them.

To refresh, inspect the host target and package registrations, compare parameter names in declaration order against product metadata when present, preserve defaults and native types, and exclude hidden helpers. Update the pinned source and binding counts together. Run the catalog and compiler tests before publishing.
