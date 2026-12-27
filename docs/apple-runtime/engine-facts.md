# Shortcuts engine facts

Run `CHERRI_APPLE_RUNNER="sh $PWD/tools/shortcut-apple-run/run.sh" scripts/apple-check` on the Mac with the checkout's `cherri` on PATH. Append `--only ID` for one row or `--list` for the complete index. M1 and M2 are two passes on macOS 27.3.1 (26C91, en_US). C uses independent comparison controls on that version. Repeat on other locales and releases before generalizing.

| Observed behavior | macOS | Repeat with --only |
|---|---|---|
| Dictionary → Get Text preserved JSON. A bare WFOutput attachment returned one blank Text. A one-reference WFTextTokenString delivered the JSON, including in compiled One. | 27.3.1 | m1-025, m2-002, m2-003 |
| Wrapped self-call returns Number 0/1 and Boolean false/true distinctly. Boolean conversion gives No/Yes. Nothing and empty list give zero items. Scalar A and singleton A each give one. Blank is one. A,B give two. | 27.3.1 | 01-receiver |
| Type 4 WFNumberSubstitutableState on numeric references emits JSON false/true. Type 3 emits numbers. A quoted token stays text. | 27.3.1 | 02-bool-json |
| Array substitution retains a single empty string and numeric zero. Text nonblank rejects the singleton blank and accepts blank followed by B. Date becomes localized Text. Empty map is one item with zero keys. | 27.3.1 | 03-envelope, m2-022 |
| Nonempty list and Item At Index with omitted index, 0, −1 or past end stops (POSIX 33). 1.5 selects item 1. Empty First, Last and index 1 continue with zero items. | 27.3.1 | 04-index |
| Literal Match Text returns Text Match. First and index 1 agree on 123, 781, multiple matches, none and a zero-width blank. The last two have counts 0 and 1. | 27.3.1 | 05-regex |
| Missing and null simple keys continue empty. Blank, false and zero survive. A malformed intermediate can stop direct key access. Explicit Get Dictionary returns no items on those inputs, a scalar, bad JSON and [1,2]. | 27.3.1 | 06-keys, m1-20 |
| Exact dotted key wins, otherwise a path is tried. Missing first component of a.b with A.B stops. First JSON duplicate wins. Nested arrays flatten on read. | 27.3.1 | 12-decoder |
| Get Type on no items gives no labels. Unset and cleared variables read empty and continue. An early read followed by append gives X. | 27.3.1 | 10-variable |
| Both zero products display 0 and format 0.00. ±2.5 round away from zero. Round to hundredths gives 1.01 for 1.005, Format gives 1.00. Integer 9007199254740993 survives Round and Format but Text and type 3 substitution end in 990. | 27.3.1 | 07-numbers |
| Number stops on x7 and blank. Get Numbers gives a single Boolean false. Both read 1,5 as 15 and 1e3 as 1000. | 27.3.1 | 12-decoder |
| Known Text distinguishes A/a, İ/i, accents and Hebrew points. Canonically equivalent accents match in equality, contains, prefix and suffix. | 27.3.1 | 08-text |
| Modern If comparisons on an untyped key or its item stop (ConditionalAction 1), even with text operands. Presence works. Matching reference coercion removes that stop. Date predicate truth remains unverified. Known Text 1 vs numeric 1 gives No. Legacy numeric equality distinguishes Text 4 from Number 4. | 27.3.1 | comparison, 09-opaque |
| First and Repeat Item of a literal Text list compared successfully. From a dictionary value both stopped, as did its variable alias. A self-call returning Text compared successfully. Does Not Contain and Ends With stopped on the untyped key. All eight controls worked with a Text cast. | 27.3.1 | Compare "ab" to "ab", suffix "b" or excluded "z", with and without WFStringContentItem. See TestMeasuredComparisonSources and TestMeasuredSelfRunText in internal/shortcutdebug. |
| Bare WFDate produced no items. With a wrapped date and unit days, New York noon plus one day stays noon, plus 24 hours becomes 13:00 or 11:00. Spring 02:30 advances to 03:30. Fall 01:30 uses the earlier instant. | 27.3.1 | 11-calendar |

The runner uses a nested controller for self-calls. Get Type names are localized. These probes do not establish installed Shortcut behavior, Objective-C classes, HTTP body bytes, a zero sign bit, display pass-through, pickers or permissions. A change to what authors can write remains an OWNER DECISION.
