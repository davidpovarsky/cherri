# Bundled sharing actions: Dropbox folder and Imgur

## Source and scope

This component adds createDropboxFolder and uploadToImgur to the canonical Go action definitions. The original live catalog producer and language schema generator supply both language frontends. The source base is 16068fa0fb406f565214f87819b51fddab380b86; final integration must apply this additive change to the separately qualified Books-corrected lineage, without replacing either existing Books cache invalidation body.

The native identifiers, parameter keys, types, enums and defaults come from the retained Apple files under docs/apple-runtime/macos-27/. Their hashes and selected definitions are preserved in tests/apple-builtin-sharing-metadata-20261205.json. The current Imgur parameter states were also instantiated and serialized on the authorized Mac2 host using the retained data-only JXA probe. No workflow action was executed.

These are **Apple bundled service actions**, not third-party App Intents. Imgur's application attribution is retained in the evidence and is not synthesized into an AppIntentDescriptor.

## Authoring and parameter behavior

- createDropboxFolder takes the original WFFilePath text parameter. Literal paths, dynamic text references and the native text codec remain supported. Required nil is rejected. No output type is invented because the native definition advertises none.
- uploadToImgur takes an image variable and seven optional fields: anonymous upload, direct image link, album creation, album layout, album privacy, title and description.
- Every optional field stays absent when omitted or passed as nil. Apple's defaults are documented, not injected by Cherri.
- The three switches remain real Boolean values, including explicit false.
- Album layout accepts the original Blog, Grid, Horizontal and Vertical values. Album privacy accepts Public, Hidden and Secret. Dynamic references are supported by the original native parameter states.
- directLink is active for individual-image uploads. Layout and privacy are active for albums. Explicit inactive fields are preserved during import.
- The image input excludes Ask in Apple's variable-picker metadata. The action-local guard checks the real varValue or reference descriptor in both frontends.
- The Imgur output uses the original compiler's variable output, allowing URL results to feed subsequent actions without replacing producer UUIDs.

The command cherri --docs=sharing --no-ansi generates the public Imgur signature and enum reference directly from these definitions. cherri --docs=documents --no-ansi supplies the Dropbox documentation. No second hand-maintained signature catalog is introduced.

## Native enum carrier correction

The new focused tests exposed a real distinction between text and enum parameter states. Apple's WFVariableStringParameterState preserves a WFTextTokenString for dynamic text. Its Imgur WFStringSubstitutableState normalizes a single dynamic enum reference to WFTextTokenAttachment.

The authoring and import changes are restricted to exactly is.workflow.actions.imgur.upload and WFImgurAlbumLayout / WFImgurAlbumPrivacy:

1. Authoring emits the observed attachment carrier.
2. The existing typed reference allowance admits the same native form.
3. Semantic import uses the original ordinary attachment renderer for those two fields. The generic text path otherwise emits a rawRef call; the diagnostic reproduction demonstrated that Legacy rejected that nested enum argument with "Variable or Global '' does not exist".
4. Unknown enum values, unknown native fields and historical token-string enum envelopes retain exact native fallback. They are never silently normalized.

The importer hook is one delegation in renderParameterValuePair; its exact allowlist lives in actions_builtin_sharing.go. All existing Books code bodies remain untouched. The compiler agent and root confirmed the file boundary before the edit.

## Evidence boundaries

The eight Imgur state cases cover omitted options, explicit true/false switches, active album options, retained inactive album options, dynamic title, dynamic switches, dynamic enums and native enum normalization. All use synthetic values. They observe native parameter-state serialization and validity, **not provider execution, account availability or successful uploads**.

The original Dropbox folder definition and its parameter-state metadata are retained. The current Mac2 action object was not missing, but its parameters were not enumerable through the existing probe. The probe error is preserved verbatim. Current runtime availability, service access and successful folder creation are unverified. This component does not infer availability versions or a public ToolKit listing for that action.

Focused tests exercise actual Legacy and V2 compilation, XML and binary whole-tree import in hybrid/lossless modes, optional-key absence, all parameter codecs, invalid input rejection, output identity, and exact fallback for unrepresentable native variants. The qualification record alongside this document records the executed commands and results. No previous Notes, Focus, quitApp or Actions-pack acceptance is replayed or counted here.
