/*
 * Copyright (c) Cherri
 */

/*

Shortcut Functions

This implementation runs actions within the Shortcut isolated from the
rest of the Shortcut via input to a Run Shortcut action and interception
at the beginning of the Shortcut using a generated header.

By the mechanisms of input and output in a Shortcut and our internal references,
the assignment of a function call is assigned to the output of the Run Shortcut
action with defined input. Thus, any output the function produces using an output
action will be returned to the original call.

*/

package main

import (
	"fmt"
	"maps"
	"reflect"
	"regexp"
	"slices"
	"strings"

	"github.com/electrikmilk/args-parser"
)

var usingFunctions bool

// function contains the collected declaration of a function.
type function struct {
	definition    actionDefinition
	body          string
	nativeOrigins []string
	sourceLine    int
	used          bool
	callCount     int // incremented each call to produce unique _cherri_call variable names
}

// functions is a map of all the functions that have been defined.
var functions map[string]*function

// handleFunctions parses defined functions and checks their usage.
var functionDeclRegex = regexp.MustCompile(`function (.*?)\((.*?)\)`)

func handleFunctions() {
	if !strings.Contains(contents, "function ") || !functionDeclRegex.MatchString(contents) {
		return
	}
	parseFunctions()

	checkFunctionUsage(contents)
	for _, action := range functions {
		if strings.ContainsAny(action.body, "()") {
			checkFunctionUsage(action.body)
		}
	}

	usingFunctions = isUsingFunctions()
	if usingFunctions {
		var functionsHeader = generateFunctionsHeader()
		nativeLegacyPrependLines([]string{functionsHeader}, nativeLegacyGeneratedHeaderOrigins(functionsHeader))
		lines = append([]string{functionsHeader}, lines...)

		resetParse()
	}

	if args.Using("debug") {
		printFunctionsDebug()
		fmt.Println(contents)
	}
}

func parseFunctions() {
	functions = make(map[string]*function)
	for char != -1 {
		switch {
		case commentAhead():
			collectComment()
		case startOfLineTokenAhead(Function):
			advance()
			collectFunctionDefinition()
		}
		advance()
	}

	resetParse()
}

func isUsingFunctions() bool {
	for _, action := range functions {
		if action.used {
			hasShortcutInputVariables = true
			return true
		}
	}
	return false
}

func collectFunctionDefinition() {
	var lineRef = newLineReference()
	var sourceLine = resolveLegacyErrorSourceLine(originalContents)
	var identifier, arguments, outputType = collectActionDefinition('{')

	advanceUntilExpect('{', 3)
	advance()

	startLine := lineIdx
	rawBody := collectObject()
	var body = strings.TrimSpace(rawBody)
	origins := nativeLegacyCaptureBodyOrigins(rawBody, startLine)

	lineRef.replaceLines()

	functions[identifier] = &function{
		definition: actionDefinition{
			parameters: arguments,
			outputType: outputType,
		},
		sourceLine:    sourceLine,
		body:          body,
		nativeOrigins: origins,
	}
}

func checkFunctionUsage(content string) {
	// Preserve ([a-zA-Z0-9]+)\( exactly, including matches inside text and
	// comments, without running the regexp machine over large embedded payloads
	// or allocating a submatch slice for every possible call.
	for offset := 0; offset < len(content); {
		var open = strings.IndexByte(content[offset:], '(')
		if open < 0 {
			return
		}
		open += offset
		var start = open
		for start > offset {
			var character = content[start-1]
			if !(character >= 'a' && character <= 'z' || character >= 'A' && character <= 'Z' || character >= '0' && character <= '9') {
				break
			}
			start--
		}
		if start < open {
			var ref = content[start:open]
			if function, found := functions[ref]; found && !function.used {
				functions[ref].used = true
			}
		}
		offset = open + 1
	}
}

func generateFunctionsHeader() string {
	nativeLegacyBeginGeneratedHeader()
	var functionsHeader strings.Builder
	functionsHeader.WriteString("if ShortcutInput {\n")
	functionsHeader.WriteString("    const _cherri_empty_dictionary = {}\n")
	functionsHeader.WriteString("    const _cherri_dictionary_type_name = typeOf(_cherri_empty_dictionary)\n")
	functionsHeader.WriteString("    const _cherri_inputType = typeOf(ShortcutInput)\n")
	functionsHeader.WriteString("    if _cherri_inputType == _cherri_dictionary_type_name {\n")
	functionsHeader.WriteString("        const _cherri_input = getDictionary(ShortcutInput)\n")
	functionsHeader.WriteString("        const _cherri_identifier = getValue(_cherri_input, \"cherri_functions\")\n")
	functionsHeader.WriteString("        const _cherri_valid = number(_cherri_identifier)\n")
	functionsHeader.WriteString("        if _cherri_valid == true {\n")
	functionsHeader.WriteString("            const _cherri_function = getValue(_cherri_input, \"function\")\n")
	functionsHeader.WriteString("            const _cherri_function_name = \"{_cherri_function}\"\n")
	functionsHeader.WriteString("            const _cherri_function_args = getValue(_cherri_input, \"arguments\")\n")

	generateFunctions(&functionsHeader)

	functionsHeader.WriteString("            output(nil)\n")
	functionsHeader.WriteString("        }\n    }\n}")

	return functionsHeader.String()
}

