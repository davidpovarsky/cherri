/*
 * Copyright (c) Cherri
 */

package shortcutdebug

import (
	"crypto/md5"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"math"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"
)

type handler func(*engine, Action, *frame) ([]Value, error)

// handlers holds the actions whose result depends only on their inputs. All
// other actions are listed for the agent and return an Unknown value.
var handlers map[string]handler

func init() {
	handlers = map[string]handler{
		"nothing":             func(*engine, Action, *frame) ([]Value, error) { return nil, nil },
		"comment":             func(_ *engine, _ Action, f *frame) ([]Value, error) { return f.last, nil },
		"gettext":             doText,
		"number":              doNumber,
		"dictionary":          doDictionary,
		"list":                doList,
		"url":                 doURL,
		"setvariable":         doSetVariable,
		"appendvariable":      doAppendVariable,
		"getvariable":         doGetVariable,
		"exit":                func(*engine, Action, *frame) ([]Value, error) { return nil, errStop },
		"output":              doOutput,
		"runworkflow":         doRun,
		"math":                doMath,
		"calculateexpression": doExpression,
		"round":               doRound,
		"statistics":          doStatistics,
		"number.random":       doRandom,
		"format.number":       doFormatNumber,
		"count":               doCount,
		"getitemfromlist":     doItemFromList,
		"additemtolist":       doAddToList,
		"getvalueforkey":      doGetValue,
		"setvalueforkey":      doSetValue,
		"detect.dictionary":   doDetectDictionary,
		"detect.number":       doDetectNumber,
		"detect.text":         doDetectText,
		"detect.link":         doDetectLinks,
		"detect.date":         doDetectDate,
		"getitemtype":         doItemType,
		"text.combine":        doCombine,
		"text.split":          doSplit,
		"text.replace":        doReplace,
		"text.match":          doMatch,
		"text.match.getgroup": doMatchGroup,
		"text.changecase":     doChangeCase,
		"text.trimwhitespace": doTrim,
		"base64encode":        doBase64,
		"urlencode":           doURLEncode,
		"geturlcomponent":     doURLComponent,
		"hash":                doHash,
		"date":                doDate,
		"adjustdate":          doAdjustDate,
		"format.date":         doFormatDate,
		"gettimebetweendates": doTimeBetween,
		"ask":                 doAsk,
		"choosefromlist":      doChoose,
		"getclipboard":        func(e *engine, _ Action, _ *frame) ([]Value, error) { return e.clipboard, nil },
		"setclipboard":        doSetClipboard,
		"showresult":          doShow("Show", "Text"),
		"alert":               doShow("Alert", "WFAlertActionMessage"),
		"notification":        doShow("Notification", "WFNotificationActionBody"),
		"speaktext":           doShow("Speak", "WFText"),
		"previewdocument":     doQuickLook,
		"delay":               func(_ *engine, _ Action, f *frame) ([]Value, error) { return f.last, nil },
		"setitemname":         doSetName,
		"getstoredcontent":    doGetStored,
		"setstoredcontent":    doSetStored,
		"deletestoredcontent": doDeleteStored,
		"measurement.create":  doMeasurement,
	}
}

func (e *engine) perform(action Action, f *frame) ([]Value, error) {
	switch action.short() {
	case "file.select", "selectphoto", "selectcontacts":
		name, _ := e.variant(action)
		if name == "" {
			name = action.Identifier
		}
		if e.cancel(name) {
			e.effect(action, f)
			return nil, errStop
		}
	}
	if output, used, err := e.mocked(action); used {
		e.effect(action, f)
		return output, err
	}
	if run := handlers[action.short()]; run != nil && strings.HasPrefix(action.Identifier, nativePrefix) {
		return run(e, action, f)
	}
	return e.onDevice(action, f)
}

func (e *engine) onDevice(action Action, f *frame) ([]Value, error) {
	e.source = sourceDevice
	if e.catalog == nil || !e.catalog.Known(action.Identifier) {
		e.note = "Unverified native action. Check its behavior on a device."
	}
	if e.program.generated[action.Index] {
		e.devices[action.Index] = true
	}
	e.effect(action, f)
	var kind string
	if e.catalog != nil {
		_, kind = e.variant(action)
	}
	return []Value{Unknown{Type: kind, Preview: e.describe(action)}}, nil
}

// mocked returns the scenario's sample output for an action. Consecutive
// samples for the same action are used in order and the last one repeats.
func (e *engine) mocked(action Action) ([]Value, bool, error) {
	for index, mock := range e.scenario.Mocks {
		if !mock.matches(action, e.describe(action), e.scenario.lines[action.Index]) {
			continue
		}
		e.usedMocks[index] = true
		e.mockedActions[action.Index] = true
		if mock.Fail != "" {
			return nil, true, failure("E_ACTION_FAILED", "The scenario makes this action fail: %s", mock.Fail)
		}
		var raw = mock.Output
		if len(mock.Outputs) > 0 {
			raw = mock.Outputs[min(e.mockUses[index], len(mock.Outputs)-1)]
		}
		e.mockUses[index]++
		var value, err = sampleValue(raw, e.zone)
		if err != nil {
			return nil, true, failure("E_SCENARIO_MOCK", "The sample output cannot be read: %v", err)
		}
		e.source = sourceSample
		return value, true, nil
	}
	return nil, false, nil
}

func unknown(kind, why string) []Value { return []Value{Unknown{Type: kind, Preview: why}} }

func (e *engine) approximate(note string) { e.note = note }

func option(action Action, key, fallback string) string {
	if text := action.text(key); text != "" {
		return text
	}
	return fallback
}

// setting evaluates an option that may hold a variable.
func (e *engine) setting(action Action, key, fallback string, f *frame) string {
	if action.Params[key] == nil {
		return fallback
	}
	var items = e.evalText(action.Params[key], f)
	if len(items) == 0 {
		return fallback
	}
	return textOf(items[0])
}

func flag(action Action, key string, fallback bool) bool {
	var raw, ok = action.Params[key]
	if !ok {
		return fallback
	}
	var number, valid = toFloat(raw)
	if !valid {
		return fallback
	}
	return number != 0
}

func doText(e *engine, a Action, f *frame) ([]Value, error) {
	return e.evalText(a.Params["WFTextActionText"], f), nil
}

func (e *engine) number(items []Value, what string) (float64, []Value, error) {
	if hasUnknown(items) {
		return 0, unknown("number", what+" of "+bare(preview(items))), nil
	}
	if len(items) == 0 {
		return 0, nil, failure("E_EMPTY_NUMBER", "%s is empty, so there is no number to work with.", what)
	}
	var number, ok = numberOf(items[0])
	if !ok {
		return 0, nil, failure("E_NOT_NUMBER", "%s is %q, which is not a number.", what, truncate(textOf(items[0]), 80))
	}
	if text, isText := plain(items[0]).(Text); isText {
		if trimmed := strings.TrimSpace(string(text)); numberPattern.FindString(trimmed) != trimmed {
			e.report("W_PARTIAL_NUMBER", SeverityWarning, "%s contains additional text. Only the first number was used.", what)
		}
	}
	e.checkPrecision(number, what)
	return number, nil, nil
}

func (e *engine) checkPrecision(number float64, what string) {
	if math.Abs(number) >= 1<<53 {
		e.report("W_NUMBER_PRECISION", SeverityWarning, "%s is beyond the safe integer range. The simulated number may be rounded.", what)
	}
}

