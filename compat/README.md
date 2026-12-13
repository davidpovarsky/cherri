# Cherri CLI compatibility

Run scripts/build-cherri-compilers with a new output directory and Go 1.27.
The resulting cherri command retains the original V2 compiler and its authored
workflow checks by default. To compile official 2.4 language input, pass
--compiler=upstream-2.4 first. Do not interchange the two action catalogs.
No automatic fallback occurs after a failed parse.

compat/cherri-2.4 is electrikmilk/cherri c50f7fca4ad075878e4c52cba999b7328ad432ae
with its license and test suite. The identifier fixture runs in a subprocess
because the suite previously declared its enum twice. No runtime changes.
This standalone CLI selector does not change the bundled iOS compiler.
