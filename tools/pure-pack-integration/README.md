# Composed Pure Apple Actions Pack

This layer assembles the existing external Apple Actions Pack with ten separately developed opt-in modules. Its validator checks a complete workflow using the original component value validators and a single, unchanged action/UUID graph. It does not alter the original Pure compiler, its embedded action definitions, installed services or the individual component files.

## Why composition needs its own dispatcher

Calendar and Reminder setters share their native action identifiers across multiple properties. A standalone Title, Notes or Priority verifier intentionally rejects other properties with that same identifier. Running every standalone verifier against a mixed workflow therefore rejects a valid composition.

`verify_workflow.py` selects the existing bounded value contract by the pair `(native action identifier, property name)`. It keeps every action and its original index, including repeated actions and Nothing. All producer UUIDs are checked together before any setter is validated. The original reference, token-string/UTF-16, Boolean, quantity, attachment and Calendar status-getter functions remain authoritative.

The registry reads callable names, native identifiers, parameter keys and fixed values from the original component manifests. `components.lock.json` pins the manifest, module and verifier bytes; it is an input lock rather than another hand-maintained action catalogue. Priority values come from the original verifier's verified enum constants. Calendar status stays a bounded reference to an earlier original `My Status` getter; no literal status universe is invented.

## Inputs and assembly

The frozen base is Pack `141b9cc96cf1df3f9d1593548dc49ae8a46a256a`, version 0.1.1, with its 20 original modules. Nine supplementary module triples come from `8321d0ac2ae283145ddc332b90faec8b9fbf7b59`; the URL triple comes from `c05e9005dd94d00bacbab72c2606ba6989e15555`. The URL manifest's historical qualification fields are retained as originally published. Later qualification evidence is separate and is never fabricated by changing that manifest.

Provide a component input directory containing the ten original `pure-pack-*` folders and the three pinned files in each, as listed in the lock. The frozen Title verifier must also be at its original sibling path because the other guards import it there. Extract the bytes from the specified commits, not from an unverified working-tree HEAD. No network access or source checkout modification occurs during assembly.

```sh
python3 -B tools/pure-pack-integration/assemble_pack.py assemble \
  --base-pack /path/to/frozen-pack/extensions/cherri-apple-actions-pack \
  --components-root /path/to/pinned-component-inputs \
  --output /path/to/new-package \
  --archive /path/to/new-package.tar.gz

python3 -B tools/pure-pack-integration/assemble_pack.py verify /path/to/new-package
```

The output directory and archive must not already exist. The archive must be outside the package. Input hashes and declaration/filename conflicts are checked before creating the output directory. An interrupted directory write leaves an incomplete marker. A complete package includes all 30 modules, the original component files, a generated include index, generated metadata for 16 setter profiles, the composed guard and checksums covering every file. Archive member order, gzip timestamp and tar metadata are deterministic; the same verified byte snapshot is serialized without a second filesystem read.

The declaration collision scan uses the existing Pack generator's extraction convention. It is a source check; successful compilation by the original Pure compiler is a separate requirement.

## Compile and validate

Make a separate working copy of the assembled package. Place the entry `.cherri` file beside `apple-actions-pack-index.cherri` and its `modules` directory, and include the index once:

```cherri
#include 'apple-actions-pack-index.cherri'

// Use real Calendar/Reminder-producing actions in a runtime workflow.
// The supplied acceptance fixtures use synthetic values for compilation only.
```

This placement matters: original Pure resolves nested includes relative to the entry source directory. An entry outside that working copy cannot simply import a nested package index. Do not additionally import categories already included by the index. The original Pack's five remaining standard-library categories are read from its frozen wrapper, and the other categories remain included by their original modules.

Compile with the existing original Pure compiler and run the composed guard on the exact resulting unsigned artifact before signing or executing it:

