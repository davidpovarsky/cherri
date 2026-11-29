package main

import (
	"strings"

	"github.com/electrikmilk/cherri/internal/language/backend"
)

// The native payload/label/date rows are produced once by the original
// exporter. Events only select those completed rows by a checked append range.
func (m *debugExportMetadata) sourceEventRows(nativeRows WFTextTokenAttachment) WFTextTokenAttachment {
	b := m.b
	total := b.count(nativeRows)
	rawTotal := b.count(debugLogValueRef(debugLogVariableName))
	previous, valid := m.variable("event_previous"), m.variable("event_valid")
	layout := m.variable("event_layout")
	b.setVariable(previous, b.number(0))
	b.setVariable(m.variable("event_errors"), b.number(0))
	group := strings.ToUpper(nextGeneratedUUID("debug-source-export"))
	b.add("repeat.each", backend.BuildRepeatEachStart(group, debugLogValueRef(debugSourceEventVariableName)))
	event := b.readVariable("Repeat Item")
	invalid := func() {
		b.setVariable(m.variable("event_errors"), b.number(1))
		b.text("{\"status\":\"SOURCE_EVENT_RANGE_INVALID\",\"items\":[]}")
	}
	row := b.typeBranch(b.kind(event), m.dictionaryType, func() {
		before := b.dictionaryField(event, "before")
		after := b.dictionaryField(event, "after")
		count := b.dictionaryField(event, "count")
		shape := b.dictionaryField(event, "sourceType")
		b.setVariable(valid, b.number(1))
		invalidate := func() { b.setVariable(valid, b.number(0)) }
		// No dictionary field reaches arithmetic until both its native
		// cardinality and native scalar class have been verified.
		for _, value := range []WFTextTokenAttachment{before, after, count} {
			value := value
			b.numberBranch(b.count(value), 4, 1, func() {
				b.typeBranch(b.kind(value), m.numberType, func() { b.add("nothing", map[string]any{}) }, invalidate)
			}, invalidate)
		}
		b.numberBranch(b.count(shape), 4, 1, func() {
			b.typeBranch(b.kind(shape), m.textType, func() { b.add("nothing", map[string]any{}) }, invalidate)
		}, invalidate)
		b.numberBranch(b.readVariable(valid), 4, 1, func() {
			for _, value := range []WFTextTokenAttachment{before, after, count} {
				rounded := b.produce("round", map[string]any{
					"WFInput": debugDateFieldToken(value.Value), "WFRoundTo": "Ones Place", "WFRoundMode": "Always Round Down",
				})
				b.numberBranch(value, 5, debugDateFieldToken(rounded.Value), invalidate, nil)
				b.numberBranch(value, 0, 0, invalidate, nil)
			}
			b.numberBranch(before, 5, debugDateFieldToken(b.readVariable(previous).Value), invalidate, nil)
			b.numberBranch(after, 0, debugDateFieldToken(before.Value), invalidate, nil)
			b.numberBranch(after, 2, debugDateFieldToken(total.Value), invalidate, nil)
			b.numberBranch(total, 5, debugDateFieldToken(rawTotal.Value), invalidate, nil)
			delta := b.math(after, "-", debugDateFieldToken(before.Value))
			b.numberBranch(delta, 5, debugDateFieldToken(count.Value), invalidate, nil)
			// 1 = explicit unsupported source layout; 2 = flat list;
			// 3 = scalar; 4 = an empty-only List<Unknown>; 0 = invalid.
			b.setVariable(layout, b.number(0))
			for _, contract := range []struct {
				shape string
				code  float64
			}{
				{"Unknown", 1}, {"Optional", 1}, {"JsonNull", 1}, {"JsonValue", 1},
				{"UnsupportedList", 1}, {"Dictionary", 1}, {"Void", 1},
				{"List<Bool>", 2}, {"List<Text>", 2}, {"List<Number>", 2}, {"List<Date>", 2},
				{"Bool", 3}, {"Text", 3}, {"Number", 3}, {"Date", 3}, {"List<Unknown>", 4},
			} {
				contract := contract
				b.typeBranch(shape, b.text(contract.shape), func() { b.setVariable(layout, b.number(contract.code)) }, nil)
			}
			b.numberBranch(b.readVariable(layout), 4, 0, invalidate, nil)
			b.numberBranch(b.readVariable(layout), 4, 3, func() {
				b.numberBranch(count, 5, 1, invalidate, nil)
			}, nil)
			b.numberBranch(b.readVariable(layout), 4, 4, func() {
				b.numberBranch(count, 5, 0, func() { b.setVariable(layout, b.number(1)) }, nil)
			}, nil)
			b.numberBranch(b.readVariable(valid), 4, 1, func() {
				b.setVariable(previous, after)
				m.sourceEventRow(event, shape, before, count, nativeRows, b.readVariable(layout))
			}, invalid)
		}, invalid)
	}, invalid)
	// The branch's single complete JSON record is this iteration's result.
	b.produce("getvariable", map[string]any{"WFVariable": row})
	return b.produce("repeat.each", backend.BuildLoopEnd(group, ""))
}

