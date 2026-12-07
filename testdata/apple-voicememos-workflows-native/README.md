# Voice Memos native workflow evidence

This fixture supports four public Voice Memos workflows: DeleteFolder,
DeleteRecording, OpenFolder and SelectRecording. The four other non-discoverable
Voice Memos metadata rows are outside this scope.

## Original inputs

| File | Original source | SHA-256 |
| --- | --- | --- |
| extract.actionsdata.json | Installed VoiceMemos 4.0 Metadata.appintents source on Mac 2 | bb3c175f113df5efeed5feef8d13303b278d9226f2b0a595ef0e1d42a3f108a6 |
| registrations.json | Exact four rows from the retained original ToolKit registry | 0d37667816617e161cbe8917a96a06818f55b35bc5e63131e7d7abd6490f2b3f |
| native01.json | Original native descriptor/helper/parameter-state observation | 2c7735815199d5497075f187739c6079257e25549734c15fdbf156bbfba1db50 |

The installed Info.plist was separately retained with SHA-256
366b925f13c513012386f2fb1c48bff412e64b916854ceef89a1f8b5961bf3b4.
The full ToolKit registry has SHA-256
f2f5765641e6700c29f481fa6d589ccd8a378adb8b231ddfab2fcbbef95a34b0.

The source projection used during discovery contains inferred descriptor fields.
Those fields are not wire authority. The four actual INAppIntentDescriptor
observations have Name "Voice Memos", BundleIdentifier "com.apple.VoiceMemos",
the exact AppIntentIdentifier, and TeamIdentifier "0000000000". No
ActionRequiresAppInstallation field was observed or injected.

## Observation and limits

The reviewed finite observer ran once on 2026-12-07, from 14:24:15.938553 to
14:24:16.850385 UTC, in SentinelX job job_3f6016351301. It observed four
descriptors, four parameter helpers and fourteen valid, exactly serialized
states. It did not execute an action, query folder/recording data or options,
read shortcuts, invoke providers, launch Shortcuts, or use a simulator.

The two collection helpers accepted ActionOutput, ExtensionInput and Variable
WFTextTokenAttachment values, plus an explicit empty array. The two singular
entity helpers accepted the same three reference kinds. No other literal
entity, nonempty fabricated entity array or dynamic reference kind is accepted
by this implementation. Compatible runtime entities remain the caller's input.

DeleteFolder, OpenFolder and SelectRecording have an explicit watchOS
obsoletedVersion "*" annotation. DeleteRecording has only the wildcard
availability annotation. No numeric minimum version or output type is inferred.

The observation is a native parameter-state proof. It is not proof of an
executed recording/folder operation, iOS device behavior, UI acceptance or
product release. Original C0 native specimen parity and Apple runtime gates
remain NeedsEvidence / BLOCKED_DEVICE until their separate requirements pass.

## Custody and review

The source reviewer verified all four raw source and registration rows and all
fourteen original synthetic forms before dispatch. Its retained receipt SHA-256
is 7f24c38cd5773919e9d5e8684ca944dda513698917fff4eac5136e9f8ee00427.

The original native process receipt SHA-256 is
e81674693cf9bcdc29a42d6fb3d701c9e38d702e9ca9bed3c13f5fd0377dec77.
Admission receipt SHA-256 is
2bff8c6eded7c0ee62d6e0766ba7a7db7416466b760eda7ebbf4594b7ba6e6b9.

Originals, controller, reviewed source packet and dispatch receipts are retained
under /mnt/development/cherri-continuous-apple-voicememos-11243ca6/evidence.
Asana task: https://app.asana.com/0/1219603572114432/1221236650373839