func doNumber(e *engine, a Action, f *frame) ([]Value, error) {
	items := e.eval(a.Params["WFNumberActionNumber"], f)
	if len(items) > 0 {
		if text, ok := plain(items[0]).(Text); ok {
			n, valid := e.numberText(text)
			if !valid {
				if numberPattern.MatchString(string(text)) {
					e.report("W_PARTIAL_NUMBER", SeverityWarning, "The value contains additional text. Number needs a complete numeric input.")
				}
				return nil, failure("E_NOT_NUMBER", "Number cannot convert %q to a number.", truncate(string(text), 80))
			}
			e.checkPrecision(n, "The value")
			return []Value{Number(n)}, nil
		}
	}
	var number, device, err = e.number(items, "The value")
	if device != nil || err != nil {
		return device, err
	}
	if raw := a.Params["WFNumberActionNumber"]; math.Abs(number) >= 1<<53 {
		switch n := raw.(type) {
		case int64:
			return []Value{wideInteger(n)}, nil
		case uint64:
			if n <= math.MaxInt64 {
				return []Value{wideInteger(n)}, nil
			}
		}
	}
	return []Value{Number(number)}, nil
}

func doDictionary(e *engine, a Action, f *frame) ([]Value, error) {
	if a.Params["WFItems"] == nil {
		return []Value{newDict()}, nil
	}
	return e.eval(a.Params["WFItems"], f), nil
}

func doList(e *engine, a Action, f *frame) ([]Value, error) {
	var raw, ok = a.Params["WFItems"].([]any)
	if !ok {
		return e.eval(a.Params["WFItems"], f), nil
	}
	var out []Value
	for _, entry := range raw {
		// Unlike a dictionary's text field, List keeps the type of a lone variable.
		var item, _ = entry.(map[string]any)
		var kind, typed = toFloat(item["WFItemType"])
		if attached := loneAttachment(item["WFValue"]); typed && kind == 0 && attached != nil {
			out = append(out, single(e.eval(attached, f)))
			continue
		}
		out = append(out, e.listItem(entry, f)...)
	}
	return out, nil
}

// loneAttachment returns the variable of a value that holds nothing else.
func loneAttachment(raw any) map[string]any {
	var outer, _ = raw.(map[string]any)
	if outer["WFSerializationType"] == "WFTextTokenAttachment" {
		return outer
	}
	var value, _ = outer["Value"].(map[string]any)
	var attachments, _ = value["attachmentsByRange"].(map[string]any)
	if value["string"] != "\uFFFC" || len(attachments) != 1 {
		return nil
	}
	for _, attachment := range attachments {
		return map[string]any{"Value": attachment, "WFSerializationType": "WFTextTokenAttachment"}
	}
	return nil
}

// encodeURL escapes what an address may not contain, as Shortcuts does.
func encodeURL(text string) string {
	var out strings.Builder
	for index := 0; index < len(text); index++ {
		var char = text[index]
		var escaped = char == '%' && index+2 < len(text) && isHex(text[index+1]) && isHex(text[index+2])
		if escaped || char > ' ' && char < 0x7f && !strings.ContainsRune("<>\"{}|\\^`[]%", rune(char)) {
			out.WriteByte(char)
		} else {
			fmt.Fprintf(&out, "%%%02X", char)
		}
	}
	return out.String()
}

func isHex(char byte) bool { return strings.IndexByte("0123456789abcdefABCDEF", char) >= 0 }

func doURL(e *engine, a Action, f *frame) ([]Value, error) {
	var raw = a.Params["WFURLActionURL"]
	var list, isList = raw.([]any)
	if !isList {
		list = []any{raw}
	}
	var out []Value
	for _, item := range list {
		for _, value := range e.evalText(item, f) {
			if device, ok := value.(Unknown); ok {
				out = append(out, Unknown{Type: "url", Preview: device.Preview})
				continue
			}
			var text = textOf(value)
			var parsed, err = url.Parse(text)
			if (err != nil || parsed.Scheme == "") && strings.ContainsAny(text, " \t\n") && !strings.Contains(text, ":") {
				return nil, failure("E_URL", "%q is not an address, so Shortcuts stops here.", truncate(text, 100))
			}
			if err != nil || parsed.Scheme == "" {
				e.report("W_URL", SeverityWarning, "%q is not a complete address; it needs a scheme such as https://.", truncate(text, 100))
			}
			out = append(out, Link(encodeURL(text)))
		}
	}
	return out, nil
}

func doSetVariable(e *engine, a Action, f *frame) ([]Value, error) {
	var items = e.eval(a.Params["WFInput"], f)
	f.vars[a.text("WFVariableName")] = items
	return items, nil
}

func doAppendVariable(e *engine, a Action, f *frame) ([]Value, error) {
	var items = e.eval(a.Params["WFInput"], f)
	var name = a.text("WFVariableName")
	// A fresh slice keeps earlier readers of the variable unchanged.
	f.vars[name] = append(append([]Value{}, f.vars[name]...), items...)
	// This action passes on the whole variable, not only what was added.
	return f.vars[name], nil
}

func doGetVariable(e *engine, a Action, f *frame) ([]Value, error) {
	return e.eval(a.Params["WFVariable"], f), nil
}

func doOutput(e *engine, a Action, f *frame) ([]Value, error) {
	var items []Value
	bare := bareAttachment(a.Params["WFOutput"])
	if bare {
		e.report("W_OUTPUT_DROPPED", SeverityWarning, "Stop and Output returns blank text for a bare WFOutput attachment on macOS 27.3.1. Put the reference inside a WFTextTokenString.")
		items = []Value{Text("")}
	} else {
		items = e.eval(a.Params["WFOutput"], f)
	}
	if raw, ok := a.Params["WFOutput"].(map[string]any); ok && raw["WFSerializationType"] == "WFTextTokenString" {
		var token, _ = raw["Value"].(map[string]any)
		// M3-080: an empty literal token returns zero items. A token
		// referencing a Text action containing "" still passes one item.
		if token["string"] == "" {
			items = nil
		} else if parts, err := tokenParts(token); err == nil && len(parts) > 1 {
			items = e.interpolate(parts, f)
		}
	}
	if f.depth == 0 {
		e.outputList = !bare && f.listInput(a.Params["WFOutput"])
		e.output = append([]Value{}, items...)
	}
	return items, errStop
}

func doRun(e *engine, a Action, f *frame) ([]Value, error) {
	var target, _ = a.Params["WFWorkflow"].(map[string]any)
	var self, _ = target["isSelf"].(bool)
	if !self {
		return e.onDevice(a, f)
	}
	if f.depth >= maxDepth {
		return nil, failure("E_RUN_LIMIT", "The Shortcut called itself %d times without finishing.", maxDepth)
	}
	var inner = &frame{vars: map[string][]Value{}, outputs: map[string][]Value{}, input: e.eval(a.Params["WFInput"], f), depth: f.depth + 1}
	var state, output = e.runNodes(e.program.nodes, inner)
	if state == signalAbort {
		return nil, runError{message: "the call stopped"} // already reported inside
	}
	e.note, e.source = "", sourceSimulated
	return output, nil
}

func doMath(e *engine, a Action, f *frame) ([]Value, error) {
	var first = e.eval(a.Params["WFInput"], f)
	var left, device, err = e.number(first, "The first value")
	if device != nil || err != nil {
		return device, err
	}
	var operation = e.setting(a, "WFMathOperation", "+", f)
	var operandKey = "WFMathOperand"
	if operation == "…" {
		operation = e.setting(a, "WFScientificMathOperation", "Modulus", f)
		operandKey = "WFScientificMathOperand"
	}
	if single, ok := unaryMath[operation]; ok {
		return e.finiteNumber(single(left))
	}
	var second = e.eval(a.Params[operandKey], f)
	var right, rightDevice, rightErr = e.number(second, "The second value")
	if rightDevice != nil || rightErr != nil {
		return rightDevice, rightErr
	}
	switch operation {
	case "+":
		if exact, ok := wideSum(first[0], second[0]); ok {
			e.checkPrecision(float64(exact), "The sum")
			return []Value{exact}, nil
		}
		return e.finiteNumber(left + right)
	case "-":
		return e.finiteNumber(left - right)
	case "×", "*":
		return e.finiteNumber(left * right)
	case "÷", "/":
		if right == 0 {
			return nil, failure("E_DIVIDE_BY_ZERO", "Divides %s by zero.", formatNumber(left))
		}
		return e.finiteNumber(left / right)
	case "Modulus":
		if right == 0 {
			return nil, failure("E_DIVIDE_BY_ZERO", "Divides %s by zero.", formatNumber(left))
		}
		return e.finiteNumber(math.Mod(left, right))
	case "x^y":
		return e.finiteNumber(math.Pow(left, right))
	}
	return unknown("number", "calculation "+operation), nil
}

