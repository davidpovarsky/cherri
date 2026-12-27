# Cherri P10 — Complete Task-by-Task Evidence & Release Track Matrix

<!-- current-catalog -->
## Current catalog execution

The [execution report](p10-505-execution-evidence.json) covers `948` entries (`940` callable actions and `8` compiler constructs). Structural round trips passed for `948` entries. Native specimen parity passed for `0`. Apple runtime executions totaled `0`.
<!-- /current-catalog -->

## Retained qualification — 2026-12-08

The original complete catalog producer executed all `722` entries (`714` callable actions and `8` compiler constructs) at `510e35e41a3c76da5bd3a542ee15085dfca29098`. Every entry passed Legacy compilation, V2 compilation, native identifier validation, parameter contracts, decompilation and structural round-trip. The [original execution evidence](https://github.com/davidpovarsky/cherri/blob/21140335ae0ab1818dbbdc0e67d7d984697083db/docs/apple-runtime/p10/p10-505-execution-evidence.json) is bound by the [execution receipt](../p10r15/action-contract-execution.json), with evidence SHA-256 `fa2a58475c59a39102ad0c8088fc9c86dc2f2be0bc7e2744cb5ad26d4c0ac0a4`; the [canonical contract report](../p10r15/action-contract-coverage.json) preserves each dimension separately.

The original historical ledger projection retains the Pure baseline of `441` entries and separately accounts for `217` later fork catalog extensions. This catalog invocation reports `0` native specimen comparisons and `0` Apple runtime executions. It does not establish installed-provider, signed-editor, signed-runtime or physical-iPad acceptance, or completion of all 56 gates and 179 requirements.

The earlier qualification below retains its original counts, source commits and consumer tuple; it does not describe this new catalog invocation.

## Retained qualification — 2026-12-06

The current catalog contains `634` entries (`626` callable actions and `8` compiler constructs). The original complete catalog producer passed Legacy compilation, V2 compilation, native identifier validation, parameter contracts, decompilation and structural round-trip for every entry at `e7b8956ec86b0809fb87bc11ae41db672da68a5d`. Its exact evidence is delivered by `a3b2e5a63a688ad7792deab59c32795f87f25dab`; see [the source-bound qualification](../../language-v2/integrated-634-compiler-20261206/qualification.json). This producer reports zero native specimen and Apple runtime executions.

The original ledger producer now accounts separately for `129` later fork catalog extensions. Their current source locations and compiler checks do not assert portability in the historical Pure baseline (`441` entries at `bcc0095754e2cc0baaeb4d93dae172b8153b4716`) or the historical Pack at `141b9cc96cf1df3f9d1593548dc49ae8a46a256a`. Newer independent Pack extensions require their own qualifications. The original Apple discovery ledger and its historical statuses are preserved.

The finite consumer tuple is compiler `a3b2e5a63a688ad7792deab59c32795f87f25dab`, documentation `9b0a27e7d1cb67f5cc2771343e233c9fb320ba61`, and Skill `bf767e61f62f8674c264ae0b036edca5ad3599c3`. The original documentation producer verified complete canonical equality for 634 catalog entries, 17 separate macros and 28 trigger families. Its original snippet producer passed 54 runnable compilations and three exact negative examples. The generated manifest binds the actual clean compiler binary. Native application, current site publication, installed consumer acceptance, the complete 56 gates and aggregate 179 requirements remain separate obligations.

## Retained historical audit

The sections below preserve the earlier 505-entry audit exactly. Their counts and verification labels describe that historical qualification and must not be read as a current-source product or release verdict.

## 1. Audit Findings Remediation Summary (`F-01` .. `F-08`)

| Finding ID | Scope | Corrective Implementation | Verification Command / Test | Status |
| :--- | :--- | :--- | :--- | :--- |
| **`F-01`** | `505` Catalog Matrix Anti-Tautology & Canonical Structural Round-Trip | Replaced identifier-only smoke check with full canonical structural plist comparison (`CompareShortcutPlistsCanonical` in `internal/shortcutcompare/compare.go`), parameter contract matrix (`TestP10_ParameterContractMatrix_AllCatalogActions`), 12 deep action fixtures (`TestP10_DeepActionFixtures`), and 8 negative mutation tests (`TestP10_StructuralComparator_NegativeMutations`). Every row in `docs/apple-runtime/p10/p10-505-catalog-coverage-matrix.json` is populated from real executed Legacy compile, V2 compile, Decompile, and Canonical Structural Round-Trip verification (`docs/apple-runtime/p10/p10-505-execution-evidence.json`) with 13 separated statuses and 7 coverage dimensions. | `go test -v -run "TestP10_VerifyAndRecord505CatalogExecution\|TestP10_ParameterContractMatrix_AllCatalogActions\|TestP10_DeepActionFixtures\|TestP10_StructuralComparator_NegativeMutations" .` & `python tools/p10r3/test_coverage_and_gates.py` | **VERIFIED (`505/505` Structural Round-Trip; `0/505` Runtime Executed)** |
| **`F-02`** | Denominator Crosswalk (`2396 -> 1527 -> 390 COVERED_PARTIAL -> 505`) | Generated `docs/apple-runtime/p10/p10-apple-cherri-crosswalk.json` and 3 truthful reports (`catalog-supported-by-compiler.md`, `apple-discovered-not-supported.md`, `pure-pack-portability.md`) reconciling `2,396` raw discovered Apple records = `1,527` eligible user-facing (`487` `ELIGIBLE_USER_FACING` + `1,040` `ELIGIBLE_APP_INTENT`) + `869` excluded/deferred; `390` `COVERED_PARTIAL` (`0` `COVERED_VERIFIED`) vs `1,137` uncovered (`97` `NEW_NATIVE_ACTION` + `1,040` `MISSING_APP_INTENT_DESCRIPTOR`); `505` Cherri catalog entries (`497` callables + `8` compiler constructs). | `python tools/p10r3/generate_catalog_and_pack_ledgers.py` & `python tools/p10r3/verify_ledger_consistency.py` | **VERIFIED** |
| **`F-03`** | `56` Release Gates (`R01..R28`, `A01..A28`) & Non-Circular Fingerprint | Updated `tools/p10r3/run_release_gates.py` with `inputDependencyFingerprint`, `--ci-attestation`, and 10 negative failure unit tests; `R22` distinguishes `BLOCKED_PLATFORM` / `BLOCKED_SIGNING` / `BLOCKED_PERMISSION` from physical iPad (`BLOCKED_DEVICE`); `R23` checks both `git diff 76d722502e20db977e84a095444d0172442655b8..HEAD` and `git status --porcelain`; wired `--run-all` into `.github/workflows/build-test.yml`. | `python tools/p10r3/run_release_gates.py --run-all` & `--verify-commit` | **VERIFIED (`55 PASS`, `1 BLOCKED_PLATFORM`, Verdict=`PARTIAL_WITH_EXTERNAL_BLOCKERS`)** |
| **`F-04`** | Pure+Pack Deterministic Generator & `15` Go-Only Actions | Upgraded `tools/p10r3/verify_or_generate_pack.py` into a deterministic generator (`--generate`, `--verify-generated`) producing all 20 `modules/*.cherri` with byte-for-byte parity against `141b9cc`, 7 classification buckets, and 15 Go-only actions (`1 ALREADY_UPSTREAM`: `run`; `2 P10_ONLY_GO_REQUIRED`: `editEvent`, `editReminder`; `12 REQUIRES_APPINTENT_DESCRIPTOR`). | `python tools/p10r3/verify_or_generate_pack.py --verify-generated` | **VERIFIED (`20/20` Modules, `15/15` Go-Only)** |
| **`F-05`** | Signing Verification Tiers & Truncated `AEA1` Rejection | Added `SigningVerificationTier` (`SIGNING_PROTOCOL_CONTRACT_PASS`, `AEA1_HEADER_PASS`, `APPLE_SIGNATURE_VALIDATED`, `SHORTCUT_IMPORTED`, `SHORTCUT_EXECUTED`) and `ValidateSignedShortcutBytes` (`MinAEA1ArchiveLength = 16` + non-zero payload check) in `signing.go`; added negative tests rejecting 4-byte `"AEA1"` header-only archives and zero-filled payloads in `signing_test.go`. | `go test -v -run "TestP10_A1_RemoteSigningContractAndFailureInjection\|TestP10_F05_SigningVerificationTiersAndTruncatedAEA1Rejection" .` | **VERIFIED (Local Protocol & Header Tiers); Live External Signing = `BLOCKED_EXTERNAL_SIGNING`** |
| **`F-06`** | iPadOS 27 Acceptance Kit (`01..09.cherri`) | Generated `docs/apple-runtime/p10/device-acceptance-manifest.json` with source SHA-256, emitted `WFWorkflowActionIdentifier` lists, round-trip verification, non-destructive synthetic markers (`Title contains CherriTest`, `limit: 1`), and honest `COMPILED_UNSIGNED_PENDING_DEVICE` / `BLOCKED_DEVICE` state. | `go test -v -run TestP10_IPadAcceptanceKit_CompileAndStructure .` | **COMPILED & ROUND-TRIP VERIFIED; Physical Device = `BLOCKED_DEVICE`** |
| **`F-07`** | Release Tracks & Compatibility Tuple | Documented and verified versioned compatibility across P10 Native, Docs (`cherrilang.org`), Open Minis Skill (`skills/cherri-shortcuts/compatibility-manifest.json`), iOS App (`mobile_compiler.go`), Preview (`preview-shortcut`), and Pure+Pack (`141b9cc`). | `go test -v -run "TestP10R_R25\|TestP10R2_A28\|TestP10_CatalogCLIAndMobileRegistryParity" .` | **VERIFIED** |
| **`F-08`** | Authoring Patterns ZIP & Owner Gate | Recorded `1219604109827689` (`cherri-authoring-patterns-research.zip`) as `BLOCKED_MISSING_ARTIFACT` (confirmed absent on disk) and `1219611682706483` as `OWNER_APPROVAL_REQUIRED` in `docs/apple-runtime/p10/baseline-state.json`. | `python tools/p10r3/test_coverage_and_gates.py` | **HONEST BLOCKER RECORDED** |

---

## 2. Single Source of Truth (SSoT) Consolidation Verification

| Component | Authoritative Source | Verification Test | Result |
| :--- | :--- | :--- | :--- |
| Schema Generator (`tools/language-schema/main.go`) | Extracts all 497 callables + 8 compiler constructs from `buildActionCatalog()` with fail-closed validation and zero double-escaping | `go test -v ./tools/language-schema/...` & `go run ./tools/language-schema --verify-generated` | **PASS (Zero Drift)** |
| V2 Registry (`internal/language/schema/generated_registry.go`) | 100% field parity with `buildActionCatalog()` (`AppIntent`, `EmittedKeys`, `MacOnly`, `NonMacOnly`, `MinVersion`, `MaxVersion`, `CompilerConstruct`, `Parameters`) | `go test -v -run TestP10_CatalogCLIAndMobileRegistryParity .` | **PASS (`505/505`)** |
| Mobile/iOS Bridge (`mobile_compiler.go`) | `currentMobileActionCatalog()` consumes `schema.DefaultRegistry()` directly | `go test -v -run TestP10_CatalogCLIAndMobileRegistryParity .` | **PASS (`505/505`)** |
| Action Emitter Ownership (`docs/architecture/action-emitter-ownership.json`) | Maps all 505 catalog entries + quarantined internal/V2 emitters | `go test -v -run TestP10_ActionEmitterOwnershipAndQuarantine .` | **PASS** |
| Automatic Action Propagation (`p10_ssot_propagation_test.go`) | Scenarios 1..4: new `.cherri` action, parameter update, AppIntent action, complex setter action propagate automatically across CLI, V2, Mobile, Docs, and Decompiler | `go test -v -run TestP10_AutomaticActionPropagation_Scenarios1To4 .` | **PASS** |

---

## 3. Release Track Compatibility Matrix (`F-07`)

| Track | Branch / Commit / Artifact | Action Catalog Size | Upstream Diff Footprint | Verification Status |
| :--- | :--- | :---: | :--- | :--- |
| **1. Upstream Pure Baseline** | `bcc0095754e2cc0baaeb4d93dae172b8153b4716` | `441` (`433` callables + `8` constructs) | `0` files | Baseline Reference |
| **2. Pure + External Pack** | `origin/apple-actions-pack-pure-core-20261022` (`141b9cc96cf1df3f9d1593548dc49ae8a46a256a`) | `441` core + `102` Pack entries (`48` added + `54` `*Advanced` aliases) | `0` compiler files modified (`extensions/cherri-apple-actions-pack/` only) | Verified by `tools/p10r3/verify_or_generate_pack.py` (`204/204` Pack tests) |
| **3. P10 Native Compiler** | `agent/cherri-p10-apple-actions-coverage` (`HEAD`) | `505` (`497` callables + `8` constructs) | Full native compiler, V2 schema, decompiler, iOS bridge | Verified (`505/505` Legacy, V2, Decompile, Round-Trip) |
| **4. Open Minis Skill** | `skills/cherri-shortcuts/compatibility-manifest.json` | Queries live CLI (`505` entries) | Synchronized via `compatibility-manifest.json` | Verified by `TestP10R_R25` & `TestP10R2_A28` |
| **5. iOS / iPadOS App** | `ios/` + `mobile_compiler.go` | `505` entries via `schema.DefaultRegistry()` | Protected UI files (`CherriEditorUITests.swift`, `CodeEditorView.swift`) untouched (`R23 PASS`) | Verified by `TestP10_CatalogCLIAndMobileRegistryParity` & `TestP10R2_A20` |
| **6. Preview (`preview-shortcut`)** | `preview-shortcut` pinned integration | Generic metadata + `505` catalog | Consumes shared action catalog | Verified by `TestP10R_R25` |
