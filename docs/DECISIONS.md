# Decisions

Major choices and the alternatives that were ruled out. Append only.

## 2026-12-25: agents debug the whole Shortcut by default, and only the final build is clean

- `cherri debug` compiles, checks the finished plist, and simulates every step. It reads the plist and not the
  source, so one debugger serves V2, Legacy and the vendored upstream compilers.
- The Skill's `build.sh` and the Shortcuts server run it on every build. Signed builds use the release profile and
  are rejected when a debugging action remains.
- A value only a device can give becomes a marked placeholder. It never counts as a checked result.
- Ruled out: an opt-in debug flag for agents, because they forget it. Injecting `debugLog()` after every action, because
  the result can be read only on a device and it changes the Shortcut being tested.

## 2026-12-25: real runs use Apple's engine on a Mac, with nothing real happening there

- `cherri debug` can repeat a run in the Mac's own Shortcuts engine (`tools/shortcut-apple-run`) and compare every step.
  It is on wherever `CHERRI_APPLE_RUNNER` is set. The simulated run stays the immediate check and follows what Apple's
  engine did in these comparisons.
- Actions with effects, a screen or a device behind them are replaced before the request leaves, not blocked on the Mac.
- Ruled out: GitHub's Macs, because every run would first start a new machine. `shortcuts run`, because it needs a signed
  import, a logged-in screen, and shows no step values. A tool of our own, because ActionKit loads only into programs
  that ship with macOS.