func (e *engine) finiteNumber(number float64) ([]Value, error) {
	if math.IsNaN(number) || math.IsInf(number, 0) {
		return nil, failure("E_MATH", "This calculation has no finite result.")
	}
	e.checkPrecision(number, "The calculation result")
	return []Value{Number(number)}, nil
}

var unaryMath = map[string]func(float64) float64{
	"x^2": func(x float64) float64 { return x * x }, "x^3": func(x float64) float64 { return x * x * x },
	"e^x": math.Exp, "10^x": func(x float64) float64 { return math.Pow(10, x) },
	"ln(x)": math.Log, "log(x)": math.Log10, "√x": math.Sqrt, "∛x": math.Cbrt,
	"x!":     func(x float64) float64 { return math.Gamma(x + 1) },
	"sin(x)": math.Sin, "cos(x)": math.Cos, "tan(x)": math.Tan, "abs(x)": math.Abs,
}

func doExpression(e *engine, a Action, f *frame) ([]Value, error) {
	var items = e.evalText(a.Params["Input"], f)
	if len(items) == 0 {
		return nil, failure("E_EXPRESSION", "The expression is empty.")
	}
	if hasUnknown(items) {
		return unknown("number", bare(preview(items))), nil
	}
	var number, err = evaluateExpression(textOf(items[0]))
	if err != nil {
		return nil, failure("E_EXPRESSION", "%q cannot be calculated: %v.", truncate(textOf(items[0]), 100), err)
	}
	return e.finiteNumber(number)
}

func doRound(e *engine, a Action, f *frame) ([]Value, error) {
	items := e.eval(a.Params["WFInput"], f)
	var number, device, err = e.number(items, "The value")
	if device != nil || err != nil {
		return device, err
	}
	var places = map[string]float64{"Hundred Thousands": 5, "Ten Thousands": 4, "Thousands": 3, "Hundreds": 2, "Tens": 1,
		"Ones Place": 0, "Tenths": -1, "Hundredths": -2, "Thousandths": -3, "Ten Thousandths": -4, "Hundred Thousandths": -5,
		"Millions": 6, "Millionths": -6}
	var target = e.setting(a, "WFRoundTo", "Ones Place", f)
	var power, known = places[target]
	if !known {
		var custom, customDevice, customErr = e.number(e.eval(a.Params["TenToThePowerOf"], f), "The power of ten")
		if customDevice != nil || customErr != nil {
			return customDevice, customErr
		}
		power = custom
	}
	if power <= 0 {
		if _, ok := items[0].(wideInteger); ok {
			return items[:1], nil
		}
	}
	var unit = math.Pow(10, math.Abs(power))
	var scaled = number * unit
	if power > 0 {
		scaled = number / unit
	}
	if known {
		// Scale the decimal spelling before rounding. 1.005 * 100 in
		// binary falls just below the native half-way point (M1 140).
		scaled, _ = strconv.ParseFloat(strconv.FormatFloat(number, 'f', -1, 64)+"e"+strconv.Itoa(-int(power)), 64)
	}
	switch e.setting(a, "WFRoundMode", "Normal", f) {
	case "Always Round Up":
		scaled = math.Ceil(scaled)
	case "Always Round Down":
		scaled = math.Floor(scaled)
	default:
		scaled = math.Round(scaled)
	}
	if power > 0 {
		return e.finiteNumber(scaled * unit)
	}
	return e.finiteNumber(scaled / unit)
}

func doStatistics(e *engine, a Action, f *frame) ([]Value, error) {
	var key = "Input"
	if a.Params[key] == nil {
		key = "WFInput"
	}
	var items = e.input(a, key, f)
	if hasUnknown(items) {
		return unknown("number", "statistics"), nil
	}
	var numbers []float64
	for _, item := range items {
		var number, ok = numberOf(item)
		if !ok {
			return nil, failure("E_NOT_NUMBER", "The list holds %q, which is not a number.", truncate(textOf(item), 80))
		}
		numbers = append(numbers, number)
	}
	if len(numbers) == 0 {
		return nil, nil
	}
	sort.Float64s(numbers)
	var sum float64
	for _, number := range numbers {
		sum += number
	}
	var mean = sum / float64(len(numbers))
	switch operation := e.setting(a, "WFStatisticsOperation", "Average", f); operation {
	case "Sum":
		return e.finiteNumber(sum)
	case "Average":
		return e.finiteNumber(mean)
	case "Minimum":
		return e.finiteNumber(numbers[0])
	case "Maximum":
		return e.finiteNumber(numbers[len(numbers)-1])
	case "Range":
		return e.finiteNumber(numbers[len(numbers)-1] - numbers[0])
	case "Median":
		var middle = len(numbers) / 2
		if len(numbers)%2 == 0 {
			return e.finiteNumber((numbers[middle-1] + numbers[middle]) / 2)
		}
		return e.finiteNumber(numbers[middle])
	default:
		return unknown("number", operation), nil
	}
}

func doRandom(e *engine, a Action, f *frame) ([]Value, error) {
	var low, high = 0.0, 100.0
	for key, target := range map[string]*float64{"WFRandomNumberMinimum": &low, "WFRandomNumberMaximum": &high} {
		if a.Params[key] == nil {
			continue
		}
		var number, device, err = e.number(e.eval(a.Params[key], f), strings.TrimPrefix(key, "WFRandomNumber"))
		if device != nil || err != nil {
			return device, err
		}
		*target = number
	}
	if low > high {
		return nil, failure("E_RANDOM_RANGE", "The minimum %s is above the maximum %s.", formatNumber(low), formatNumber(high))
	}
	// A repeatable sequence lets an agent compare two runs of the same source.
	e.random = e.random*1664525 + 1013904223
	e.approximate("Random. The debug run uses a repeatable value inside the range.")
	return []Value{Number(low + math.Floor(float64(e.random)/(1<<32)*(high-low+1)))}, nil
}

func doFormatNumber(e *engine, a Action, f *frame) ([]Value, error) {
	var items = e.eval(a.Params["WFNumber"], f)
	var number, device, err = e.number(items, "The value")
	if device != nil || err != nil {
		return device, err
	}
	var places, _, placesErr = e.number(append(e.eval(a.Params["WFNumberFormatDecimalPlaces"], f), Number(2)), "Decimal places")
	if placesErr != nil {
		return nil, placesErr
	}
	e.approximate("Separators follow the device's region.")
	digits := int(math.Max(0, math.Min(places, 20)))
	if number == 0 {
		number = 0 // clear the sign of a negative zero
	}
	var text = fmt.Sprintf("%.*f", digits, number)
	if exact, ok := items[0].(wideInteger); ok {
		text = textOf(exact)
		if digits > 0 {
			text += "." + strings.Repeat("0", digits)
		}
	}
	return []Value{Text(groupThousands(text))}, nil
}

func groupThousands(text string) string {
	var sign string
	if strings.HasPrefix(text, "-") {
		sign, text = "-", text[1:]
	}
	var whole, fraction, dotted = strings.Cut(text, ".")
	var builder strings.Builder
	for index, digit := range whole {
		if index > 0 && (len(whole)-index)%3 == 0 {
			builder.WriteByte(',')
		}
		builder.WriteRune(digit)
	}
	if dotted {
		return sign + builder.String() + "." + fraction
	}
	return sign + builder.String()
}

