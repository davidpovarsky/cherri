# Register the original Apple Notes legacy fixture

The integrated Notes change added tests/apple-notes-upstream-filter.cherri.
The original repository inventory gate correctly failed because the existing
canonical root-fixture manifest did not yet include that file. Run 47859897279
tested merge ae43d9534494625da31c337cff15ebb4e0e1237d of integration head
9ed88b8982856d9547cffb4f151bc9864d6cb4fe.

The fixture preserves the original positional filterNotes contract. Its 300
bytes and SHA-256 36eb0f058abd0de9b0625e161087d46fc05449bca362f54403785e02aa8c8563
match the accepted Notes delivery. This change adds its single sorted entry to
tests/fixtures-manifest.json, bringing the inventory from 59 to 60 entries.
Every earlier entry stays in the same relative order. All 60 original fixture
files and all inventory/compiler assertions are byte unchanged.

The normal legacy-parity package test and the legacy-parity command both consume
this manifest. The ordinary compiler corpus still discovers the same root files;
the seven existing V2 fixtures remain in their separate mandatory V2 inventory.
No fixture is omitted or reclassified by this repair.

The original failed TestGate_RepositoryFixtureInventory was run once on the
candidate and passed, with no failure or skip. The exact command, original
streams, source and fixture pins are recorded in qualification.json.
No accepted Notes compiler cohort, full corpus, native test or 179-requirement
producer was replayed. The original hosted failure remains retained. Integration
and the normal hosted gates remain required.
