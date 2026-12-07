# Retain the existing RP50 control originals

The original Corpus run 47833733854 completed all four acceptance shards on
actual merge source 470d7370c6eaef886552fcb6b89802cc4838443c. Its complete
receipt inventory exposed an additional custody gap: the local RP50 harness
process receipt, Go event stream and stderr were not uploaded. The old missing
artifacts remain missing; a passing parent is not a replacement.

The existing test-only CHERRI_AI_ACCEPTANCE_EVIDENCE_OUTPUT interface already
requires an owned external directory and creates a fresh child for each
control. This change supplies that existing setting to the guarded reservation
and execution steps. The original TestAIEvaluationHarnessEvidenceRetainsExternalRequirement
control writes its actual records and results to
rp50-control/original-control-records.json and keeps the three original process
files below that directory. Existing narrow process/Go/stderr upload patterns
cover those files; one additional exact path preserves the control record.
The synthetic missing-originals control receives its own distinct directory.
No provider or measurement configuration is added.

No Go implementation, assertion, test selection, timeout, acceptance
requirement or original producer is changed. The supplemental parent's
separate old missing RP50 occurrence is not retrospectively accepted. Future
intake can use the actual retained control occurrence only after its own
original source/process/hash validation.

The bounded qualification executes the actual reservation shell against
disposable owned directories, checks fresh creation and refusal of existing
or symlink roots, and verifies the four required file shapes are selected while
five unrelated key/archive/binary/JSON names are excluded. All five controls
passed. Earlier retention-hook controls remain source-bound to their original
commit and are not presented as a new producer run.

This is source/retention qualification only. Hosted upload acceptance awaits
the integrated workflow. RP50's local harness tier does not establish external
AI measurement, AI quality, native runtime, complete179 acceptance or release.
The original local control explicitly retains the external requirement.