func doCount(e *engine, a Action, f *frame) ([]Value, error) {
	var key = "Input"
	if a.Params[key] == nil {
		key = "WFInput"
	}
	var items = e.eval(a.Params[key], f)
	var mode = e.setting(a, "WFCountType", "Items", f)
	if hasUnknown(items) {
		return unknown("number", "count of "+bare(preview(items))), nil
	}
	if mode == "Items" {
		return []Value{Number(len(items))}, nil
	}
	var text = joinText(items, "\n")
	switch mode {
	case "Characters":
		return []Value{Number(len([]rune(text)))}, nil
	case "Words":
		return []Value{Number(len(strings.Fields(text)))}, nil
	case "Lines":
		return []Value{Number(len(strings.Split(text, "\n")))}, nil
	}
	return unknown("number", "count of "+mode), nil
}

func doItemFromList(e *engine, a Action, f *frame) ([]Value, error) {
	var items = e.input(a, "WFInput", f)
	if len(items) == 0 {
		return nil, nil
	}
	if len(items) == 1 {
		if device, ok := items[0].(Unknown); ok {
			return []Value{Unknown{Preview: "item of " + device.Preview}}, nil
		}
	}
	var at = func(key string, fallback int) (int, []Value, error) {
		if a.Params[key] == nil {
			return fallback, nil, nil
		}
		var number, device, err = e.number(e.eval(a.Params[key], f), "The position")
		return int(number), device, err
	}
	switch mode := e.setting(a, "WFItemSpecifier", "First Item", f); mode {
	case "First Item":
		return items[:1], nil
	case "Last Item":
		return items[len(items)-1:], nil
	case "Random Item":
		e.random = e.random*1664525 + 1013904223
		e.approximate("Random. The debug run uses a repeatable choice.")
		return []Value{items[int(e.random>>8)%len(items)]}, nil
	case "Item At Index":
		var index, device, err = at("WFItemIndex", 0)
		if device != nil || err != nil {
			return device, err
		}
		if index < 1 || index > len(items) {
			// Seen in Apple's engine, macOS 27.3. The original compiler reads
			// omitted function arguments this way, so those calls stop too.
			return nil, failure("E_LIST_INDEX", "Asks for item %d of a list with %d items. Shortcuts counts from 1 and stops here.", index, len(items))
		}
		return items[index-1 : index], nil
	case "Items in Range":
		var start, startDevice, startErr = at("WFItemRangeStart", 1)
		var end, endDevice, endErr = at("WFItemRangeEnd", len(items))
		if startErr != nil || endErr != nil {
			return nil, failure("E_NOT_NUMBER", "The range is not made of numbers.")
		}
		if startDevice != nil || endDevice != nil {
			return unknown("", "items in a range"), nil
		}
		if start < 1 || end > len(items) || end < start {
			return nil, failure("E_LIST_INDEX", "Asks for items %d to %d of a list with %d items. Shortcuts stops here.", start, end, len(items))
		}
		return items[start-1 : end], nil
	default:
		return unknown("", mode), nil
	}
}

func doAddToList(e *engine, a Action, f *frame) ([]Value, error) {
	var list = append([]Value{}, e.eval(a.Params["WFListVariable"], f)...)
	var item = e.eval(a.Params["WFListItem"], f)
	switch e.setting(a, "WFInsertPosition", "End", f) {
	case "Beginning":
		return append(append([]Value{}, item...), list...), nil
	case "Index":
		var number, device, err = e.number(e.eval(a.Params["WFItemIndex"], f), "The position")
		if device != nil || err != nil {
			return device, err
		}
		var index = int(number)
		if index < 1 || index > len(list)+1 {
			return nil, failure("E_LIST_INDEX", "Inserts at position %d of a list with %d items.", index, len(list))
		}
		return append(append(append([]Value{}, list[:index-1]...), item...), list[index-1:]...), nil
	}
	return append(list, item...), nil
}

func doGetValue(e *engine, a Action, f *frame) ([]Value, error) {
	var items []Value
	if e.program.generated[a.Index] {
		items = e.eval(a.Params["WFInput"], f)
	} else {
		items = e.input(a, "WFInput", f)
	}
	var mode = e.setting(a, "WFGetDictionaryValueType", "Value", f)
	if mode == "Value" {
		var key = e.evalText(a.Params["WFDictionaryKey"], f)
		if hasUnknown(key) {
			return unknown("", "value for "+preview(key)), nil
		}
		if e.program.generated[a.Index] {
			// The dispatcher probes for keys a normal caller never sends.
			for _, item := range items {
				if dict, ok := dictOf(item); ok {
					if value, found := dict.lookup(textOf(single(key))); found {
						return collection(value), nil
					}
				}
			}
			return nil, nil
		}
		// Preserve a field's outer type before dictionaryValue flattens the sequence.
		if len(items) == 1 {
			if dict, ok := dictOf(items[0]); ok {
				field := textOf(single(key))
				value, _ := dict.lookup(field)
				_, f.fieldList = value.(List)
				if field == "value" && dict.scalarPayload {
					f.fieldList = false
				}
			}
		}
		return e.dictionaryValue(items, textOf(single(key)))
	}
	var out []Value
	for _, item := range items {
		if device, ok := item.(Unknown); ok {
			out = append(out, Unknown{Preview: mode + " of " + device.Preview})
			continue
		}
		var dict, ok = dictOf(item)
		if !ok {
			return nil, failure("E_NOT_DICTIONARY", "Asks for %s of a %s, which has no keys.", strings.ToLower(mode), item.kind())
		}
		for _, key := range dict.keys {
			if mode == "All Keys" {
				out = append(out, Text(key))
			} else {
				out = append(out, dict.values[key])
			}
		}
	}
	return out, nil
}

func doSetValue(e *engine, a Action, f *frame) ([]Value, error) {
	var items = e.eval(a.Params["WFDictionary"], f)
	if hasUnknown(items) && len(items) == 1 {
		if _, whole := items[0].(Unknown); whole {
			return unknown("dictionary", "changed dictionary"), nil
		}
	}
	var dict = newDict()
	if len(items) > 0 {
		var ok bool
		if dict, ok = dictOf(items[0]); !ok {
			return nil, failure("E_NOT_DICTIONARY", "Sets a key on a %s, which is not a dictionary.", items[0].kind())
		}
		dict = dict.clone()
	}
	var key = textOf(single(e.evalText(a.Params["WFDictionaryKey"], f)))
	dict.set(key, single(e.eval(a.Params["WFDictionaryValue"], f)))
	return []Value{dict}, nil
}

func doDetectDictionary(e *engine, a Action, f *frame) ([]Value, error) {
	var out []Value
	for _, item := range e.eval(a.Params["WFInput"], f) {
		if device, ok := item.(Unknown); ok {
			out = append(out, Unknown{Type: "dictionary", Preview: device.Preview})
			continue
		}
		if dict, ok := dictOf(item); ok {
			out = append(out, dict)
			continue
		}
		if !e.program.generated[a.Index] {
			e.report("W_NOT_DICTIONARY", SeverityWarning, "Get Dictionary found no dictionary in this %s. The action continues with no item for this input.", item.kind())
		}
	}
	return out, nil
}

func doDetectNumber(e *engine, a Action, f *frame) ([]Value, error) {
	var out []Value
	for _, item := range e.eval(a.Params["WFInput"], f) {
		switch typed := item.(type) {
		case Unknown:
			out = append(out, Unknown{Type: "number", Preview: typed.Preview})
		case Text:
			if n, ok := e.numberText(typed); ok {
				out = append(out, Number(n))
			} else {
				e.report("W_NOT_NUMBER", SeverityWarning, "Get Numbers predicts Boolean false for %q using the macOS 27.3.1 en_US profile.", truncate(string(typed), 80))
				out = append(out, Bool(false))
			}
		default:
			if number, ok := numberOf(item); ok {
				out = append(out, Number(number))
			}
		}
	}
	return out, nil
}