func (m *debugExportMetadata) sourceEventRow(event, shape, before, count, nativeRows, layout WFTextTokenAttachment) {
	b := m.b
	var sourceType any = "{\"status\":\"NOT_REQUESTED\",\"value\":null}"
	if m.options.includeTypes {
		encoded := b.base64(shape)
		sourceType = b.produce("gettext", map[string]any{"WFTextActionText": debugExportTextToken(
			"{\"status\":\"ANALYZED_SOURCE\",\"encoding\":\"base64-utf8\",\"value\":\"", encoded, "\"}")})
	}
	var label any
	if m.options.includeLabels {
		label = debugExportMetadataStatus("REDACTED")
		if !m.options.redact {
			value, present := b.dictionaryField(event, "label"), b.dictionaryField(event, "hasLabel")
			bad := func() { b.text(debugExportMetadataStatus("UNSUPPORTED_SOURCE_LABEL")) }
			label = b.numberBranch(b.count(present), 4, 1, func() {
				b.typeBranch(b.kind(present), m.numberType, func() {
					b.numberBranch(present, 4, 0, func() { b.text(debugExportMetadataStatus("ABSENT")) }, func() {
						b.numberBranch(present, 4, 1, func() {
							b.numberBranch(b.count(value), 4, 1, func() {
								b.typeBranch(b.kind(value), m.textType, func() {
									encoded := b.base64(value)
									b.produce("gettext", map[string]any{"WFTextActionText": debugExportTextToken(
										"{\"status\":\"PRESENT\",\"encoding\":\"base64-utf8\",\"value\":\"", encoded, "\"}")})
								}, bad)
							}, bad)
						}, bad)
					})
				}, bad)
			}, bad)
		}
	}
	emit := func(status string, items any) {
		parts := []any{"{\"status\":\"" + status + "\",\"sourceType\":", sourceType}
		if m.options.includeLabels {
			parts = append(parts, ",\"label\":", label)
		}
		parts = append(parts, ",\"items\":[", items, "]}")
		b.produce("gettext", map[string]any{"WFTextActionText": debugExportTextToken(parts...)})
	}
	b.numberBranch(layout, 4, 1, func() {
		emit("SOURCE_LAYOUT_UNSUPPORTED", "")
	}, func() {
		group := strings.ToUpper(nextGeneratedUUID("debug-source-export"))
		b.add("repeat.count", backend.BuildRepeatCountStart(group, debugDateFieldToken(count.Value)))
		index := b.math(before, "+", debugDateFieldToken(b.readVariable("Repeat Index").Value))
		b.listItem(nativeRows, index)
		items := b.produce("repeat.count", backend.BuildLoopEnd(group, ""))
		combined := b.produce("text.combine", map[string]any{
			"text": items, "WFTextSeparator": "Custom", "WFTextCustomSeparator": ",",
		})
		emit("SOURCE_EVENT_RANGE_VERIFIED", combined)
	})
}

func (m *debugExportMetadata) sourceEventCoverage() WFTextTokenAttachment {
	b := m.b
	invalid := func() { b.text("{\"status\":\"SOURCE_EVENT_COVERAGE_INVALID\"}") }
	return b.numberBranch(b.readVariable(m.variable("event_errors")), 4, 0, func() {
		last := b.readVariable(m.variable("event_previous"))
		total := b.count(debugLogValueRef(debugLogVariableName))
		b.numberBranch(last, 4, debugDateFieldToken(total.Value), func() {
			b.text("{\"status\":\"SOURCE_EVENT_COVERAGE_VERIFIED\"}")
		}, invalid)
	}, invalid)
}
