# Source-preserving Menu wrapping

Status: source implementation and 28 authored bridge methods; **not built or executed**.
Owner: CHERRI-NEXT-COMPLETION-PRO, task 1221198521937799.
Base: ced14fa9a4916ef99ade4bdd32c6034cd243a313.

## Product change

NativeMenuWrapping adds a Menu around an eligible mapped original action or complete closed control group. The caller supplies a literal prompt, 1–64 literal choice titles, and the choice that will contain the original body. Other newly authored branches contain explicit nothing(). The payload may occupy the first, middle, or last choice.

Every existing body byte remains unchanged. Only new opening and closing lines are inserted. Each inserted delimiter line uses the selected region's existing indentation and LF or CRLF convention; the original missing final newline is retained. Prompt and titles use the existing Cherri string encoder. Exact duplicate title bytes, invalid selection indices and bounded-input violations are rejected. Canonically equivalent Unicode strings are not silently normalized or substituted.

## Original source and compiler contract

The original build request, document context, build profile, mode and source map remain authoritative. A closed original-compiler template contains one mapped wait(0) sentinel in the selected branch. The implementation checks the complete Menu marker topology, actual group identity, numeric control modes and exact sentinel mapping. All other branches must contain the original compiler's Nothing action; unexpected actions or marker layouts are refused.

The wrapper replaces only the template sentinel with the authenticated original source region. The original NativeShortcutStructureEditor enforces complete-region ownership and the original NativeStructureTransferSafety rules. Its complete typed native graph comparison remains unchanged. The source is recompiled through the original Swift/C bridge before publication; the plist is only an expected verification graph and is never decompiled into a replacement script.

The transaction checks cancellation and current generation before and after both original compiler requests. It publishes exactly once, only after exact requested source bytes and the complete rebuilt graph agree. A stale result, compilation error, altered source map, changed prompt/choice, unplanned action parameter or external/contextual dependency cannot publish.

The original If/Repeat entry point delegates to the same original planner body with one opening and one closing line. The only planner extension is the explicitly owned delimiter-lines overload. Its inverse patch restores the exact ced14 source. NativeStructureWrapping.swift, all 28 parent bridge methods, source scanner, transaction, transfer safety, compiler, source-map contract and original project remain byte-identical.

## Qualification to run

The new 28-method class exercises original Swift/C compilation for first/middle/last payload choices, one choice and EOF, nested CRLF/indent/comments, complete If/Menu/Repeat regions, original generated Number owners, closed internal producer references, Hebrew/Unicode and source-injection strings. It also checks precise byte rejection when Swift's canonical string equality would otherwise treat a different requested template as equal.

Negative controls retain the actual compiled source and corrupt only the candidate being rejected: Boolean marker modes, mismatched group identities, substituted branch actions and extra markers. Complete-graph rejection uses actual original compiler outputs with a changed Menu prompt, choice or outside action. Original external-producer, implicit Previous, partial-line and contextual loop-item restrictions remain in force.

Transaction cases use real compiler calls for success and stale-boundary checks. One explicitly named fault-injection case throws on the second compiler request to check that no edit publishes; that injected error is not represented as an observed compiler defect.

The separate overlay includes the unchanged parent bridge methods as well as this new class. Execution selection and resource allocation must be recorded before any build or test. No tests have run and no counts in this document denote a pass.

## Boundaries and preserved work

The parent If/Repeat candidate, its original build products, 188-input archive and previous operational failures remain in the parent workspaces. Its 28 methods were still unspent at this source checkpoint. The new Menu work has its own branch, workspace, source manifest and patch.

The visible editor integration remains owned by the original UI coordinator. This component does not change Preview, Workspace, Browser, toolbar, drag-and-drop or Undo/Redo UI code, and does not claim an in-app gesture result. There is no WebView, Shortcut/provider execution, signing, TestFlight, full 56/179 or full native suite acceptance here.

Fresh resource checks on both Macs are required before Apple execution. Protected foreign leases and actual producers remain reserved. A stopped admission is zero test executions; an existing build is not a test result.

## Independent source review and additional topology controls

Source-only review b849d02be13fd7672e87f30abf04d1d843015f2cccae10858aabad602a810431 found no production blocker. It identified a qualification limit in the original four mutations inside testMalformedTemplateModesGroupsAndBranchesAreRejected: unchanged plistSHA256 causes an earlier stale-map refusal. That original method and all other 23 original method bodies remain byte-exact.

Four separately named synthetic negative methods now bind the altered plist hash/count while retaining original source/request/spans, and update only affected action identifiers in the deliberately forged test map. They require invalidGraph rather than accepting any thrown error, covering Boolean modes, foreign branch groups, nonempty unselected branches and additional actions. These mutated maps/plists are explicit adversarial test fixtures, never authentic compiler output or observed device evidence. Production authentication and topology guards are unchanged. All 28 Menu methods remain NOT_RUN until actual Mac acceptance. Dedicated task-cancellation execution is still outside this authored class; cancellation guards received source review only.
