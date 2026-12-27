# Engine probes

`inputs.json.gz` is a gzip-compressed UTF-8 JSON array of synthetic workflows and their inputs. Inspect it with `gzip -dc inputs.json.gz | python3 -m json.tool`. Each entry is [group, workflow, cases]. Each case is [ID, description, input items, time zone]. No responses, stubs or executable scripts are in the data.

From the repository root on a Mac with Python 3 and the runner prerequisites, run

```sh
export CHERRI_APPLE_RUNNER="sh $PWD/tools/shortcut-apple-run/run.sh"
scripts/apple-check --cherri /path/to/new/cherri
```

Use `--list` to see all inputs, or `--only m1-025` to repeat one. The full run starts with a typed reporter self-test. M2 replaces the original broken receiver and UI-blocked Match Text inputs. Both encodings of Output and Date remain for comparison. C1–C3 isolate If parameter types. See [engine facts](../../../docs/apple-runtime/engine-facts.md).

Only differences go to stdout, as TSV with ID, group, description, simulator and engine. Exit 0 means agreement, 1 means differences and 2 means incomplete execution. Errors go to stderr. The runner command is split into arguments without shell expansion. Each request has a 40-second engine and 120-second launcher limit.

The comparator reads JSON at Get Text before Output can lose it, checks explicit terminal output and compares stop action numbers. It reports unresolved device-dependent branches. The regex subjects each report First, index 1 and guarded access in order. A probe checks the stated observations, not every intermediate representation.
