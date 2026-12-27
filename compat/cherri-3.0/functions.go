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
	"regexp"
	"slices"
	"strings"

	"github.com/electrikmilk/args-parser"
)

var usingFunctions bool

// function contains the collected declaration of a function.
type function struct {
	definition      actionDefinition
	body            string
	declarationLine int
	bodyLine        int
	headerLine      int
	used            bool
	callCount       int // incremented each call to produce unique _cherri_call variable names
}

// functions is a map of all the functions that have been defined.
var functions map[string]*function

// handleFunctions parses defined functions and checks their usage.
func handleFunctions() {
	typedFunctionEnds = nil
	if !regexp.MustCompile(`function (.*?)\((.*?)\)`).MatchString(contents) {
		return
	}
	parseFunctions()

	checkFunctionUsage(contents)
	for _, action := range functions {
		if strings.ContainsAny(action.body, "()") {
			checkFunctionUsage(action.body)
		}
	}

	resetParse()
	usingFunctions = isUsingFunctions()
	if usingFunctions {
		var functionsHeader = generateFunctionsHeader()
		prependGeneratedLines(functionsHeader)
		resetParse()
		var offset = strings.Count(functionsHeader, "\n") + 1
		for _, f := range functions {
			if !f.used {
				continue
			}
			f.declarationLine += offset
			var count = strings.Count(f.body, "\n") + 1
			copy(lineOrigins[f.headerLine:f.headerLine+count], lineOrigins[offset+f.bodyLine:])
		}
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
		case skipFreeText():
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
	var definition actionDefinition
	var identifier = collectIdentifier()
	checkDuplicateFunctionDeclaration(identifier)
	collectActionSignature(&definition, '{')

	advanceUntilExpect('{', 3)
	advance()

	var bodyLine = lineIdx
	// Keep the authored indentation and blank lines, including the column
	// of a statement written on the same line as the opening brace.
	var body = strings.Repeat(" ", lineCharIdx) + collectObject()

	lineRef.replaceLines()

	functions[identifier] = &function{
		definition:      definition,
		body:            body,
		declarationLine: lineRef.start,
		bodyLine:        bodyLine,
	}
}

// The pre-parser resets the cursor after scanning the main program and
// function bodies. A name in a comment or string does not dispatch a call.
func checkFunctionUsage(content string) {
	chars = []rune(content)
	firstChar()
	for char != -1 {
		switch {
		case skipFreeText():
		case isIdentifierChar(char):
			var name = collectIdentifier()
			if f := functions[name]; char == '(' && f != nil {
				f.used = true
			}
		default:
			advance()
		}
	}
}

func generateFunctionsHeader() string {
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

// The closing brace of each generated dispatch branch delimits its parsed body.
var typedFunctionEnds map[int]*function

func generateFunctions(functionsHeader *strings.Builder) {
	typedFunctionEnds = make(map[int]*function)

	for _, identifier := range slices.Sorted(maps.Keys(functions)) {
		var function = functions[identifier]
		if !function.used {
			continue
		}

		functionsHeader.WriteString("            if _cherri_function_name == \"")
		functionsHeader.WriteString(identifier)
		functionsHeader.WriteString("\" {\n")

		handleFunctionArguments(functionsHeader, identifier, function)

		function.headerLine = strings.Count(functionsHeader.String(), "\n")
		functionsHeader.WriteString(function.body)
		functionsHeader.WriteRune('\n')
		// All dispatch branches share the empty fallback after the last
		// branch. Check the authored exits before reaching that fallback.
		if function.definition.outputType != "" && function.definition.outputType != Nil {
			typedFunctionEnds[strings.Count(functionsHeader.String(), "\n")] = function
		}
		functionsHeader.WriteString("            }\n")
	}
}

func handleFunctionArguments(functionsHeader *strings.Builder, identifier string, function *function) {
	// Shortcuts stops when it is asked for an item that the call did not send, so
	// an argument that may be left out is read only when the call has it.
	var argumentCount = fmt.Sprintf("_cherri_%s_arg_count", identifier)
	if slices.ContainsFunc(function.definition.parameters, canOmitArgument) {
		fmt.Fprintf(functionsHeader, "                const %s = count(_cherri_function_args)\n", argumentCount)
	}
	for i, param := range function.definition.parameters {
		var idx = i + 1
		var argumentReference = fmt.Sprintf("_cherri_%s_arg_%d_%s", identifier, idx, param.name)

		if canOmitArgument(param) {
			fmt.Fprintf(functionsHeader, "                @%s: %s\n", param.name, param.validType)
			fmt.Fprintf(functionsHeader, "                if %s >= %d {\n", argumentCount, idx)
		}
		fmt.Fprintf(functionsHeader, "                const %s = getListItem(_cherri_function_args, %d)\n", argumentReference, idx)
		if !canOmitArgument(param) {
			fmt.Fprintf(functionsHeader, "                @%s: %s\n", param.name, param.validType)
		}
		functionsHeader.WriteString("                ")

		switch param.validType {
		case String:
			fmt.Fprintf(functionsHeader, "@%s = \"{%s}\"\n", param.name, argumentReference)
		case Integer, Float, Bool:
			fmt.Fprintf(functionsHeader, "@%s = number(%s)\n", param.name, argumentReference)
		case Dict:
			fmt.Fprintf(functionsHeader, "@%s = getDictionary(%s)\n", param.name, argumentReference)
		case Arr:
			fmt.Fprintf(functionsHeader, "const %s_array_dictionary = getDictionary(%s)\n", argumentReference, argumentReference)
			fmt.Fprintf(functionsHeader, "                const %s_array = getValue(%s_array_dictionary,\"array\")\n", argumentReference, argumentReference)
			fmt.Fprintf(functionsHeader, "                for %s_array_item in %s_array {\n", argumentReference, argumentReference)
			fmt.Fprintf(functionsHeader, "                    @%s += %s_array_item\n                }", param.name, argumentReference)
		default:
			fmt.Fprintf(functionsHeader, "@%s = %s\n", param.name, argumentReference)
		}

		if param.defaultValue != nil {
			var defaultValue = param.defaultValue
			if stringValue, isString := param.defaultValue.(string); isString {
				defaultValue = fmt.Sprintf("\"%s\"", stringValue)
			}

			fmt.Fprintf(functionsHeader, "                if !%s {\n", argumentReference)
			fmt.Fprintf(functionsHeader, "                   @%s = %v\n", param.name, defaultValue)
			functionsHeader.WriteString("                }\n                } else {\n")
			fmt.Fprintf(functionsHeader, "                   @%s = %v\n", param.name, defaultValue)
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

func makeFunctionRef(identifier *string) action {
	var function = functions[*identifier]
	setCurrentAction(*identifier, &function.definition)

	var arguments []actionArgument
	var paramsSize = len(function.definition.parameters)
	if paramsSize != 0 {
		advance()
		arguments = collectArguments()
		currentAction.arguments = arguments

		checkAction()
	}

	function.callCount++
	var variableIdentifier = fmt.Sprintf("_%s_cherri_call_%d", *identifier, function.callCount)
	var functionCall = makeFunctionCall(identifier, &arguments)
	insertReference(variableIdentifier, Dict, functionCall, true)

	// Advance past the end of the call. A call with no parameters collects no arguments, so both
	// parentheses are still ahead.
	if paramsSize == 0 {
		advanceTimes(2)
	} else {
		advance()
	}

	var runSelfAction = makeActionValue("runSelf", []actionArgument{
		{
			valueType: Variable,
			value: varValue{
				valueType: Variable,
				value:     variableIdentifier,
			},
		},
	})

	var output = runSelfAction
	if function.definition.outputType != "" {
		var outputIdentifier = fmt.Sprintf("_%s_cherri_call_%d_output", *identifier, function.callCount)
		insertReference(outputIdentifier, Action, runSelfAction, true)

		output = coerceOutputValue(outputIdentifier, function.definition.outputType, runSelfAction)
	}

	output.function = *identifier
	return output
}

func coerceOutputValue(value any, valueType tokenType, defaultValue action) action {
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

// functionArgReference is a variable passed to a function. Its value is built when the call
// dictionary is generated, because output UUIDs are not assigned while the call is parsed.
type functionArgReference varValue

func makeFunctionArgValue(arg actionArgument, paramType tokenType) any {
	switch arg.valueType {
	case Variable:
		var reference = functionArgReference(arg.value.(varValue))
		if paramType == Arr {
			// As text, the whole list would arrive as one item.
			return map[string]any{"array": containerReference{varValue(reference), itemTypeArray}}
		}
		if paramType == Dict {
			return containerReference{arg.value.(varValue), itemTypeDict}
		}
		return reference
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

func functionOutputLine() bool {
	if !usingFunctions {
		return false
	}
	if lineIdx < len(lineOrigins) && lineOrigins[lineIdx].line == 0 {
		return true
	}
	for end, f := range typedFunctionEnds {
		if lineIdx >= f.headerLine && lineIdx < end {
			return true
		}
	}
	return false
}
