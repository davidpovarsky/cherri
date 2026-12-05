# Native nested source editing — actual Swift / original C bridge

This component connects the explicit V2 native editor to the opt-in, compiler-produced version-2 source map in compiler PR32. It builds on native structural duplication PR31. It does not reconstruct source from a plist.

## Result and boundaries

The final original Xcode invocation completed with exit 0 on the owned iPhone 18 Pro / iOS 27.0 simulator. All **six XCTest methods passed with zero failures** (0.429 seconds of test execution). The nested-control method exercised eight original compiler fixtures: If/Else with Hebrew, emoji and CRLF; Else If; Menu; nested Repeat; For; and If, Repeat and Menu value forms. The test target compiles eleven complete production Swift files and links the actual original Go arm64-simulator C archive. It has no compiler, source-map, edit-response or plist stub.

Other methods cover Auto and Legacy version-1 compatibility, unsaved document ID/revision and one publication after rebuilding, native parameter-card/source-range association and expression editing, whole-group duplication with the original complete graph proof, and copy-expanded/stale-origin refusal.

This is real iOS Simulator component acceptance. It is not a full application UI test, physical Apple Shortcuts observation, signing test, release approval or completion of the original 56/179 requirements. No pre-existing native suite or simulator was taken over.

## Behavior

Only an explicitly selected V2 request opts into map version 2. The existing JSON document C ABI already permits a nil document; using it for a source-only draft adds no filesystem authority. Auto and Legacy keep the original version-1 bridge request shape. Version-1 edits omit the optional version field; version-2 edits send it. Both native structural and parameter-card mapping guards admit only known mode/version combinations and retain the original source/plist hashes, document revisions, build profile, name, action count and action identity checks.

The original compiler remains responsible for exact source spans, edit validation, source rewriting and rebuilding. Function bodies, copy expansions, imported/generated and unsupported origins retain their original read-only boundaries. The structural planner's complete graph verifier is unchanged by this consumer delta.

## Provenance

- Integration parent: c7336c7fbde501a44fdf63ebce0d2f56a9768395.
- Original compiler source: 3a67e1c622f27923df09487dbd97cf7e38f9f9f2 (PR32), based on the accepted Books correction ea1242e.
- Native duplication ancestor: c19ecab7278d6e375f2134ba1fdcdbe3f4fe7581 (PR31), implementation 25afe2ab27b280fe10fd2fdd577baceaf9a240aa.
- C archive: 48,606,936 bytes, SHA-256 12aeb6f6a7f9b56437c6f9ff94d44c37f335778e51dab706c074dd569ce772c6. Built once from the unchanged original source using the original arm64-simulator slice commands, Go 1.24.13 and Xcode 27.0.
- Final test source: b8ce73245b098ebe62c36c6d48681c1ac4f8875e17cefb5ad5485a86f2f5f266.
- Final acceptance specification: 9c7aaf769561a5d4deddcb53fe67d6a4b76691833458cd52c9d1dfd14e283929.
- Independent source review: fb889593ae6017bc712357396edd1fdd77a9c8047bca0440efad13af3f0fcc9f. No test replay by the reviewer.
- Thirteen actual input files were hashed after the successful run, with no intervening production/test change. The original input manifest SHA is 2b104a962b125a13c18cca37112c7e2c983a3399c258c8131ce9053f685914c2.

The original two setup failures are retained. Candidate 01 compiled the production Swift successfully but lacked the static library search path in the new isolated project. Candidate 02 linked the real core but the new test property name collided with XCTest.name. Candidate 03 uses the corrected project search path and shortcutName test property; no production behavior or assertions were weakened.

## Evidence

The adjacent manifest and originals.tar.gz contain full production/test input snapshots, the final Xcode specification, exact commands, original stdout/stderr and receipts for all three attempts, original core source/build provenance, the independent review and preflight receipts. Each archived member has a byte count and SHA-256. The public bundle excludes the compiled core, caches and xcresult binary data.

The closed metadata-preserving container for the original xcresult and original core is retained separately: native-nested-simulator-candidate03.tar.gz, 14,309,770 bytes, SHA-256 781aa76ce650602344653bea24acd932e2ea2cb4bd82e071acf6d45b2afe8cc3. Archive upload/readback is recorded separately; local container creation alone is not a successful remote retention claim.

## Reproduction

Use the exact original compiler source and arm64-simulator slice described by the included core receipt. Set CHERRI_CORE_SIMULATOR_DIRECTORY to its directory containing libCherriCore.a and Headers, then generate ios/project-nested-source-acceptance.yml using XcodeGen. Use a newly owned available simulator and the existing mac-storage build wrapper. The exact executed command is retained under candidate03/command.json. The wrapper owns DerivedData and package/cache paths.

The generated Xcode project is disposable and untracked. The acceptance specification uses the same Swift 5 language mode and iOS 17 deployment target as the original application. It does not add or replace the application's dependencies.

## Coordination

Conversation conv-4343abda95674a4aa2f067e7634dc8af; ROOT agent-4d23f274d98447498018dd5e4b04da69; Asana 1221196135381205. The compiler peer owns the original core production; ROOT owns the Swift consumer and this one simulator run. Existing collection implementation files are compiled without edits except the separately claimed version guard in NativeSourceParameterTransaction.swift.

## Verified encrypted retention

The original 14,309,770-byte simulator/core container was uploaded through the existing encrypted archive at 22:00:45 UTC and restored to a new local path at 22:01:40 UTC. Both commands returned 0; the restored full SHA-256 is 781aa76ce650602344653bea24acd932e2ea2cb4bd82e071acf6d45b2afe8cc3. The unmodified helper receipts and streams are in archive-retention/. No local original, simulator or cache was deleted.
