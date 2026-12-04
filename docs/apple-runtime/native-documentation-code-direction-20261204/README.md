# Native documentation code direction

Status: **SOURCE_ONLY — native qualification pending with the existing owner.**

The documentation reader currently lets its horizontal code container inherit the surrounding interface's layout direction. This change gives that container an explicit left-to-right layout environment. It is intended to keep code presentation consistent when the surrounding interface uses Hebrew or another right-to-left language.

## Scope

The sole product edit is one modifier on the existing horizontal `ScrollView` in `DocumentationSectionView`, in `ios/CherriApp/Documentation/DocumentationSearchView.swift`:

```swift
.environment(\.layoutDirection, .leftToRight)
```

The modifier is applied to the code container. The prose, section headings, legacy-example label and navigation chrome continue to inherit the surrounding layout direction. The existing `Text(verbatim: block.text)`, native scroll view, monospaced font, selection, sizing, padding and background remain intact.

No example strings are rewritten. This change does not add Unicode direction markers or replace Unicode text handling. Search, indexing, resources, identifiers and the rest of the view remain unchanged.

## Evidence boundary

The original complete file is 8,230 bytes, SHA256 `01192165c4b4b984d1fcdb08100adf0629dc44706265dbd29b744dae9b2f3e29`. The candidate is 8,304 bytes, SHA256 `0ae50a0b527eaf428fabdd4cb535f89182bed05e7b8a7c5ca0a19c9a2505b2d9`. Removing the single added line restores the exact original bytes.

This is a source and public-API rationale. No native visual defect was reproduced for this change, and no visual acceptance is claimed. No new tests were added or executed. Swift compilation, SDK typechecking, app build, simulator, device and CI qualification are **NOT_RUN** in this lane.

The source base is `eea0dc214206204fd8efaa25e9a5641b4c4b0043`. The independently reviewed implementation is [4584e10cbb485c7dc94eed24c752a129fed5a84e](https://github.com/davidpovarsky/cherri/commit/4584e10cbb485c7dc94eed24c752a129fed5a84e), tree `06d62f87d779b6ba262616b1ca27aecc6e3752fa`.

Independent source review `c5090eddc5497046f5718e97a1ddcc52662d3c279040956abaaadc645ecce83e` reported no findings. It reviewed the exact one-line inverse, original/current source and all 9,320 tree path/mode/object identities. That tree comparison is not a claim that every unchanged blob body was read. The owner separately read back the published ref, parent, complete tree identities and changed Swift body.

The owner preserved 31 original evidence records plus their inventory in a private 32-member archive, read back every member and obtained a successful durable-save receipt. Those custody checks are owner verification, separate from the independent source review. Public additions contain the Swift source and authored summaries; no raw logs, archives or private ownership records are published.

## Adoption

The existing native owner can qualify the change on a real documentation section in English and Hebrew, including horizontal scrolling, text selection and the surrounding prose direction. That work remains in the existing acceptance route; this component adds no separate release gate.

## API references

- [SwiftUI LayoutDirection](https://developer.apple.com/documentation/swiftui/layoutdirection)
- [EnvironmentValues.layoutDirection](https://developer.apple.com/documentation/swiftui/environmentvalues/layoutDirection)

Apple documents layout direction as an environment value that can be overridden for a view and its descendants. The implementation uses that existing mechanism with the original native components.
