package syntax

import (
	"strconv"
	"strings"
)

// LoopScope counts native loops, including private pagination frames. Only
// authored loops expose globals, and ordinary lexical names take precedence.
type LoopScope []LoopKind
type LoopKind uint8

const (
	CountLoop LoopKind = iota
	EachLoop
	PageLoop
	SelectorLoop
)

func (loops LoopScope) Enter(kind LoopKind) LoopScope {
	if kind == SelectorLoop {
		return append(loops, PageLoop, SelectorLoop)
	}
	return append(loops, kind)
}

func loopName(base, separator string, depth int) string {
	if depth == 1 {
		return base
	}
	return base + separator + strconv.Itoa(depth)
}

func (loops LoopScope) Index() string { return loopName("RepeatIndex", "", len(loops)) }
func (loops LoopScope) Item() string  { return loopName("RepeatItem", "", len(loops)) }

func ParseLoopGlobal(name string) (item bool, depth int, ok bool) {
	suffix, index := strings.CutPrefix(name, "RepeatIndex")
	if !index {
		suffix, item = strings.CutPrefix(name, "RepeatItem")
		if !item {
			return false, 0, false
		}
	}
	if suffix == "" {
		return item, 1, true
	}
	depth, err := strconv.Atoi(suffix)
	return item, depth, err == nil && depth >= 2 && strconv.Itoa(depth) == suffix
}

func (loops LoopScope) NativeName(name string) (string, bool) {
	item, depth, ok := ParseLoopGlobal(name)
	if !ok || depth > len(loops) {
		return "", false
	}
	kind := loops[depth-1]
	if item && kind == EachLoop {
		return loopName("Repeat Item", " ", depth), true
	}
	if !item && (kind == EachLoop || kind == CountLoop) {
		return loopName("Repeat Index", " ", depth), true
	}
	return "", false
}
