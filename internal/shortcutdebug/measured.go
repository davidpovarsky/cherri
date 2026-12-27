package shortcutdebug

import (
	"math"
	"strconv"
	"strings"
)

func bareAttachment(raw any) bool {
	token, _ := raw.(map[string]any)
	return token["WFSerializationType"] == "WFTextTokenAttachment"
}

// Number and Get Numbers share the en_US whole-value controls in M1
// 209–220. Their failure results differ. Other coercions use numberOf.
func (e *engine) numberText(text Text) (float64, bool) {
	e.approximate("Number parsing follows the device region. This run uses the macOS 27.3.1 en_US profile.")
	value := strings.TrimSpace(string(text))
	if strings.Contains(value, ",") {
		parts := strings.Split(value, ",")
		for _, part := range parts {
			if part == "" {
				return 0, false
			}
		}
		value = strings.Join(parts, "")
	}
	if value == "" || numberPattern.FindString(value) != value {
		return 0, false
	}
	n, err := strconv.ParseFloat(value, 64)
	return n, err == nil
}

// Keep the exact integer where a float64 cannot carry the native Number.
// In M1 132–134, Round and Format Number retained digits lost by Text.
type wideInteger int64

func (wideInteger) kind() string { return "number" }

func exactInteger(v Value) (int64, bool) {
	switch n := v.(type) {
	case wideInteger:
		return int64(n), true
	case Number:
		if math.Abs(float64(n)) < 1<<53 && n == Number(int64(n)) {
			return int64(n), true
		}
	}
	return 0, false
}

func wideSum(x, y Value) (wideInteger, bool) {
	a, ok := exactInteger(x)
	if !ok {
		return 0, false
	}
	b, ok := exactInteger(y)
	if !ok {
		return 0, false
	}
	c := a + b
	if (b > 0 && c < a) || (b < 0 && c > a) {
		return 0, false
	}
	return wideInteger(c), c >= 1<<53 || c <= -(1<<53)
}

// Only text substitution takes this path. Never round the stored producer.
func (e *engine) tokenNumber(n float64) float64 {
	if math.Abs(n) >= 1e15 {
		e.approximate("Large integers in text use the measured macOS 27.3.1 precision.")
		if rounded, err := strconv.ParseFloat(strconv.FormatFloat(n, 'g', 15, 64), 64); err == nil {
			return rounded
		}
	}
	return n
}

func (e *engine) tokenText(v Value) string {
	switch v.(type) {
	case Number, wideInteger:
		n, _ := numberOf(v)
		return formatNumber(e.tokenNumber(n))
	}
	return textOf(v)
}