func generateFunctions(functionsHeader *strings.Builder) {
	var outputActionRegex = regexp.MustCompile(`(?:must)?[o|O]utput(?:OrClipboard)?\((.*?)\)`)
	for _, identifier := range slices.Sorted(maps.Keys(functions)) {
		var function = functions[identifier]
		if !function.used {
			continue
		}

		functionsHeader.WriteString("            if _cherri_function_name == \"")
		functionsHeader.WriteString(identifier)
		functionsHeader.WriteString("\" {\n")

		handleFunctionArguments(functionsHeader, identifier, function)

		for i, line := range strings.Split(function.body, "\n") {
			if i == 0 {
				tabLevel = 4
			} else {
				tabLevel = 3
			}

			nativeLegacyRememberGeneratedBodyLine(functionsHeader.Len(), function.nativeOrigins, i)
			functionsHeader.WriteString(fmt.Sprintf("%s\n", tabbedLine(line)))
		}

		if !outputActionRegex.MatchString(function.body) {
			functionsHeader.WriteString("\noutput(nil)")
		}

		functionsHeader.WriteRune('\n')

		functionsHeader.WriteString("            }\n")
	}
}

func handleFunctionArguments(functionsHeader *strings.Builder, identifier string, function *function) {
	// Shortcuts stops when it is asked for an item that the call did not send, so
	// an argument that may be left out is read only when the call has it.
	var argumentCount = fmt.Sprintf("_cherri_%s_arg_count", identifier)
	if slices.ContainsFunc(function.definition.parameters, canOmitArgument) {
		functionsHeader.WriteString(fmt.Sprintf("                const %s = count(_cherri_function_args)\n", argumentCount))
	}
	for i, param := range function.definition.parameters {
		var idx = i + 1
		var argumentReference = fmt.Sprintf("_cherri_%s_arg_%d_%s", identifier, idx, param.name)

		if canOmitArgument(param) {
			functionsHeader.WriteString(fmt.Sprintf("                @%s: %s\n", param.name, param.validType))
			functionsHeader.WriteString(fmt.Sprintf("                if %s >= %d {\n", argumentCount, idx))
		}
		functionsHeader.WriteString(fmt.Sprintf("                const %s = getListItem(_cherri_function_args, %d)\n", argumentReference, idx))
		if !canOmitArgument(param) {
			functionsHeader.WriteString(fmt.Sprintf("                @%s: %s\n", param.name, param.validType))
		}
		functionsHeader.WriteString("                ")

		switch param.validType {
		case String:
			functionsHeader.WriteString(fmt.Sprintf("@%s = \"{%s}\"\n", param.name, argumentReference))
		case Integer, Float, Bool:
			functionsHeader.WriteString(fmt.Sprintf("@%s = number(%s)\n", param.name, argumentReference))
		case Dict:
			functionsHeader.WriteString(fmt.Sprintf("@%s = getDictionary(%s)\n", param.name, argumentReference))
		case Arr:
			functionsHeader.WriteString(fmt.Sprintf("const %s_array_dictionary = getDictionary(%s)\n", argumentReference, argumentReference))
			functionsHeader.WriteString(fmt.Sprintf("                const %s_array = getValue(%s_array_dictionary,\"array\")\n", argumentReference, argumentReference))
			functionsHeader.WriteString(fmt.Sprintf("                for %s_array_item in %s_array {\n", argumentReference, argumentReference))
			functionsHeader.WriteString(fmt.Sprintf("                    @%s += @%s_array_item\n                }", param.name, argumentReference))
		default:
			functionsHeader.WriteString(fmt.Sprintf("@%s = %s\n", param.name, argumentReference))
		}

		if param.defaultValue != nil {
			var defaultValue = param.defaultValue
			if reflect.TypeOf(param.defaultValue).Kind() == reflect.String {
				defaultValue = fmt.Sprintf("\"%s\"", defaultValue)
			}

			functionsHeader.WriteString(fmt.Sprintf("                if !%s {\n", argumentReference))
			functionsHeader.WriteString(fmt.Sprintf("                   @%s = %v\n", param.name, defaultValue))
			functionsHeader.WriteString("                }\n                } else {\n")
			functionsHeader.WriteString(fmt.Sprintf("                   @%s = %v\n", param.name, defaultValue))
		}
		if canOmitArgument(param) {
			functionsHeader.WriteString("\n                }\n")
		}

		functionsHeader.WriteRune('\n')
	}
}

func canOmitArgument(param parameterDefinition) bool {
	return param.optional || param.defaultValue != nil
}

