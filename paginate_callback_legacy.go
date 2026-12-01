package main

import (
	"fmt"
	"strings"
	"unicode"

	"github.com/electrikmilk/cherri/internal/language/backend"
)

// Inspect without advancing the ordinary call cursor: default pagination must
// keep the same source-order/UUID behavior when no callback is authored.
func legacyPaginateBodyAhead(controlBody bool) bool {
	offset := 0
	for next(offset) == ' ' || next(offset) == '\t' || next(offset) == '\r' {
		offset++
	}
	if next(offset) != '{' {
		return false
	}
	if !controlBody {
		return true
	}
	// In a control header, the next brace can belong to the control itself.
	// Only an explicit callback parameter claims it for optional paginate.
	// Mandatory selectors and ordinary calls keep their original diagnostics.
	offset++
	for next(offset) == ' ' || next(offset) == '\t' || next(offset) == '\r' {
		offset++
	}
	start := offset
	for unicode.IsLetter(next(offset)) || unicode.IsDigit(next(offset)) || next(offset) == '_' {
		offset++
	}
	if offset == start {
		return false
	}
	for next(offset) == ' ' || next(offset) == '\t' || next(offset) == '\r' {
		offset++
	}
	// Let the original callback parser validate any authored annotation.
	if next(offset) == ':' {
		return true
	}
	if next(offset) != 'i' || next(offset+1) != 'n' {
		return false
	}
	boundary := next(offset + 2)
	return !unicode.IsLetter(boundary) && !unicode.IsDigit(boundary) && boundary != '_'
}

func emitLegacyPaginateBlock(block *legacyScopedBlock, reference *WFActionReference) {
	previousTokens, previousAction := tokens, currentAction
	defer func() { tokens, currentAction = previousTokens, previousAction }()
	if block.resultType != Nil || block.pageTarget == "" {
		exit("E_PAGINATE_BODY_VOID: a page callback requires an immutable page and Void body")
	}
	setCurrentAction("paginate", actions["paginate"])
	currentAction.arguments = block.paginateArguments
	params := getActionParameters(block.paginateArguments)
	var resultUUID, resultName string
	if reference != nil {
		resultUUID, resultName = reference.UUID, reference.CustomOutputName
	}
	callback := backend.ScopedPageCallback{
		InputName:   block.pageTarget,
		RepeatDepth: block.repeatDepth,
		EmitAction: func(identifier string, parameters map[string]any) error {
			if !strings.HasPrefix(identifier, "is.workflow.actions.") {
				return fmt.Errorf("E_PAGINATE_NATIVE_ACTION: invalid native helper identifier")
			}
			addStdAction(strings.TrimPrefix(identifier, "is.workflow.actions."), parameters)
			return nil
		},
		Body: func(page backend.Reference) error {
			if page.Kind != backend.RefActionResult || page.ProducerID == "" || page.ProducerName != block.pageTarget {
				return fmt.Errorf("E_PAGINATE_PAGE_REFERENCE: original validated native page is required")
			}
			if uuids == nil {
				uuids = map[string]string{}
			}
			previous, existed := uuids[block.pageTarget]
			uuids[block.pageTarget] = page.ProducerID
			defer func() {
				if existed {
					uuids[block.pageTarget] = previous
				} else {
					delete(uuids, block.pageTarget)
				}
			}()
			for _, step := range block.steps {
				withLegacyScopedEnvironment(step, func() { tokens = step.tokens; generateActions() })
			}
			return nil
		},
	}
	if _, err := buildScopedPaginateMacroActions(params, resultUUID, resultName, &callback); err != nil {
		exit(err.Error())
	}
}