func doDetectText(e *engine, a Action, f *frame) ([]Value, error) {
	var out []Value
	for _, item := range e.eval(a.Params["WFInput"], f) {
		if device, ok := item.(Unknown); ok {
			out = append(out, Unknown{Type: "text", Preview: device.Preview})
		} else {
			out = append(out, Text(textOf(item)))
		}
	}
	return out, nil
}

var linkPattern = regexp.MustCompile(`[a-zA-Z][a-zA-Z0-9+.-]*://[^\s<>"']+`)

func doDetectLinks(e *engine, a Action, f *frame) ([]Value, error) {
	var items = e.eval(a.Params["WFInput"], f)
	if hasUnknown(items) {
		return unknown("url", "links"), nil
	}
	var out []Value
	for _, match := range linkPattern.FindAllString(joinText(items, "\n"), -1) {
		out = append(out, Link(strings.TrimRight(match, ".,;:!?)")))
	}
	return out, nil
}

func (e *engine) date(items []Value, what string) (time.Time, []Value, error) {
	if len(items) == 0 {
		return time.Time{}, nil, failure("E_EMPTY_DATE", "%s is empty, so there is no date to work with.", what)
	}
	if hasUnknown(items) {
		return time.Time{}, unknown("date", bare(preview(items))), nil
	}
	if date, ok := dateOf(items[0], e.zone); ok {
		return date, nil, nil
	}
	// Shortcuts accepts phrases like "tomorrow at 5pm" that only Apple parses.
	e.approximate("Apple's own date reader decides what this text means. Use ISO 8601 to have it checked here.")
	return time.Time{}, unknown("date", textOf(items[0])), nil
}

func doDetectDate(e *engine, a Action, f *frame) ([]Value, error) {
	var items = e.eval(a.Params["WFInput"], f)
	if len(items) == 0 {
		return nil, nil
	}
	var date, device, err = e.date(items, "The value")
	if device != nil || err != nil {
		return device, err
	}
	return []Value{Date{date}}, nil
}

func doItemType(e *engine, a Action, f *frame) ([]Value, error) {
	var items = e.eval(a.Params["WFInput"], f)
	if len(items) == 0 {
		return nil, nil
	}
	var names = map[string]string{"text": "Text", "number": "Number", "boolean": "Boolean", "url": "URL", "date": "Date",
		"dictionary": "Dictionary", "file": "File", "measurement": "Measurement", "list": "List"}
	e.approximate("The type's name follows the device's language.")
	var out []Value
	for _, item := range items {
		switch item.(type) {
		case matchValue:
			out = append(out, Text("Text Match"))
			continue
		case Unknown, File: // Apple names a file's own type
			out = append(out, Unknown{Type: "text", Preview: "type name"})
			continue
		}
		if name := names[item.kind()]; name != "" {
			out = append(out, Text(name))
		} else {
			out = append(out, Unknown{Type: "text", Preview: "type name"})
		}
	}
	return out, nil
}

func (e *engine) separator(a Action, f *frame) string {
	switch mode := e.setting(a, "WFTextSeparator", "New Lines", f); mode {
	case "Spaces":
		return " "
	case "Every Character":
		return ""
	case "Custom":
		return textOf(single(e.evalText(a.Params["WFTextCustomSeparator"], f)))
	default:
		return "\n"
	}
}

func textInput(a Action) string {
	if a.Params["text"] == nil && a.Params["WFInput"] != nil {
		return "WFInput"
	}
	return "text"
}

func doCombine(e *engine, a Action, f *frame) ([]Value, error) {
	var items = e.input(a, textInput(a), f)
	if len(items) == 0 {
		return nil, nil
	}
	var text = joinText(items, e.separator(a, f))
	if hasUnknown(items) {
		return unknown("text", text), nil
	}
	return []Value{Text(text)}, nil
}

func doSplit(e *engine, a Action, f *frame) ([]Value, error) {
	var items = e.input(a, textInput(a), f)
	if hasUnknown(items) {
		return unknown("text", "parts of "+bare(preview(items))), nil
	}
	var separator = e.separator(a, f)
	if separator == "" && a.text("WFTextSeparator") == "Custom" {
		return nil, failure("E_SEPARATOR", "The custom separator is empty.")
	}
	var out []Value
	for _, item := range items {
		if textOf(item) == "" && separator == "\n" {
			continue // Apple finds no lines in an empty text
		}
		for _, part := range strings.Split(textOf(item), separator) {
			out = append(out, Text(part))
		}
	}
	return out, nil
}

// compilePattern returns device=true for ICU features Go's engine lacks, such
// as lookahead, so a valid pattern is never reported as broken.
func (e *engine) compilePattern(pattern string, caseSensitive bool) (*regexp.Regexp, bool, error) {
	var flags = "(?m)"
	if !caseSensitive {
		flags = "(?mi)"
	}
	var compiled, err = regexp.Compile(flags + pattern)
	if err == nil {
		return compiled, false, nil
	}
	for _, feature := range []string{"(?=", "(?!", "(?<", "(?>", "*+", "++", "?+", `\1`, `\2`, `\3`, `\k`, `\h`, `\R`, `\X`, `\Z`, `\G`, "&&", "(?x", "(?#"} {
		if strings.Contains(pattern, feature) {
			e.approximate("This pattern uses a feature the debug run cannot evaluate.")
			return nil, true, nil
		}
	}
	return nil, false, failure("E_PATTERN", "The search pattern is not valid: %s", strings.TrimPrefix(err.Error(), "error parsing regexp: "))
}

func doReplace(e *engine, a Action, f *frame) ([]Value, error) {
	var items = e.input(a, "WFInput", f)
	var find = e.evalText(a.Params["WFReplaceTextFind"], f)
	var replacement = e.evalText(a.Params["WFReplaceTextReplace"], f)
	if hasUnknown(items) || hasUnknown(find) || hasUnknown(replacement) {
		return unknown("text", "changed "+bare(preview(items))), nil
	}
	if len(items) == 0 {
		return nil, nil
	}
	var pattern, target = textOf(single(find)), textOf(single(replacement))
	if pattern == "" {
		e.report("W_EMPTY_FIND", SeverityWarning, "The text to find is empty, so nothing is replaced.")
		return items, nil
	}
	var isPattern = flag(a, "WFReplaceTextRegularExpression", false)
	if isPattern {
		target = goReplacement(target)
	} else {
		pattern, target = regexp.QuoteMeta(pattern), strings.ReplaceAll(target, "$", "$$")
	}
	var compiled, device, err = e.compilePattern(pattern, flag(a, "WFReplaceTextCaseSensitive", true))
	if err != nil {
		return nil, err
	}
	if device {
		return unknown("text", "changed "+preview(items)), nil
	}
	var out []Value
	for _, item := range items {
		out = append(out, Text(compiled.ReplaceAllString(textOf(item), target)))
	}
	return out, nil
}

var groupReference = regexp.MustCompile(`\$(\d)`)

// goReplacement rewrites $1x, which Go would read as a group named "1x".
func goReplacement(text string) string {
	return groupReference.ReplaceAllString(text, "$${$1}")
}

type matchValue struct {
	Text
	groups []string
}

