# Native rename alert identity and selection observation

## Observed failures

The unchanged original UI methods ran against source 9ae5578db47d9360b06ca46f1bf54b24acee20d3 and accepted compiler/core 4939c84014eb165ad7a47847ea970c74a604e0bd.

The enum rename case reached the real system alert. Its visible, keyboard-focused text field had the original New Name placeholder, but its native accessibility tree omitted renameTextField. The original test stopped before typing a name or invoking the service rename. The SwiftUI field already had the identifier modifier.

The definition case selected the first-line declaration in the original editor. The accessibility tree showed both selection handles, but no definition banner or language error. References in the same product did publish its selection banner before a separate toolbar failure. These facts do not identify which internal delivery/publication guard rejected the definition case. The per-render replacement hypothesis remains unverified.

## Product change

CherriRenameAlertPresenter adapts the existing rename presentation to UIAlertController. It assigns renameTextField to the actual UITextField, retains Rename and Cancel, and uses only the presenter attached to this editor. It never searches global windows or dismisses another owner's controller.

The presenter binds the original document, language owner, source revision and action sequence. It revalidates the existing service capability before presentation, field changes or confirmation. The original commitRename method and its versioned-service, source and action guards are unchanged. A stale or dismantled presenter can dismiss only its own alert.

## Bounded observation for the next original E03 execution

Observation is compiled only in DEBUG and enabled by the existing --uitesting argument or explicit --source-selection-trace. Existing selection, source, owner, window, unambiguous-editor and action predicates remain unchanged. No retries, timers, synthetic selection or inferred success are added.

Each app process writes at most 512 records and 128 KiB to:

    Library/Caches/CherriSourceSelectionTrace/trace-<session UUID>.jsonl

The integration owner should copy these original files from the app's data container after the selected methods and before removing any simulator/app data. They survive app termination and simulator shutdown. Each write is synchronized; existing files are neither overwritten nor removed.

Records contain only fixed events, sequence/uptime, process and navigation/delivery/document-owner/view identities, booleans and UTF-16 ranges. They contain no authored source, symbol spelling, URI, filesystem path, diagnostic/error text, credential or source digest.

1. navigationAccepted records the authenticated target.
2. deliveryCreated and anchorDeliveryChanged distinguish immutable renders.
3. nativeObserved and nativeReady record actual post-selection observation.
4. publicationQueued, queueSuperseded and admission events identify the retained or rejected delivery.
5. nativeRevealed, published and publicationRejected distinguish native reveal from publication. Document/owner/caret changes remain explicit.

Ordinary typing with no active navigation produces no delivery records.

## Validation boundary

The implementation starts from ad40042f188a3e69207cf973fc523e6c5fa489ce. All original UI/unit tests and deadlines remain unchanged. Release-mode navigation/delivery token streams and original definition, reference and rename method predicates are preserved.

Native compilation and original affected UI execution remain assigned to the integration owner. This source checkpoint does not claim that the enum UI, E03 UI, complete editor or application passed.
