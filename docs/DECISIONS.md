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

## 2026-12-25: A server reaches Apple's engine through a socket and a locked Mac

The live service confines the compiler to one binary without network access. It therefore gets an open socket
(`--apple-fd`), and the service's own bridge talks to the Mac. The Mac does not trust the request: `engine.m` refuses
every action outside its list, and `engine.sb` runs the engine without network, home folder or other programs.
Rejected: letting the confined compiler start `ssh`, which would need its key and the network inside the sandbox;
and trusting the compiler's replacement of actions alone, because the source comes from any connected user.

## 2026-12-25: `??` checks for an empty text itself

Apple's "has any value" is also true for an empty text (macOS 27.3), so `"" ?? "Guest"` gave an empty text in every
compiler. The If now asks for a value and, read as text, for one other than an empty text. Types that cannot be an
empty text keep the single check.
Ruled out: comparing without reading as text, because Apple stops with "Please choose a value for each parameter" on
an empty list or dictionary; and counting characters, which adds an action and replaces a list of empty texts.
The same applies to `if name` and `!name`: they keep Apple's meaning, and the debugger warns when the value is an empty text.