func doMatch(e *engine, a Action, f *frame) ([]Value, error) {
	var items = e.input(a, textInput(a), f)
	var pattern = e.evalText(a.Params["WFMatchTextPattern"], f)
	if hasUnknown(items) || hasUnknown(pattern) {
		return unknown("text", "matches in "+bare(preview(items))), nil
	}
	if len(pattern) == 0 {
		return nil, failure("E_PATTERN", "The search pattern is empty.")
	}
	var compiled, device, err = e.compilePattern(textOf(single(pattern)), flag(a, "WFMatchTextCaseSensitive", true))
	if err != nil {
		return nil, err
	}
	if device {
		return unknown("text", "matches"), nil
	}
	var out []Value
	for _, item := range items {
		for _, match := range compiled.FindAllStringSubmatch(textOf(item), -1) {
			out = append(out, matchValue{Text(match[0]), match[1:]})
		}
	}
	return out, nil
}

func doMatchGroup(e *engine, a Action, f *frame) ([]Value, error) {
	var key = "matches"
	if a.Params[key] == nil {
		key = "WFInput"
	}
	var items = e.input(a, key, f)
	if hasUnknown(items) {
		return unknown("text", "match group"), nil
	}
	var all = e.setting(a, "WFGetGroupType", "Group At Index", f) == "All Groups"
	var index = 1
	if a.Params["WFGroupIndex"] != nil {
		var number, device, err = e.number(e.eval(a.Params["WFGroupIndex"], f), "The group number")
		if device != nil || err != nil {
			return device, err
		}
		index = int(number)
	}
	var out []Value
	for _, item := range items {
		var match, ok = item.(matchValue)
		if !ok {
			return nil, failure("E_NOT_MATCH", "This needs the result of Match Text, but received a %s.", item.kind())
		}
		if all {
			for _, group := range match.groups {
				out = append(out, Text(group))
			}
			continue
		}
		if index < 1 || index > len(match.groups) {
			return nil, failure("E_MATCH_GROUP", "Asks for group %d, but the pattern has %d.", index, len(match.groups))
		}
		out = append(out, Text(match.groups[index-1]))
	}
	return out, nil
}

func doChangeCase(e *engine, a Action, f *frame) ([]Value, error) {
	var mode = e.setting(a, "WFCaseType", "UPPERCASE", f)
	var change func(string) string
	switch mode {
	case "UPPERCASE":
		change = strings.ToUpper
	case "lowercase":
		change = strings.ToLower
	case "Capitalize Every Word":
		change = func(text string) string {
			var start = true
			return strings.Map(func(r rune) rune {
				var out = unicode.ToLower(r)
				if start {
					out = unicode.ToUpper(r)
				}
				start = !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '\''
				return out
			}, text)
		}
	case "cApItAlIzE wItH aLtErNaTiNg cAsE":
		change = func(text string) string {
			var upper = true
			return strings.Map(func(r rune) rune {
				upper = !upper
				if upper {
					return unicode.ToUpper(r)
				}
				return unicode.ToLower(r)
			}, text)
		}
	}
	return e.mapText(a, textInput(a), change, mode, f)
}

func (e *engine) mapText(a Action, key string, change func(string) string, what string, f *frame) ([]Value, error) {
	var out []Value
	for _, item := range e.input(a, key, f) {
		if device, ok := item.(Unknown); ok || change == nil {
			var text = device.Preview
			if !ok {
				text = textOf(item)
			}
			out = append(out, Unknown{Type: "text", Preview: what + " of " + text})
			continue
		}
		out = append(out, Text(change(textOf(item))))
	}
	return out, nil
}

func doTrim(e *engine, a Action, f *frame) ([]Value, error) {
	return e.mapText(a, textInput(a), strings.TrimSpace, "trimmed", f)
}

func doBase64(e *engine, a Action, f *frame) ([]Value, error) {
	var items = e.input(a, "WFInput", f)
	if len(items) == 0 {
		return nil, nil
	}
	if hasUnknown(items) {
		return unknown("text", "Base64 of "+bare(preview(items))), nil
	}
	var out []Value
	for _, item := range items {
		var coded, err = e.base64Of(a, item, f)
		if err != nil {
			return nil, err
		}
		out = append(out, coded)
	}
	return out, nil
}

func (e *engine) base64Of(a Action, item Value, f *frame) (Value, error) {
	var data = []byte(textOf(item))
	if file, ok := item.(File); ok {
		data = file.Data
	}
	if e.setting(a, "WFEncodeMode", "Encode", f) == "Decode" {
		var compact = strings.NewReplacer("\n", "", "\r", "", " ", "").Replace(string(data))
		var decoded, err = base64.StdEncoding.DecodeString(compact)
		if err != nil {
			return nil, failure("E_BASE64", "This is not valid Base64: %s", truncate(string(data), 80))
		}
		return File{Name: "Decoded", Data: decoded}, nil
	}
	var encoded = base64.StdEncoding.EncodeToString(data)
	var width int
	switch e.setting(a, "WFBase64LineBreakMode", "Every 76 Characters", f) {
	case "Every 76 Characters":
		width = 76
	case "Every 64 Characters":
		width = 64
	}
	if width > 0 && len(encoded) > width {
		var lines []string
		for len(encoded) > width {
			lines = append(lines, encoded[:width])
			encoded = encoded[width:]
		}
		encoded = strings.Join(append(lines, encoded), "\r\n")
		e.note = fmt.Sprintf("Contains a line break every %d characters. Set the line break option to None for headers and JSON.", width)
	}
	return Text(encoded), nil
}

func doURLEncode(e *engine, a Action, f *frame) ([]Value, error) {
	if e.setting(a, "WFEncodeMode", "Encode", f) == "Decode" {
		return e.mapText(a, "WFInput", func(text string) string {
			if decoded, err := url.PathUnescape(text); err == nil {
				return decoded
			}
			e.report("W_URL_DECODE", SeverityWarning, "This text is not valid percent-encoding.")
			return text
		}, "decoded", f)
	}
	return e.mapText(a, "WFInput", percentEncode, "encoded", f)
}

func percentEncode(text string) string {
	var builder strings.Builder
	for _, b := range []byte(text) {
		if b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z' || b >= '0' && b <= '9' || strings.IndexByte("-._~", b) >= 0 {
			builder.WriteByte(b)
		} else {
			fmt.Fprintf(&builder, "%%%02X", b)
		}
	}
	return builder.String()
}

func doURLComponent(e *engine, a Action, f *frame) ([]Value, error) {
	var items = e.evalText(a.Params["WFURL"], f)
	if hasUnknown(items) || len(items) == 0 {
		return unknown("text", "part of an address"), nil
	}
	var parsed, err = url.Parse(textOf(items[0]))
	if err != nil {
		return nil, failure("E_URL", "%q is not a valid address.", truncate(textOf(items[0]), 100))
	}
	var password, _ = parsed.User.Password()
	var parts = map[string]string{"Scheme": parsed.Scheme, "Host": parsed.Hostname(), "Port": parsed.Port(), "Path": parsed.Path,
		"Query": parsed.RawQuery, "Fragment": parsed.Fragment, "User": parsed.User.Username(), "Password": password}
	var component = e.setting(a, "WFURLComponent", "Scheme", f)
	var text, known = parts[component]
	if !known {
		return unknown("text", component), nil
	}
	if text == "" {
		return nil, nil
	}
	return []Value{Text(text)}, nil
}

func doHash(e *engine, a Action, f *frame) ([]Value, error) {
	var out []Value
	var mode = e.setting(a, "WFHashType", "MD5", f)
	for _, item := range e.input(a, "WFInput", f) {
		if _, ok := item.(Unknown); ok {
			out = append(out, Unknown{Type: "text", Preview: mode + " hash"})
			continue
		}
		var data = []byte(textOf(item))
		if file, ok := item.(File); ok {
			data = file.Data
		}
		var digest []byte
		switch mode {
		case "MD5":
			var sum = md5.Sum(data)
			digest = sum[:]
		case "SHA1":
			var sum = sha1.Sum(data)
			digest = sum[:]
		case "SHA256":
			var sum = sha256.Sum256(data)
			digest = sum[:]
		case "SHA512":
			var sum = sha512.Sum512(data)
			digest = sum[:]
		default:
			return unknown("text", mode), nil
		}
		out = append(out, Text(hex.EncodeToString(digest)))
	}
	return out, nil
}

