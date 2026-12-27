package shortcutdebug

import (
	"fmt"
	"reflect"
	"slices"
	"strings"
)

// SimulationComparison is a bounded witness for conversion. A limit, failed
// action or mismatched branch never counts as equivalent.
type SimulationComparison struct {
	Equal  bool   `json:"equal"`
	Runs   int    `json:"runs"`
	Reason string `json:"reason,omitempty"`
	Path   []int  `json:"path,omitempty"`
}

type conversionChoice struct {
	kind             string
	options, natural int
}
type conversionEffect struct {
	after      int
	identifier string
	inputs     map[string][]Value
}
type conversionPrompt struct {
	after    int
	kind     string
	fallback []Value
}
type conversionTrace struct {
	prompts []conversionPrompt
	prefix  []int
	choices []conversionChoice
	effects []conversionEffect
}

// Retain types, empty values and full resolved parameters. The human trace
// drops empty inputs and shortens long ones for display.
func (e *engine) recordEffect(action Action, f *frame) {
	t := e.comparison
	effect := conversionEffect{len(e.shown), action.Identifier, map[string][]Value{}}
	for _, key := range sortedKeys(action.Params) {
		switch key {
		case "UUID", "CustomOutputName", "GroupingIdentifier", "WFControlFlowMode":
			continue
		}
		before := len(e.findings)
		effect.inputs[key] = e.peek(action.Params[key], f)
		e.findings = e.findings[:before]
	}
	t.effects = append(t.effects, effect)
}

func (t *conversionTrace) choose(kind string, options, natural int) int {
	i := len(t.choices)
	t.choices = append(t.choices, conversionChoice{kind, options, natural})
	if i < len(t.prefix) && t.prefix[i] < options {
		return t.prefix[i]
	}
	return natural
}

// CompareSimulation replays each branch prefix against both programs.
// Decisions are indexed by visit, so a loop can choose differently on each
// iteration. Record effects before UI deduplication, relative to prompts.
func CompareSimulation(before, after []byte, catalog Catalog, scenarios []Scenario) (result SimulationComparison) {
	var programs [2]*program
	for i, data := range [][]byte{before, after} {
		p, err := loadProgram(data)
		if err != nil || !p.buildTree(func(Finding) {}) {
			result.Reason = "invalid simulated workflow"
			return
		}
		programs[i] = p
	}
	if len(scenarios) == 0 {
		scenarios = []Scenario{{}}
	}
	const maxPaths = 128
	for _, sc := range scenarios {
		if sc.Now == "" {
			sc.Now = "2026-12-27T12:00:00Z"
		}
		queue := [][]int{nil}
		for len(queue) > 0 {
			prefix := queue[0]
			queue = queue[1:]
			result.Path = prefix
			result.Runs++
			var runs [2]*engine
			for i, p := range programs {
				e, err := newEngine(p, catalog, sc, nil)
				if err != nil {
					result.Reason = err.Error()
					return
				}
				e.comparison = &conversionTrace{prefix: prefix}
				e.missingInput = readsInput(p) && len(sc.Input) == 0
				if err = e.run(); err != nil || e.failed != nil || e.stopped != nil {
					result.Reason = "simulation stopped with an error"
					return
				}
				for _, finding := range e.findings {
					if finding.Severity == SeverityError || finding.Code == "W_LOOP_SHORTENED" {
						result.Reason = "incomplete simulation: " + finding.Code
						return
					}
				}
				for _, msg := range e.shown {
					if strings.Contains(msg, "…") {
						result.Reason = "possibly shortened display"
						return
					}
				}
				runs[i] = e
			}
			x, y := runs[0], runs[1]
			switch {
			case x.cancelled != y.cancelled:
				result.Reason = "cancellation differs"
			case !slices.Equal(x.shown, y.shown) || !reflect.DeepEqual(x.comparison.prompts, y.comparison.prompts):
				result.Reason = "prompts or displays differ"
			case !reflect.DeepEqual(x.comparison.effects, y.comparison.effects):
				result.Reason = "effects, their inputs or their order differ"
			case x.outputList != y.outputList || !reflect.DeepEqual(x.output, y.output):
				result.Reason = "typed output differs"
			case !slices.Equal(x.comparison.choices, y.comparison.choices):
				result.Reason = "branch choices differ"
			}
			if result.Reason != "" {
				return
			}
			for j, c := range x.comparison.choices {
				if j < len(prefix) {
					continue
				}
				if result.Runs+len(queue)+c.options-1 > maxPaths || len(prefix) > 512 {
					result.Reason = fmt.Sprintf("branch exploration limit (%d paths)", maxPaths)
					return
				}
				for k := 0; k < c.options; k++ {
					if k != c.natural {
						queue = append(queue, append(slices.Clone(prefix), k))
					}
				}
				prefix = append(prefix, c.natural)
			}
		}
	}
	result.Path = nil
	result.Equal = true
	return
}
