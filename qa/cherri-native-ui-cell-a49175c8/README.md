# Cherri UI-cell successor for the frozen 37020c43 candidate

This is an isolated QA source preparation above PR90. The application candidate is
`37020c4315cf2284ba0efb4fd3abc65cd218910f` (PR93 above PR92/91/89 and 2eac).
The QA branch containing this directory is not an application source candidate.

## Exact changes

The original PR87 preparation in `../cherri-native-ui-cell-555c9cb6/`, including
its manifest, controller, helper and 32-control results, is preserved byte for byte.

The successor helper pins the new application source and adds exactly one reviewed
configurable selector:

`CherriUITests/NativeSourceParameterUITests/testScriptParameterListAndReentryKeepPublishedDraftAndSingleUndo`

That real test uses the existing launchFixtureApp/openFixture/restoreFixtureLanguage
route. Its Done label matches the production Hebrew SourceParameters string.
The original seven recovery families and the other 11 configurable selectors remain
unchanged. The 23-selector global gate, 16 scenario references, seven root visual
checks and eight required cells remain governed by the original release contract.

The successor controller changes only its private configuration filename
(three references), private helper filename (two references), and exact helper hash.
Every controller function is byte-identical to PR87. The original source/build,
readiness, warm-installed app, device custody, raw BFT xctestrun, process, memory,
disk, timing, appearance read/set/read/restore and shutdown guards are retained.
All helper functions are identical except the source-rejection diagnostic text
inside validate_scope; the changed source and selector constants are explicit.

## Reproduction and changed-boundary qualification

`prepare_successor.py` reads the two original PR87 files and checks their exact
SHA-256 before producing the successor. It verifies that reversing the declared
substitutions recovers both original files exactly, compares all controller
function bodies, parses source without executing the controller, and writes the
full `source_delta.patch` and `SOURCE_REVIEW.json`. Existing differing outputs
are rejected rather than overwritten.

At 2026-12-13 04:04:53 UTC, four focused local code tests passed once:

1. The exact new frozen source accepts the exact added selector.
2. The old 2eac source is rejected.
3. The PR92 parent without PR93's new-document QA correction is rejected.
4. A near-match selector is rejected.

The actual subprocess elapsed 0.080 seconds; unittest reported 4 tests in 0.001
seconds. Sources were unchanged across the run. The original 32 controls were
not rerun. The device and configuration in this small test file are synthetic
data and were never used as an execution destination.

## Runtime boundary

No Native controller was imported or executed. There is no runnable configuration
or peer admission here. The configuration hash remains
`REVIEW_REQUIRED_CELL_CONFIGURATION_SHA256`.

The controller expects its corresponding private filenames when staged by the
execution owner:

- `native24_ui_cell_a49175c8.py`
- `native_ui_cell_a49175c8.py`
- `native-ui-cell-a49175c8-config.json` (not supplied)

The real device.plist schema still requires validation against the actually owned
device. Original device schema assumptions were not broadened. Actual final-source
BFT, selected-method binding, warm-install/readiness/custody receipts, original
resource gates, exact reviewed configuration hash and fresh peer admission remain
required before a single bounded shard. Several separately admitted shards may
be needed; there is no automatic matrix loop or retry.

The planned BFT selection is the original 355 plus six added unit tests and one
added UI test. Hadas independently confirmed the source discovery union of 362;
this is not a successful build or test execution. Every executed selector must
still be contained in the actual final-source BFT selection.

The original CELL_PLAN remains historical planning/source data for 2eac. Its
unchanged family/scenario/visual requirements can inform the new concrete plan,
but its old source binding must not be presented as a current-source receipt.
The raw xctestrun and release contract must remain unchanged.

**SOURCE:** scoped preparation and four changed-boundary controls only.
**BUILD / NATIVE / PHYSICAL:** not run for this preparation.
**TestFlight:** not released. Cell/environment/root visual acceptance remains null.