func doDate(e *engine, a Action, f *frame) ([]Value, error) {
	switch mode := e.setting(a, "WFDateActionMode", "Current Date", f); mode {
	case "Current Date":
		return []Value{Date{e.now}}, nil
	case "Specified Date":
		var date, device, err = e.date(e.eval(a.Params["WFDateActionDate"], f), "The date")
		if device != nil || err != nil {
			return device, err
		}
		return []Value{Date{date}}, nil
	default:
		return unknown("date", mode), nil
	}
}

func doAdjustDate(e *engine, a Action, f *frame) ([]Value, error) {
	if bareAttachment(a.Params["WFDate"]) {
		e.report("W_DATE_DROPPED", SeverityWarning, "A bare WFDate attachment produced no items on macOS 27.3.1. Use a text token for the date.")
		return nil, nil
	}
	var date, device, err = e.date(e.eval(a.Params["WFDate"], f), "The date")
	if device != nil || err != nil {
		return device, err
	}
	var operation = e.setting(a, "WFAdjustOperation", "Add", f)
	var midnight = time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, date.Location())
	switch operation {
	case "Get Start of Day":
		return []Value{Date{midnight}}, nil
	case "Get Start of Hour":
		return []Value{Date{date.Truncate(time.Hour)}}, nil
	case "Get Start of Minute":
		return []Value{Date{date.Truncate(time.Minute)}}, nil
	case "Get Start of Month":
		return []Value{Date{midnight.AddDate(0, 0, 1-date.Day())}}, nil
	case "Get Start of Year":
		return []Value{Date{time.Date(date.Year(), 1, 1, 0, 0, 0, 0, date.Location())}}, nil
	case "Add", "Subtract":
	default:
		return unknown("date", operation), nil
	}
	var amount = single(e.eval(a.Params["WFDuration"], f))
	var quantity, ok = amount.(Quantity)
	if !ok {
		if hasUnknown([]Value{amount}) {
			return unknown("date", "adjusted date"), nil
		}
		return nil, failure("E_DURATION", "The amount of time to %s is missing.", strings.ToLower(operation))
	}
	var count = quantity.Magnitude
	if operation == "Subtract" {
		count = -count
	}
	var whole = int(count)
	switch strings.TrimSuffix(strings.ToLower(quantity.Unit), "s") {
	case "sec", "second", "":
		date = date.Add(time.Duration(count * float64(time.Second)))
	case "min", "minute":
		date = date.Add(time.Duration(count * float64(time.Minute)))
	case "hr", "hour":
		date = date.Add(time.Duration(count * float64(time.Hour)))
	case "day":
		date = date.AddDate(0, 0, whole)
	case "week", "wk":
		date = date.AddDate(0, 0, 7*whole)
	case "month", "mo":
		date = addMonths(date, whole)
	case "year", "yr":
		date = addMonths(date, 12*whole)
	default:
		return unknown("date", "adjusted by "+quantity.Unit), nil
	}
	return []Value{Date{date}}, nil
}

// addMonths keeps 31 January + 1 month inside February, as calendars do; Go
// would move on to March.
func addMonths(date time.Time, months int) time.Time {
	var target = time.Date(date.Year(), date.Month()+time.Month(months), 1, 0, 0, 0, 0, date.Location())
	var last = target.AddDate(0, 1, -1).Day()
	return time.Date(target.Year(), target.Month(), min(date.Day(), last), date.Hour(), date.Minute(), date.Second(), date.Nanosecond(), date.Location())
}

func doFormatDate(e *engine, a Action, f *frame) ([]Value, error) {
	if bareAttachment(a.Params["WFDate"]) {
		e.report("W_DATE_DROPPED", SeverityWarning, "A bare WFDate attachment produced no items on macOS 27.3.1. Use a text token for the date.")
		return nil, nil
	}
	var date, device, err = e.date(e.eval(a.Params["WFDate"], f), "The date")
	if err != nil {
		return nil, err
	}
	if device != nil {
		return unknown("text", "formatted "+bare(preview(device))), nil
	}
	var options = map[string]any{}
	for key, raw := range a.Params {
		if strings.HasPrefix(key, "WF") && key != "WFDate" {
			options[key] = raw
			if _, nested := raw.(map[string]any); nested {
				options[key] = textOf(single(e.evalText(raw, f)))
			}
		}
	}
	return []Value{e.formatDate(Date{date}, options)}, nil
}

func (e *engine) formatDate(value Value, options map[string]any) Value {
	var date, ok = value.(Date)
	if !ok {
		return Unknown{Type: "text", Preview: "formatted " + bare(textOf(value))}
	}
	var dateStyle, _ = options["WFDateFormatStyle"].(string)
	var timeStyle, hasTime = options["WFTimeFormatStyle"].(string)
	switch dateStyle {
	case "ISO 8601":
		if include, _ := toFloat(options["WFISO8601IncludeTime"]); include != 0 {
			return Text(date.Format("2006-01-02T15:04:05Z07:00"))
		}
		return Text(date.Format("2006-01-02"))
	case "Custom":
		var pattern, _ = options["WFDateFormat"].(string)
		var text, localized = formatPattern(date.Time, pattern)
		if localized {
			e.approximate("Month and day names follow the device's language.")
		}
		return Text(text)
	case "RFC 2822":
		return Text(date.Format("Mon, 02 Jan 2006 15:04:05 -0700"))
	case "Relative", "How Long Ago/Until":
		return Unknown{Type: "text", Preview: "relative date"}
	}
	e.approximate("The exact wording follows the device's region.")
	var datePart = map[string]string{"None": "", "Short": "02/01/2006", "Medium": "2 Jan 2006", "Long": "2 January 2006", "Full": "Monday, 2 January 2006"}
	var layout, known = datePart[dateStyle]
	if !known {
		layout = datePart["Medium"]
	}
	if !hasTime {
		timeStyle = "Short"
	}
	var timePart = map[string]string{"None": "", "Short": "15:04", "Medium": "15:04:05", "Long": "15:04:05 MST", "Full": "15:04:05 MST"}[timeStyle]
	if layout != "" && timePart != "" {
		layout += " at "
	}
	return Text(date.Format(layout + timePart))
}

