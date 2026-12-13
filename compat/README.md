# Cherri CLI compatibility

Run scripts/build-cherri-compilers with a new output directory and Go 1.27.
The resulting cherri command retains the original V2 compiler and its authored
workflow checks by default. To compile official 2.4 language input, pass
--compiler=upstream-2.4 first. Do not interchange the two action catalogs.
No automatic fallback occurs after a failed parse.

compat/cherri-2.4 is electrikmilk/cherri c50f7fca4ad075878e4c52cba999b7328ad432ae
with its license and test suite. CLI fixtures run in subprocesses
because parser declarations and options leak across test cases. The round-trip
suite uses the current math fixture instead of the absent calc fixture. The paired CLI adds --unsigned-output=FILE to create an
exclusive new staging file with --skip-sign. This keeps the Skill from
writing signed or unsigned artifacts beside official source. Ordinary
invocations retain the upstream output behavior.

With V2 installed and CHERRI_UPSTREAM_BIN set to the absolute path of
the resulting cherri-2.4 executable, run
sh skills/cherri-shortcuts/scripts/test-compiler-pair.sh to exercise both
compilers and the shared V2 document verification gate.
This standalone CLI selector does not change the bundled iOS compiler.