func makeFunctionRef(identifier *string) any {
	previousAction, previousSaved := currentAction, savedAction
	defer func() { currentAction, savedAction = previousAction, previousSaved }()
	var function = functions[*identifier]
	setCurrentAction(*identifier, &function.definition)

	advance() // '('
	skipWhitespace()
	var arguments = collectArguments()
	currentAction.arguments = arguments
	checkAction()
	if char != ')' {
		parserError("Expected the end of the function arguments")
	}
	advance() // consume this call's ')', never a surrounding call or next line

	function.callCount++
	var variableIdentifier = fmt.Sprintf("_%s_cherri_call_%d", *identifier, function.callCount)
	var functionCall = makeFunctionCall(identifier, &arguments)
	insertReference(variableIdentifier, Dict, functionCall, true)

	var runSelfAction = makeActionValue("runSelf", []actionArgument{
		{
			valueType: Variable,
			value: varValue{
				valueType: Variable,
				value:     variableIdentifier,
			},
		},
	})

	if function.definition.outputType != "" {
		var outputIdentifier = fmt.Sprintf("_%s_cherri_call_%d_output", *identifier, function.callCount)
		insertReference(outputIdentifier, Action, runSelfAction, true)

		return coerceOutputValue(outputIdentifier, function.definition.outputType, runSelfAction)
	}

	return runSelfAction
}

func coerceOutputValue(value any, valueType tokenType, defaultValue any) any {
	switch valueType {
	case String:
		return makeActionValue("text", []actionArgument{
			{
				valueType: String,
				value:     fmt.Sprintf("{%s}", value),
			},
		})
	case Bool, Integer:
		return makeActionValue("number", []actionArgument{
			{
				valueType: Variable,
				value: varValue{
					valueType: Variable,
					value:     value,
				},
			},
		})
	case Dict:
		return makeActionValue("getDictionary", []actionArgument{
			{
				valueType: Variable,
				value: varValue{
					valueType: Variable,
					value:     value,
				},
			},
		})
	default:
		return defaultValue
	}
}

func makeFunctionCall(identifier *string, arguments *[]actionArgument) map[string]any {
	var params = functions[*identifier].definition.parameters
	var argumentValues = make([]any, 0, len(*arguments))
	for i, argument := range *arguments {
		var paramType tokenType
		if i < len(params) {
			paramType = params[i].validType
		}
		argumentValues = append(argumentValues, makeFunctionArgValue(argument, paramType))
	}
	return map[string]any{
		"cherri_functions": 1,
		"function":         *identifier,
		"arguments":        argumentValues,
	}
}

func makeFunctionArgValue(arg actionArgument, paramType tokenType) any {
	switch arg.valueType {
	case Variable:
		var refStr = makeVariableReferenceString(arg.value.(varValue))
		if paramType == Arr {
			// As text, the whole list would arrive as one item.
			return map[string]any{"array": containerReference{arg.value.(varValue), itemTypeArray}}
		}
		if paramType == Dict {
			return containerReference{arg.value.(varValue), itemTypeDict}
		}
		return fmt.Sprintf("{%s}", refStr)
	case Arr:
		return map[string]any{"array": arg.value}
	default:
		return arg.value
	}
}

func printFunctionsDebug() {
	fmt.Println(ansi("### FUNCTIONS ###", bold) + "\n")
	for identifier, function := range functions {
		fmt.Println("identifier:", identifier+"()")
		fmt.Println("used:", function.used)
		fmt.Println("output type:", function.definition.outputType)
		fmt.Println("parameters:")
		fmt.Println(function.definition.parameters)
		fmt.Println("body:")
		fmt.Println(function.body)
		fmt.Println("(end)")
		fmt.Print("\n")
	}
}

// Inspect the parsed dispatcher, not the spelling of calls in body text.
// The generated output(nil) for an empty function is not a typed return.
func checkLegacyFunctionOutputs() {
	if !usingFunctions {
		return
	}
	for i, t := range tokens {
		if t.typeof != Conditional || t.valueType != If {
			continue
		}
		var predicates = t.value.(WFConditions).conditions
		if len(predicates) != 1 || len(predicates[0].arguments) != 2 {
			continue
		}
		var operands = predicates[0].arguments
		var ref, ok = argAsVarValue(operands[0])
		if !ok || ref.value != "_cherri_function_name" {
			continue
		}
		var name, _ = operands[1].value.(string)
		var fn = functions[name]
		if fn == nil || fn.definition.outputType == "" || fn.definition.outputType == Nil {
			continue
		}
		var body = tokens[i+1:]
		var end = slices.IndexFunc(body, func(next token) bool { return next.ident == t.ident && next.valueType == EndClosure })
		if end >= 0 && !legacyPathsCovered(body[:end], "") {
			oldContents, oldLines, oldIncludes, oldLine, oldColumn := contents, lines, includes, lineIdx, lineCharIdx
			if fn.sourceLine > 0 {
				contents = originalContents
				lines = strings.Split(contents, "\n")
				includes = nil
				lineIdx, lineCharIdx = fn.sourceLine-1, 0
			}
			legacyFlowDiagnostic(false, fmt.Sprintf("Function %s promises %s. Use output(value) on every path or remove the return type.", name, fn.definition.outputType))
			contents, lines, includes, lineIdx, lineCharIdx = oldContents, oldLines, oldIncludes, oldLine, oldColumn
		}
	}
}
