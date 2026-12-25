# Run a Shortcut in Apple's engine

`cherri debug` can run every scenario a second time in the real Shortcuts engine of a Mac, compare each step with its
own simulated run, and report every difference. Nothing is signed, imported or opened, and no user needs to be logged in.

```sh
# on the Mac itself
export CHERRI_APPLE_RUNNER='sh /path/to/tools/shortcut-apple-run/run.sh'
# from another machine
export CHERRI_APPLE_RUNNER='ssh MAC sh /path/to/tools/shortcut-apple-run/run.sh'
cherri debug FILE.cherri
```

A server that confines the compiler passes an open socket instead, with `--apple-fd=N`.

Setting the variable once is enough. `--apple` makes a missing variable an error, and `--no-apple` skips the Mac. The
result is in `runs[].appleEngine`; differences also appear as `W_APPLE_DIFFERS` and `E_APPLE_FAILED` findings.

## What runs on the Mac

Only actions whose result depends on their inputs alone, such as text, numbers, lists, dictionaries, dates and
conditions. Anything that needs a screen, a device, the network or another app is removed before the request leaves, and
an empty placeholder returns the value of the simulated run, so nothing can be sent, changed or deleted there. The Mac checks the request again against its own list, and runs it in
a sandbox (`engine.sb`) with no network, home folder, other programs or system services. A menu
keeps the choice the simulated run made.

Not covered: permissions, app actions, device values and iOS-only behaviour. Those still need a real device.

## How it works

`engine.m` loads the private WorkflowKit and ActionKit frameworks into `/usr/bin/perl`, because ActionKit refuses to load
into programs that do not ship with macOS. `run.sh` compiles it once for each macOS build and keeps it in `.build/`.
A Shortcut's call to itself, which is how compiled functions work, runs in the same process, because Apple's own service
for it needs a logged-in screen. `CHERRI_RUN_SECONDS` (20) limits a run, and `CHERRI_RUN_LOCALE` (`en_US`) sets the
language and number style. Last checked on macOS 27.3.1.