func formatPattern(date time.Time, pattern string) (string, bool) {
	var builder strings.Builder
	var localized bool
	var runes = []rune(pattern)
	for index := 0; index < len(runes); {
		var symbol = runes[index]
		if symbol == '\'' {
			if index+1 < len(runes) && runes[index+1] == '\'' {
				builder.WriteRune('\'')
				index += 2
				continue
			}
			index++
			for index < len(runes) && runes[index] != '\'' {
				builder.WriteRune(runes[index])
				index++
			}
			index++
			continue
		}
		var end = index
		for end < len(runes) && runes[end] == symbol {
			end++
		}
		var width = end - index
		index = end
		var number = func(value int) { fmt.Fprintf(&builder, "%0*d", width, value) }
		var hour12 = (date.Hour()+11)%12 + 1
		switch symbol {
		case 'y', 'Y', 'u':
			if width == 2 {
				fmt.Fprintf(&builder, "%02d", date.Year()%100)
			} else {
				number(date.Year())
			}
			if symbol == 'Y' {
				var weekYear, _ = date.ISOWeek()
				localized = localized || weekYear != date.Year()
			}
		case 'M', 'L':
			switch {
			case width == 3:
				builder.WriteString(date.Format("Jan"))
				localized = true
			case width >= 4:
				builder.WriteString(date.Format("January"))
				localized = true
			default:
				number(int(date.Month()))
			}
		case 'd':
			number(date.Day())
		case 'D':
			number(date.YearDay())
		case 'H':
			number(date.Hour())
		case 'k':
			number((date.Hour()+23)%24 + 1)
		case 'h':
			number(hour12)
		case 'K':
			number(date.Hour() % 12)
		case 'm':
			number(date.Minute())
		case 's':
			number(date.Second())
		case 'S':
			builder.WriteString((fmt.Sprintf("%09d", date.Nanosecond()) + strings.Repeat("0", width))[:width])
		case 'a':
			builder.WriteString(date.Format("PM"))
			localized = true
		case 'E', 'c', 'e':
			if width >= 4 {
				builder.WriteString(date.Format("Monday"))
			} else {
				builder.WriteString(date.Format("Mon"))
			}
			localized = true
		case 'Z':
			builder.WriteString(date.Format("-0700"))
		case 'X':
			builder.WriteString(date.Format("Z07:00"))
		case 'x':
			builder.WriteString(date.Format("-07:00"))
		case 'z':
			builder.WriteString(date.Format("MST"))
		case 'Q', 'q':
			number((int(date.Month())-1)/3 + 1)
		case 'w':
			var _, week = date.ISOWeek()
			number(week)
			localized = true
		default:
			builder.WriteString(strings.Repeat(string(symbol), width))
		}
	}
	return builder.String(), localized
}

func doTimeBetween(e *engine, a Action, f *frame) ([]Value, error) {
	var start, startDevice, startErr = e.date(e.eval(a.Params["WFTimeUntilFromDate"], f), "The first date")
	var end, endDevice, endErr = e.date(e.eval(a.Params["WFInput"], f), "The second date")
	if startErr != nil {
		return nil, startErr
	}
	if endErr != nil {
		return nil, endErr
	}
	if startDevice != nil || endDevice != nil {
		return unknown("number", "time between dates"), nil
	}
	var seconds = math.Floor(end.Sub(start).Seconds())
	var whole = func(value float64) []Value { return []Value{Number(math.Trunc(value) + 0)} }
	switch unit := e.setting(a, "WFTimeUntilUnit", "Minutes", f); unit {
	case "Seconds":
		return whole(seconds), nil
	case "Minutes":
		return whole(seconds / 60), nil
	case "Hours":
		return whole(seconds / 3600), nil
	case "Days":
		return whole(seconds / 86400), nil
	case "Weeks":
		return whole(seconds / 604800), nil
	default:
		return unknown("text", "time in "+unit), nil
	}
}

func doAsk(e *engine, a Action, f *frame) ([]Value, error) {
	var kind = e.setting(a, "WFInputType", "Text", f)
	var fallback []Value
	for _, key := range sortedKeys(a.Params) {
		if strings.HasPrefix(key, "WFAskActionDefaultAnswer") {
			fallback = e.eval(a.Params[key], f)
		}
	}
	var prompt = textOf(single(e.evalText(a.Params["WFAskActionPrompt"], f)))
	if e.cancel(prompt) {
		e.shown = append(e.shown, "Ask: "+prompt)
		return nil, errStop
	}
	var answer = e.ask(prompt, kind, fallback)
	if hasUnknown(answer) || len(answer) == 0 {
		return answer, nil
	}
	if kind == "Number" {
		var number, ok = numberOf(answer[0])
		if !ok {
			return nil, failure("E_SCENARIO_ANSWER", "The question accepts a number, but the answer is %q.", textOf(answer[0]))
		}
		return []Value{Number(number)}, nil
	}
	if kind == "Text" {
		return []Value{Text(textOf(answer[0]))}, nil
	}
	return answer, nil
}

func doChoose(e *engine, a Action, f *frame) ([]Value, error) {
	var items = e.input(a, "WFInput", f)
	if len(items) == 0 {
		return nil, failure("E_EMPTY_CHOICE", "There is nothing to choose from: the list is empty.")
	}
	if len(items) == 1 {
		if dict, ok := items[0].(*Dict); ok {
			items = nil
			for _, key := range dict.keys {
				items = append(items, dict.values[key])
			}
			if len(items) == 0 {
				return nil, failure("E_EMPTY_CHOICE", "There is nothing to choose from: the dictionary is empty.")
			}
		}
	}
	var prompt = preview(e.evalText(a.Params["WFChooseFromListActionPrompt"], f))
	var titles []string
	for _, item := range items {
		titles = append(titles, truncate(textOf(item), 60))
	}
	e.shown = append(e.shown, truncate("Choose: "+prompt+" ["+strings.Join(titles, " | ")+"]", 400))
	e.source = sourceSample
	for _, key := range []string{prompt, fmt.Sprint(a.Index + 1)} {
		if wanted, ok := e.scenario.Choices[key]; ok {
			for index, item := range items {
				if textOf(item) == wanted {
					if t := e.comparison; t != nil {
						index = t.choose(a.Identifier, len(items), index)
					}
					return items[index : index+1], nil
				}
			}
			return nil, failure("E_SCENARIO_CHOICE", "The scenario chooses %q, which is not in the list.", wanted)
		}
	}
	if t := e.comparison; t != nil {
		i := t.choose(a.Identifier, len(items), 0)
		return items[i : i+1], nil
	}
	e.note = "No choice was given, so the first item was used."
	return items[:1], nil
}

func doSetClipboard(e *engine, a Action, f *frame) ([]Value, error) {
	var items = e.input(a, "WFInput", f)
	e.clipboard = items
	e.effect(a, f)
	return items, nil
}

func doShow(label, key string) handler {
	return func(e *engine, a Action, f *frame) ([]Value, error) {
		var items = e.evalText(a.Params[key], f)
		if len(items) == 0 || textOf(items[0]) == "" {
			e.report("W_EMPTY_VALUE", SeverityWarning, "%s has nothing to display.", label)
		}
		e.shown = append(e.shown, label+": "+preview(items))
		if label == "Alert" && flag(a, "WFAlertActionCancelButtonShown", true) {
			e.note = "The person can cancel here, which ends the Shortcut."
		}
		return items, nil
	}
}

func doQuickLook(e *engine, a Action, f *frame) ([]Value, error) {
	var items = e.input(a, "WFInput", f)
	e.shown = append(e.shown, "Quick Look: "+preview(items))
	return items, nil
}

func doSetName(e *engine, a Action, f *frame) ([]Value, error) {
	var name = textOf(single(e.evalText(a.Params["WFName"], f)))
	var out []Value
	for _, item := range e.input(a, "WFInput", f) {
		switch typed := item.(type) {
		case File:
			out = append(out, File{Name: name, Data: typed.Data})
		case Unknown:
			out = append(out, Unknown{Type: "file", Preview: name})
		default:
			out = append(out, File{Name: name, Data: []byte(textOf(item))})
		}
	}
	return out, nil
}

func (e *engine) storageKey(a Action, f *frame) string {
	return textOf(single(e.evalText(a.Params["WFStoredContentKey"], f)))
}

func doGetStored(e *engine, a Action, f *frame) ([]Value, error) {
	var items, exists = e.stored[e.storageKey(a, f)]
	if !exists {
		e.note = "Nothing is stored under this key yet, as on a first run."
	}
	return items, nil
}

func doSetStored(e *engine, a Action, f *frame) ([]Value, error) {
	var items = e.eval(a.Params["WFInput"], f)
	e.stored[e.storageKey(a, f)] = items
	e.effect(a, f)
	return items, nil
}

func doDeleteStored(e *engine, a Action, f *frame) ([]Value, error) {
	delete(e.stored, e.storageKey(a, f))
	e.effect(a, f)
	return nil, nil
}

func doMeasurement(e *engine, a Action, f *frame) ([]Value, error) {
	return e.eval(a.Params["WFMeasurementUnit"], f), nil
}