```sh
/path/to/original/cherri /path/to/working-copy/example.cherri --no-ansi --skip-sign
python3 -B /path/to/new-package/verify_workflow.py /path/to/working-copy/example_unsigned.shortcut
```

A failing guard must block promotion of that output. The guard does not repair or rewrite the artifact. The historical installed wrapper assumes 20 modules, so this package does not overwrite that wrapper or claim to be installed. No signing, HubSign call, Apple Shortcuts execution or TestFlight operation occurs in these tools.

## What the composed gate proves

Every action must have a string identifier. Original parameterless non-setter actions may omit their parameter field, as Nothing does; the gate leaves them unchanged. A present parameter field must still be a dictionary, and every recognized setter must provide it. Producer UUIDs must be well formed and unique across the whole document. Every recognized Calendar/Reminder setter must have a supported property, the exact parameter key set, the original fixed Mode/ValueLabel types, a backward named input reference and its existing bounded value shape. Unknown properties fail closed. Names may repeat when their UUIDs are distinct and each reference's name matches its producer.

The result reports the real action count, actual checked indices, counts by callable, status-getter indices and quantity forms. A workflow containing none of these setters returns `NO_OPT_IN_SETTERS` with zero checked setters. It never credits arbitrary action semantics, dynamic runtime values, Calendar/Reminder object types or native execution. A syntactically accepted Priority variable is still rejected by the bounded literal Priority contract.

## Qualification

`run_original_pure.py` reuses the existing frozen process helper and admission/custody functions. It requires the already verified original `bcc0095754e2cc0baaeb4d93dae172b8153b4716` source, its previously built amd64 binary and original build receipt. It never builds another compiler.

The new batch assembles the package twice, compares archive bytes, copies it to an isolated compiler workspace, and compiles three new integration fixtures once each: a mixed workflow, an original baseline and a dynamic Priority rejection control. Twenty-two focused methods then inspect the unchanged original artifacts. The independent expected graph covers all 26 actions, 25 named producer UUIDs, all 16 profiles, 18 setters, a real original status getter, UTF-16 tokens, Boolean and quantity scalar types, cross-profile chains, the original header and Nothing.

Negative controls cover unsupported/malformed properties, forward and duplicate UUIDs, exact fixed-value types and native keys, invalid Boolean/quantity/attachment forms, wrong UTF-16 ranges, unproven status getters and dynamic Priority. Package controls cover pinned-source tampering, symlinks, unexpected/missing files, interrupted assembly, archive self-inclusion and verification of the exact archived snapshot. The original standalone guards are also applied to the same mixed artifact without rerunning their old compiler suites. On this artifact they reject Nothing's omitted parameter map before property dispatch; that observed exception is not attributed to property mixing alone.

The first assembly attempt stopped before compiler calls because category extraction excluded the digit in `a11y`. After its correction, all three original compiler calls succeeded and the two archives were byte-identical. The first 22-method artifact run then failed because the adapter incorrectly required a parameter map on Nothing. Eight methods passed, nine failed and five errored; 15 failure events include subtests. Those original failures remain separate and unchanged. The repaired gate then passed all 22 methods against byte-identical copies of the same three original artifacts: zero failures, errors or skips, and zero additional compiler calls. Only the composed guard and its generated package inventory/checksums changed. Both new 70-file archives were byte-identical. An independent read-only review reconstructed all three complete typed graphs and their original headers, including all 28 backward references in the mixed workflow, without rerunning the compiler or tests. The original compile receipt retains `wireComparisonPassed: false`; the separate continuation receipt establishes the repaired gate result. Existing component passes are not counted as a pass for this composition, the installed service, all 15 special actions or the 505-action coverage matrix.

Implementation commit: `8f9be67d7803768e66f5a805bca52e89ee0a9e95`. The separate [qualification record](qualification.json) binds the exact source, original failures, three original artifacts, successful continuation, independent reviews and privately retained evidence. This is an assembled, verified external package; installation and native Apple acceptance remain separate gates.
