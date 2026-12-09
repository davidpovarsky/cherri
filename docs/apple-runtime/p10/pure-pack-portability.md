# Pure Original (`bcc0095`) vs Pure+Pack (`141b9cc`) vs P10 Native Portability Report

- **Source Commit**: `07325904861c96628d1b136f92c3ef69ef95ec01`
- **Input Dependency Fingerprint**: `b8f3dc178f07e3ab8e0bc443a833e22ce1915cc5e5e74d3863790e5877a2140d`
- **Upstream Pure Baseline Commit**: `bcc0095754e2cc0baaeb4d93dae172b8153b4716` (`441` catalog entries: `433` callable actions + `8` compiler constructs)
- **Pure+Pack Overlay Commit**: `141b9cc96cf1df3f9d1593548dc49ae8a46a256a` (`441` Pure Original names + `102` declarative Pack entries [`48` new actions + `54` `*Advanced` aliases]; `487` of the `722` P10 catalog entries are supported in Pure+Pack)
- **P10 Native Branch Commit**: `07325904861c96628d1b136f92c3ef69ef95ec01` (`722` catalog entries). 722 current P10 catalog entries = 441 names from Pure Original at bcc0095754e2cc0baaeb4d93dae172b8153b4716 + 48 additional names supported by Pure+Pack at 141b9cc96cf1df3f9d1593548dc49ae8a46a256a + 233 further P10 names. Pure and Pack support are computed independently from their original definitions; current compiler support does not imply native runtime execution.

- **Later Fork Catalog Extensions**: `217` current names are absent from both pinned historical definition sets. Their exact current source locations and compiler execution evidence are recorded in the complete coverage matrix. This does not classify their portability in any later separately qualified Pack.

## Exact Classification of the 15 Go-Only Actions Evaluated Between Pack and P10

| # | Action Name | Apple Identifier | Classification | Pure Original (`bcc0095`) | Pure+Pack (`141b9cc`) | P10 Native |
| :---: | :--- | :--- | :--- | :---: | :---: | :---: |
| 1 | `createRemindersList` | `com.apple.reminders.TTRCreateListAppIntent` | `REQUIRES_APPINTENT_DESCRIPTOR` | NO | NO (Excluded from Declarative Pack) | YES (Native Go) |
| 2 | `editEvent` | `is.workflow.actions.setters.calendarevents` | `P10_ONLY_GO_REQUIRED` | YES (Declarative Stub) | NO (Excluded from Declarative Pack) | YES (Native Go) |
| 3 | `editReminder` | `is.workflow.actions.setters.reminders` | `P10_ONLY_GO_REQUIRED` | NO | NO (Excluded from Declarative Pack) | YES (Native Go) |
| 4 | `openBook` | `com.apple.iBooksX.OpenBookIntent` | `REQUIRES_APPINTENT_DESCRIPTOR` | NO | NO (Excluded from Declarative Pack) | YES (Native Go) |
| 5 | `playAudiobook` | `com.apple.iBooksX.PlayAudiobookIntent` | `REQUIRES_APPINTENT_DESCRIPTOR` | NO | NO (Excluded from Declarative Pack) | YES (Native Go) |
| 6 | `playVoiceMemo` | `com.apple.VoiceMemos.PlaybackVoiceMemoIntent` | `REQUIRES_APPINTENT_DESCRIPTOR` | NO | NO (Excluded from Declarative Pack) | YES (Native Go) |
| 7 | `recordVoiceMemo` | `com.apple.VoiceMemos.RecordVoiceMemoIntent` | `REQUIRES_APPINTENT_DESCRIPTOR` | NO | NO (Excluded from Declarative Pack) | YES (Native Go) |
| 8 | `run` | `is.workflow.actions.runworkflow` | `ALREADY_UPSTREAM` | YES (Native) | YES (Inherited from Upstream) | YES (Native Go) |
| 9 | `searchSpotlight` | `com.apple.Spotlight.SearchSpotlightIntent` | `REQUIRES_APPINTENT_DESCRIPTOR` | NO | NO (Excluded from Declarative Pack) | YES (Native Go) |
| 10 | `setSilentMode` | `com.apple.ShortcutsActions.SetSilentModeAction` | `REQUIRES_APPINTENT_DESCRIPTOR` | NO | NO (Excluded from Declarative Pack) | YES (Native Go) |
| 11 | `startNotesAudioRecording` | `com.apple.Notes.StartRecordingLinkAction` | `REQUIRES_APPINTENT_DESCRIPTOR` | NO | NO (Excluded from Declarative Pack) | YES (Native Go) |
| 12 | `startStopwatch` | `com.apple.clock.StartStopwatchIntent` | `REQUIRES_APPINTENT_DESCRIPTOR` | NO | NO (Excluded from Declarative Pack) | YES (Native Go) |
| 13 | `stopStopwatch` | `com.apple.clock.StopStopwatchIntent` | `REQUIRES_APPINTENT_DESCRIPTOR` | NO | NO (Excluded from Declarative Pack) | YES (Native Go) |
| 14 | `stopVoiceMemoRecording` | `com.apple.VoiceMemos.StopRecording` | `REQUIRES_APPINTENT_DESCRIPTOR` | NO | NO (Excluded from Declarative Pack) | YES (Native Go) |
| 15 | `transcribeText` | `com.apple.ShortcutsActions.TranscribeAudioAction` | `REQUIRES_APPINTENT_DESCRIPTOR` | YES (Declarative Stub) | NO (Excluded from Declarative Pack) | YES (Native Go) |
