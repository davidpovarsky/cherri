# Inspector source adoption — 2026-12-14

The current development candidate still paired native action N with AX card N. A missing or extra card shifted later comparisons, and the accepted sibling-order, native-hierarchy and identity sources from PR27/PR29 were not ancestors of the candidate.

## Integrated source

This development branch starts at `4d319418bddebe60c37fb94039e5ee926344b327` and preserves all six original incoming commits through a normal merge of `6506154c32dbca375016dfd22bee1fe3c1dd3c3d`. Merge `86bd24fdb42c93a2c20e8796593cef5173c67dae` has only one resolved conflict: independent appended PROJECT_BOARD entries. All text from both sides is retained. All seven incoming Python source/test blobs are byte-identical to their original delivery.

The accepted runtime changes validate explicit sibling order before sorting, retain every compiled control marker in an explicitly unobserved expected hierarchy, and associate occurrences through independently exposed unique AX identity before evaluating their values. Missing, extra, reordered, ambiguous and conflicting cards keep their existing failure or review semantics. Labels, geometry, position and compiled structure cannot manufacture occurrence identity or observed UI evidence.

The required integration follow-up adds `editor_identity_mapping.py` and `editor_native_structure.py` to the existing `.github/workflows/build-test.yml` input fingerprint list. The workflow already executes the entry point indirectly through its original capture-consistency suite. Its method counts, timing limits, process ownership checks, permissions and acceptance conditions are unchanged. Repository runtime invocation already uses the complete sibling-module directory; no standalone file transfer was introduced.

## Actual bounded qualification

One execution on the integrated Python sources ran the seven affected modules: identity mapping, original Inspector, historical AX groups, parameter evidence, native structure, sibling order and capture consistency. All 98 named methods passed, with no failures, errors or skips. This includes the existing subprocess CLI checks for report generation, exit codes and independently bound observations. The 410 selected QA/workflow inputs matched before and after execution.

The first metadata parser appended the method name twice because Python 3.12 includes the full method path inside unittest parentheses. Its original receipt retains `allNamedMethodsPassed: false`. A separate, retained analysis reads the same raw output correctly and proves equality of all 98 expected method names without duplicates. No test was rerun or changed to resolve this reporting issue. Both records and the exact raw stdout/stderr are included in the custody archive identified in verification.json.

This qualification establishes the integrated Python/CLI behavior and input coverage. It is not a GitHub Actions run, live AX observation, Apple UI result, signing or TestFlight result. The full Inspector task remains open for its independent native evidence and product gates. Original historical nonpass executions and their qualification documents remain unchanged.

See [verification.json](verification.json) for source blobs, exact command, timestamps, artifact hashes and scope.
