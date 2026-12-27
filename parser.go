/*
 * Copyright (c) Cherri
 */

package main

import (
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/electrikmilk/args-parser"
	"github.com/electrikmilk/cherri/internal/language/source"
)

var idx int
var lines []string
var chars []rune
var char rune

var lineIdx int
var lineCharIdx int

type controlFlowGroup struct {
	identifier string
	groupType  tokenType
	uuid       string
	// The operand is evaluated before this loop becomes a native parent.
	pendingLoopHeader bool
	hasElse           bool
}

var controlFlowGroups map[int]controlFlowGroup
var groupingIdx int

var isFirstCommentAction = true

// resetParse will take the current lines and merge them together to create new contents,
// then reset the chars and lines, then reset the parser cursor position.
// This is usually done when something modifies the contents of the file like functions or includes.
func resetParse() {
	legacyPreviewResetLines()
	nativeLegacyNormalizeLines()
	contents = strings.ReplaceAll(strings.Join(lines, "\n"), "\r\n", "\n")
	contents = strings.ReplaceAll(contents, "\r", "\n")
	chars = []rune(contents)
	lines = strings.Split(contents, "\n")
	firstChar()
	tokens = []token{}
}

type lineReference struct {
	start int
}

// Creates a lineReference with the current lineIdx.
func newLineReference() lineReference {
	return lineReference{start: lineIdx}
}

// replaceLines replaces lines starting at startLine to prevent something from being parsed twice.
func (lineRef *lineReference) replaceLines() {
	for i := lineRef.start; i <= lineIdx; i++ {
		legacyPreviewInvalidateLine(i)
		lines[i] = ""
	}
}

func initParse() {
	configureGeneratedUUIDs(args.Using("derive-uuids"), func() string { return workflowName })
	if args.Using("debug") {
		fmt.Printf("Parsing %s...\n", filename)
	}
	variables = make(map[string]varValue)
	legacyDeclarations = make(map[string]bool)
	legacyLiteralUntil = make(map[string]int)
	questions = make(map[string]*question)
	controlFlowGroups = make(map[int]controlFlowGroup)
	definitions = make(map[string]any)
	contents = strings.ReplaceAll(contents, "\r\n", "\n")
	contents = strings.ReplaceAll(contents, "\r", "\n")
	originalContents = contents
	chars = []rune(contents)
	lines = strings.Split(contents, "\n")
	nativeLegacyInitializeLines()
	legacyPreviewInitializeLines()
	idx = -1
	advance()

	preParse()

	if args.Using("action") {
		handleActionSearch()
		os.Exit(0)
	}

	for char != -1 {
		parse()
	}
	checkLegacyFunctionOutputs()
	if args.Using("debug") {
		printParsingDebug()
	}

	contents = ""
	originalContents = ""
	char = -1
	idx = -1
	lineIdx = 0
	lineCharIdx = -1
	actionIndex = 0
	chars = []rune{}
	lines = []string{}
	controlFlowGroups = map[int]controlFlowGroup{}
	groupingIdx = 0
	includes = []include{}

	if args.Using("debug") {
		fmt.Println(ansi("Done.", green) + "\n")
	}
}

func markBuiltins() {
	for _, action := range actions {
		action.builtin = true
	}
}

func preParse() {
	defineRawAction()
	markBuiltins()

	// Native document compilation has no authority to inspect/install a package
	// from the host process cwd. Explicit includes use the selected workspace.
	if pkg, found := loadPackageForLegacyEntry(); found {
		currentPkg = pkg
		if args.Using("debug") {
			fmt.Println("current package:", currentPkg)
		}
		installPackages(currentPkg.Packages, false)
		includePackages()
	}

	includeBasicStandardActions()
	handleIncludes()

	handleImports()
	handleCopyPastes()
	handleActionDefinitions()
	handleFunctions()

	writeProcessed()
}

func writeProcessed() {
	if !args.Using("debug") {
		return
	}

	var path = fmt.Sprintf("%s%s_processed.cherri", relativePath, workflowName)
	fmt.Printf("Writing processed version to %s...", path)

	var writeErr = os.WriteFile(path, []byte(contents), 0600)
	handle(writeErr)

	fmt.Println(ansi("Done.", green))
}

func printParsingDebug() {
	fmt.Println(ansi("### PARSING ###", bold) + "\n")

	lineReport("Current Line")

	fmt.Println(ansi("## TOKENS ##", bold))
	printTokens(tokens)
	fmt.Print("\n")

	printAutomationsDebug()

	fmt.Println(ansi("## DEFINITIONS ##", bold))
	fmt.Println("Name: " + workflowName)
	fmt.Println("Color:", iconColor)
	fmt.Printf("Glyph: %d\n", iconGlyph)
	fmt.Printf("Inputs: %v\n", inputs)
	fmt.Printf("Outputs: %v\n", outputs)
	fmt.Printf("Workflows: %v\n", definedWorkflowTypes)
	fmt.Printf("Quick Actions: %v\n", definedQuickActions)
	fmt.Printf("No Input: %v\n", noInput)
	if def, found := definitions["mac"]; found {
		fmt.Printf("macOS Only: %v\n", def)
	} else {
		fmt.Println("macOS Only: false")
	}
	fmt.Printf("Client Version: %s\n", clientVersion)
	fmt.Printf("iOS Version: %.1f\n", iosVersion)
	fmt.Print("\n")

	fmt.Println(ansi("## ENUMERATIONS ##", bold))
	fmt.Println(enumerations)
	fmt.Print("\n")

	fmt.Println(ansi("## REFERENCES ##", bold))
	fmt.Println(references)
	fmt.Print("\n")

	fmt.Println(ansi("## VARIABLES ##", bold))
	printVariables()
	fmt.Print("\n")

	fmt.Println(ansi("## MENUS ##", bold))
	fmt.Println(menus)
	fmt.Print("\n")

	fmt.Println(ansi("## IMPORT QUESTIONS ##", bold))
	fmt.Println(questions)
	fmt.Print("\n")
}

func parse() {
	switch {
	case char == ' ' || char == '\t' || char == '\n':
		advance()
	case commentAhead():
		collectComment()
	case startOfLineTokenAhead(Question):
		collectQuestion()
	case startOfLineTokenAhead(Definition):
		advance()
		collectDefinition()
	case startOfLineTokenAhead(Trigger):
		advance()
		collectTrigger()
	case startOfLineTokenAhead(WorkflowHeader):
		advance()
		collectWorkflowHeaderDirective()
	case startOfLineTokenAhead(Declare):
		advance()
		collectDeclareDirective()
	case startOfLineTokenAhead(Reference):
		advance()
		collectEncodedReference()
	case isChar('@'):
		collectVariable(false)
	case tokenAhead(Constant):
		advance()
		collectVariable(true)
	case tokenAhead(Repeat):
		collectRepeat("")
	case tokenAhead(RepeatWithEach):
		collectRepeatEach("")
	case tokenAhead(Menu):
		collectMenu("")
	case tokenAhead(Item):
		collectMenuItem()
	case tokenAhead(If):
		collectConditionals("")
	case tokenAhead(RightBrace):
		collectEndStatement()
	case strings.Contains(lookAheadUntil(' '), "("):
		collectActionCall()
	default:
		parserError(fmt.Sprintf("Illegal character '%s'", string(char)))
	}
}

// reachable checks if the last token was a "stopper" and throws a warning if so,
// should only be run when we are about to parse a new statement.
func reachable() {
	var lastToken = getLastAddedToken()
	if lastToken.valueType != Action {
		return
	}
	var lastActionIdentifier = lastToken.value.(action).ident
	var stoppers = []string{"stop", "output", "mustOutput", "outputOrClipboard"}
	if slices.Contains(stoppers, lastActionIdentifier) {
		parserWarning(fmt.Sprintf("Dead actions: Statement appears to be unreachable or does not loop as %s() was called outside of conditional.", lastActionIdentifier))
	}
}

// getLastAddedToken returns the last token added.
func getLastAddedToken() token {
	if len(tokens) == 0 {
		return token{}
	}

	return tokens[len(tokens)-1]
}

func collectUntilIgnoreStrings(ch rune) string {
	var collected strings.Builder
	var insideString = false
	for char != -1 {
		if char == ch && !insideString {
			break
		}
		if char == '"' {
			if insideString {
				insideString = prev(1) == '\\'
			} else {
				insideString = true
			}
		}
		collected.WriteRune(char)
		advance()
	}

	return strings.Trim(collected.String(), " ")
}

// collectUntil advances ahead until the current character is `ch`,
// This should be used in cases where we are unsure how many characters
// will occur before we reach this character.
func collectUntil(ch rune) string {
	var collected strings.Builder
	for char != ch && char != -1 {
		collected.WriteRune(char)
		advance()
	}

	return strings.Trim(collected.String(), " ")
}

// lookAheadUntil does a pseudo string collection stopping when we reach `until` and returning the collected string.
func lookAheadUntil(until rune) string {
	var ahead strings.Builder
	var nextIdx = idx
	var nextChar rune
	for nextChar != until {
		if len(chars) <= nextIdx {
			break
		}

		nextChar = chars[nextIdx]
		ahead.WriteRune(chars[nextIdx])
		nextIdx++
	}

	return strings.Trim(ahead.String(), " \t\n")
}

func collectVariableValue(constant bool, valueType *tokenType, value *any) {
	collectValue(valueType, value, '\n')
	if *valueType == Question {
		parserError(fmt.Sprintf("Illegal reference to import question '%s'. Shortcuts does not support import questions as variable values.", *value))
	}

	if constant && *valueType == Nil {
		parserError("A constant needs a value. Use @name = nil to clear a variable, or assign the fallback value directly.")
	}
	if constant && *valueType == Arr {
		parserError("Type array values cannot be constants. Use @name = [...] or const name = list(...).")
	}

	var aheadOfValue = lookAheadUntil('\n')
	if strings.Contains(aheadOfValue, "//") || strings.Contains(aheadOfValue, "/*") {
		return
	}
	if containsExpressionTokens(aheadOfValue) {
		collectExpression(valueType, value)
		return
	}
}

func collectExpression(valueType *tokenType, value *any) {
	if !slices.Contains([]tokenType{Integer, Float, Variable}, *valueType) {
		parserError(fmt.Sprintf("Value of type '%s' not allowed in expression", *valueType))
	}
	if *valueType == Variable {
		var valueRef = *value
		*value = fmt.Sprintf("{%s}", makeVariableReferenceString(valueRef.(varValue)))
	} else {
		*value = fmt.Sprintf("%v", *value)
	}
	*valueType = Expression

	for char != -1 && char != '\n' {
		collectExpressionValue(value)
	}
}

var legacyZeroOperand = regexp.MustCompile(`^[+-]?(?:0+(?:\.0*)?|\.0+)`)

func collectExpressionValue(value *any) {
	switch char {
	case ' ', '+', '-', '*', '/', '%', '(', ')':
		if char == '/' && legacyZeroExpression(lookAheadUntil('\n')[1:], false) {
			legacyFlowDiagnostic(true, "Division by zero. Use a nonzero divisor or guard the calculation with if.")
		}
		*value = fmt.Sprintf("%s%c", *value, char)
		advance()
		return
	}

	if intChar(char) {
		var intValueType tokenType
		var intValue any
		collectIntegerValue(&intValueType, &intValue)

		*value = fmt.Sprintf("%s%v", *value, intValue)
		return
	}

	var until = ' '
	var refType tokenType
	var refValue any
	var varRef = false
	if char == '@' {
		advance()
		varRef = true
	}
	collectReference(&refType, &refValue, &until, varRef)
	*value = fmt.Sprintf("%s{%s}", *value, makeVariableReferenceString(refValue.(varValue)))
}

func collectValue(valueType *tokenType, value *any, until rune) {
	var ahead = lookAheadUntil(until)
	if ahead == "" {
		parserError("Value expected")
	}
	switch {
	case intChar(char) || (char == '-' && ((next(1) >= '0' && next(1) <= '9') || next(1) == '.')):
		*valueType = Integer
		if strings.Contains(ahead, ".") {
			*valueType = Float
		}
		collectIntegerValue(valueType, value)
	case char == '"':
		collectStringValue(valueType, value)
	case char == '\'':
		advance()
		*valueType = RawString
		*value = collectRawString()
	case char == '[':
		advance()
		*valueType = Arr
		*value = collectArray()
	case char == '{':
		advance()
		*valueType = Dict
		*value = collectDictionary()
	case char == '(':
		*valueType = Integer
		*value = ""
		collectExpression(valueType, value)
	case char == '@':
		advance()
		collectReference(valueType, value, &until, true)
	case tokenAhead(Color):
		*valueType = Color
		collectColorValue(value)
	case tokenAhead(Quantity):
		*valueType = Quantity
		collectQtyValue(value)
	case tokenAhead(RawPlist):
		*valueType = Dict
		collectRawPlistValue(value)
	case tokenAhead(RawRef):
		*valueType = Variable
		collectRawRefValue(value)
	case tokenAhead(True):
		*valueType = Bool
		*value = true
	case tokenAhead(False):
		*valueType = Bool
		*value = false
	case tokenAhead(Nil):
		*valueType = Nil
		advanceUntil(until)
	case isActionCallAhead(ahead):
		collectActionValue(valueType, value, until)
	default:
		collectReference(valueType, value, &until, false)
	}
}

func isActionCallAhead(ahead string) bool {
	parenIdx := strings.Index(ahead, "(")
	if parenIdx == -1 {
		return false
	}
	beforeParen := strings.TrimSpace(ahead[:parenIdx])
	if beforeParen == "" {
		return false
	}
	for _, r := range beforeParen {
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '_' {
			return false
		}
	}
	return true
}

func collectColorValue(value *any) {
	advance()
	saveCurrentAction()

	currentAction.identifier = "color"
	currentAction.definition = actionDefinition{parameters: []parameterDefinition{
		{
			name:         "red",
			validType:    Float,
			defaultValue: 0.0,
			literal:      true,
		},
		{
			name:         "green",
			validType:    Float,
			defaultValue: 0.0,
			literal:      true,
		},
		{
			name:         "blue",
			validType:    Float,
			defaultValue: 0.0,
			literal:      true,
		},
		{
			name:         "alpha",
			validType:    Float,
			defaultValue: 1.0,
			literal:      true,
		},
	}}

	*value = collectValueConstructorArguments()

	if char == ')' {
		advance()
	}

	restoreCurrentAction()
}

func collectQtyValue(value *any) {
	advance()
	saveCurrentAction()

	currentAction.identifier = "qty"
	currentAction.definition = actionDefinition{parameters: []parameterDefinition{
		{
			name:      "value",
			validType: Integer,
		},
		{
			name:      "unit",
			validType: String,
			literal:   true,
		},
	}}

	*value = collectValueConstructorArguments()

	if char == ')' {
		advance()
	}

	restoreCurrentAction()
}

func collectStringValue(valueType *tokenType, value *any) {
	advance()
	*valueType = String
	*value = collectString()

	var stringValue = fmt.Sprintf("%s", *value)
	if strings.ContainsAny(stringValue, "{}") {
		checkInlineVars(&stringValue)
	}
}

func collectActionValue(valueType *tokenType, value *any, until rune) {
	*valueType = Action
	callStart := idx
	var identifier = collectIdentifier()

	if _, found := functions[identifier]; found {
		*value = makeFunctionRef(&identifier)
		return
	}

	*value = collectAction(&identifier, until, callStart)
}

const legacyInlineIdentifier = `[\p{L}_][\p{L}\p{Nd}_]*`
const legacyInlineSuffix = `(?:\['(.*?)'])?(?:\.(.*?))?}`

var checkInlineVarRegex = regexp.MustCompile(`\{(@?` + legacyInlineIdentifier + `)` + legacyInlineSuffix)

// Unbound non-ASCII braces were literal text before Unicode references.
// A known name is required before giving that text interpolation semantics.
func legacyLiteralBraces(name string) bool {
	if len(name) == utf8.RuneCountInString(name) {
		return false
	}
	name = strings.TrimPrefix(name, "@")
	_, bound := variables[name]
	return !bound && uuids[name] == "" && !importedSymbolIsVariable[name]
}

func checkInlineVars(value *string) {
	var matches = checkInlineVarRegex.FindAllStringSubmatch(*value, -1)
	if matches == nil {
		return
	}

	for _, match := range matches {
		if len(match) < 2 {
			continue
		}
		var identifier = match[1]
		if legacyLiteralBraces(identifier) {
			rememberLegacyLiteral(identifier)
			continue
		}
		checkLegacyDeclaredRead(strings.TrimPrefix(identifier, "@"))

		if startsWith(Ask, identifier) {
			identifier = Ask
		}

		if startsWith("@", identifier) {
			identifier = strings.TrimPrefix(identifier, "@")
			if !validVariableReference(&identifier) {
				parserError(fmt.Sprintf("Undefined inline variable reference '%s'", identifier))
			}
			continue
		}

		if !validReference(identifier) {
			parserError(fmt.Sprintf("Undefined inline reference '%s'", identifier))
		}
	}
}

func collectReference(valueType *tokenType, value *any, until *rune, variable bool) {
	var reference = collectIdentifier()
	var getAs string
	var coerce string
	var coerceFirst bool
	var prompt string
	var constant bool

	if !variable {
		if q, found := questions[reference]; found {
			if q.used {
				parserError(fmt.Sprintf("Multiple uses of import question '%s'. Import questions can only be used once in an action argument.", reference))
			}

			*valueType = Question
			*value = reference
			q.used = true
			return
		}

		if _, found := references[reference]; found {
			*valueType = Reference
			*value = reference
			return
		}

		if !validActionReference(&reference) && !validGlobalReference(&reference) {
			parserError(fmt.Sprintf("Undefined reference '%s'", reference))
		}

		if v, found := variables[reference]; found {
			constant = v.constant
		}

		if reference == "Ask" && char == ':' {
			advance()
			skipWhitespace()
			if char == '\'' {
				advance()
				prompt = collectRawString()
			} else if char == '"' {
				advance()
				prompt = collectString()
			} else {
				parserError(fmt.Sprintf("Expected prompt string (' or \"), got: %c", char))
			}
		}
	} else {
		reference = strings.TrimPrefix(reference, "@")
		checkLegacyDeclaredRead(reference)
		if !validVariableReference(&reference) {
			parserError(fmt.Sprintf("Undefined variable reference '%s'", reference))
		}
	}

	if char == '[' {
		advance()
		var key string
		if char == '\'' {
			advance()
			key = collectRawString()
		} else if char == '"' {
			advance()
			key = collectUntil('"')
			advance()
		} else {
			parserError("Expected raw string for key.")
		}
		advanceUntil(']')
		advance()
		getAs = key
	}
	if char == '.' {
		advance()
		coerce = collectIdentifier()
		if coerce != "" && getAs == "" && char == '[' {
			advance()
			var key string
			if char == '\'' {
				advance()
				key = collectRawString()
			} else if char == '"' {
				advance()
				key = collectUntil('"')
				advance()
			} else {
				parserError("Expected raw string for key.")
			}
			advanceUntil(']')
			advance()
			getAs = key
			coerceFirst = true
		}
	}

	isInputVariable(reference)

	*valueType = Variable
	*value = varValue{
		variableType: "Variable",
		valueType:    Variable,
		value:        reference,
		coerce:       coerce,
		coerceFirst:  coerceFirst,
		getAs:        getAs,
		prompt:       prompt,
		constant:     constant,
	}
}

// insertReference adds a variable type parser token and adds the variable to the variables map.
// Does the equivalent of when we parse a variable from a file, but with the provided identifier, type, value, and if the variable is a constant.
func insertReference(identifier string, valueType tokenType, value any, constant bool) {
	tokens = append(tokens, token{
		typeof:    Variable,
		ident:     identifier,
		valueType: valueType,
		value:     value,
	})

	variables[identifier] = varValue{
		variableType: "Variable",
		valueType:    Variable,
		value:        value,
		constant:     constant,
	}
}

func collectEnumeration() {
	var lineRef = newLineReference()

	advance()

	var identifier = collectIdentifier()
	if enumerations[identifier] != nil {
		currentAction.definition.parameters = []parameterDefinition{
			{enum: identifier},
		}
		parserError(fmt.Sprintf("Duplicate enumeration '%s'\n\n%s", identifier, generateActionParamEnums(parameterDefinition{})))
	}

	advanceUntilExpect('{', 3)
	advance()
	skipWhitespace()

	if char != '\'' {
		parserError(fmt.Sprintf("Expected enumeration raw string ('), got: %c", char))
	}
	advance()

	var enumeration []string
	for char != '}' && char != -1 {
		var permutation = collectRawString()
		enumeration = append(enumeration, permutation)
		if char == ',' {
			advance()
		}
		skipWhitespace()
		if char == '\'' {
			advance()
		}
	}

	lineRef.replaceLines()

	enumerations[identifier] = enumeration
	extendForkEnumeration(identifier)
	advance()
}

func collectArguments() []actionArgument {
	return collectArgumentsWithPreviewSpans(nil)
}

// The cursor bounds are captured by the same argument parser that creates the
// emitted values. Nested calls cannot inherit the enclosing call's authority.
func collectArgumentsWithPreviewSpans(origins *[]source.Span) (arguments []actionArgument) {
	if state := legacyPreviewSource; state != nil {
		state.argumentDepth++
		defer func() { state.argumentDepth-- }()
	}
	var params = currentAction.definition.parameters
	var paramsSize = len(params)
	var argIndex = 0
	var param parameterDefinition
	for {
		if char == ')' || char == -1 {
			break
		}
		if argIndex < paramsSize {
			param = params[argIndex]
		}
		tokenStart := len(tokens)
		argumentStart := idx
		argument := collectArgument(&argIndex, &param, &paramsSize)
		if origins != nil {
			*origins = append(*origins, legacyPreviewArgumentSpan(argumentStart, idx))
		}
		snapshotLegacyArgumentsBefore(arguments, tokenStart)
		arguments = append(arguments, argument)
		argIndex++
	}
	return
}

func collectArgument(argIndex *int, param *parameterDefinition, paramsSize *int) (argument actionArgument) {
	if *argIndex == *paramsSize && !param.infinite {
		parserError(
			fmt.Sprintf("Too many arguments\n\n%s",
				generateActionDefinition(parameterDefinition{}, false),
			),
		)
	}
	if char == ',' {
		advance()
	}
	skipWhitespace()

	var valueType tokenType
	var value any
	if char == '"' && *argIndex == 3 && param.key == "WFDebugLogLabel" &&
		(currentAction.identifier == "debugLog" || currentAction.identifier == "debugLogPrevious") {
		// A label is literal metadata, not Legacy text interpolation. Other
		// arguments retain their original parser and effect ordering.
		advance()
		valueType, value = RawString, collectString()
	} else {
		collectValue(&valueType, &value, endOfNextArgument())
	}

	skipWhitespace()

	argument = actionArgument{
		valueType: valueType,
		value:     value,
	}
	argument = materializeLegacyActionArgument(argument)
	if !param.infinite && (valueType != Nil && value != nil) {
		checkArg(param, &argument)
	}
	argument = materializeLegacyContentInput(*param, argument)
	return
}

func endOfNextArgument() (until rune) {
	until = ')'
	if strings.Contains(lookAheadUntil(')'), ",") {
		until = ','
	}
	return
}

func collectComment() {
	var comment strings.Builder
	switch char {
	case '/':
		advance()
		comment.WriteString(collectUntil('\n'))
	case '*':
		collectMultilineComment(&comment)
	}

	var commentStr = strings.Trim(comment.String(), " \n")
	tokens = append(tokens, token{
		typeof:    Comment,
		ident:     "",
		valueType: String,
		value:     commentStr,
	})
}

func collectMultilineComment(comment *strings.Builder) {
	advanceTimes(2)
	for char != -1 {
		if char == '*' && next(1) == '/' {
			break
		}
		comment.WriteRune(char)
		advance()
	}
	advanceTimes(3)
}

func collectVariable(constant bool) {
	reachable()

	if unicode.IsDigit(char) {
		parserError("Start an identifier with a letter or underscore, for example x2.")
	}
	var identifier = collectIdentifier()
	availableIdentifierWithShadow(&identifier, legacyScopedMayShadow(identifier, constant))

	var valueType tokenType
	var value any
	var varType = Variable
	switch {
	case strings.Contains(lookAheadUntil('\n'), "="):
		collectVariableModifier(constant, &varType)

		if collectControlFlowOutput(&identifier, &constant) {
			return
		}

		collectVariableValue(constant, &valueType, &value)
		if varType == DivideBy && (value == 0 || value == float64(0) || valueType == Expression && legacyZeroExpression(value.(string), true)) {
			legacyFlowDiagnostic(true, "Division by zero. Use a nonzero divisor or guard the calculation with if.")
		}

		if valueType == Variable && value.(varValue).value == "Ask" {
			parserError("Ask global cannot be used as a variable value.")
		}
	case tokenAhead(Colon):
		if constant {
			parserError("Constants cannot be initialized without a value")
		}
		skipWhitespace()
		collectType(&valueType, &value, '\n')
	case constant:
		parserError("Constants must be initialized with a value.")
	}

	if legacyScopedParsing != nil {
		legacyScopedAppendBinding(identifier, varType, valueType, value, constant)
		return
	}
	selectedArgument := legacySelectedAssignmentArgument(identifier, varType, actionArgument{valueType: valueType, value: value}, variables)
	valueType, value = selectedArgument.valueType, selectedArgument.value
	selected := legacySelectedBinding(identifier, varType, selectedArgument, variables)

	if constant && valueType == Variable {
		if vv, ok := value.(varValue); ok && vv.descriptor != nil {
			if _, found := variables[identifier]; !found {
				variables[identifier] = varValue{
					variableType: "Variable",
					valueType:    Variable,
					value:        vv.value,
					descriptor:   vv.descriptor,
					constant:     true,
				}
			}
			return
		}
	}

	tokens = append(tokens, token{
		typeof:    varType,
		ident:     identifier,
		valueType: valueType,
		value:     value,
	})

	if _, found := variables[identifier]; !found {
		variables[identifier] = varValue{
			variableType: "Variable",
			valueType:    valueType,
			value:        value,
			constant:     constant,
			selected:     selected,
		}
	}
}

func collectVariableModifier(constant bool, varType *tokenType) {
	skipInlineWhitespace()
	switch {
	case tokenAhead(AddTo):
		*varType = AddTo
	case tokenAhead(SubFrom):
		*varType = SubFrom
	case tokenAhead(MultiplyBy):
		*varType = MultiplyBy
	case tokenAhead(DivideBy):
		*varType = DivideBy
	case tokenAhead(Set):
	default:
		parserError("Expected assignment operator (=, +=, -=, *= or /=).")
	}
	if *varType != Variable && constant {
		parserError("Constants cannot be added to.")
	}
	// tokenAhead consumes the complete operator; only layout precedes the value.
	skipWhitespace()
}

func collectControlFlowOutput(identifier *string, constant *bool) (identified bool) {
	var controlFlowOutput bool

	switch {
	case tokenAhead(If):
		collectConditionals(legacyScopedControlIdentifier(*identifier))
		controlFlowOutput = true
	case tokenAhead(Menu):
		collectMenu(legacyScopedControlIdentifier(*identifier))
		controlFlowOutput = true
	case tokenAhead(Repeat):
		collectRepeat(legacyScopedControlIdentifier(*identifier))
		controlFlowOutput = true
	case tokenAhead(RepeatWithEach):
		collectRepeatEach(legacyScopedControlIdentifier(*identifier))
		controlFlowOutput = true
	}
	if controlFlowOutput {
		if !*constant {
			parserError("Control flow output must be a constant.")
		}
		return true
	}

	return false
}

func collectType(valueType *tokenType, value *any, until rune) {
	switch {
	case tokenAhead(String):
		*valueType = String
		*value = ""
	case tokenAhead(RawString):
		*valueType = RawString
		*value = ""
	case tokenAhead(Integer):
		*valueType = Integer
		*value = "0"
	case tokenAhead(Float):
		*valueType = Float
		*value = "0.0"
	case tokenAhead(Bool):
		*valueType = Bool
		*value = false
	case tokenAhead(Arr):
		*valueType = Arr
	case tokenAhead(Dict):
		*valueType = Dict
		*value = make(map[string]interface{})
	case tokenAhead(Variable):
		*valueType = Variable
	case tokenAhead(Color):
		*valueType = Color
	case tokenAhead(Date):
		*valueType = Date
	default:
		parserError(fmt.Sprintf("Unknown type '%s'\n\nAvailable types: \n- text\n- rawtext\n- number\n- float\n- bool\n- array\n- dictionary\n- variable\n- color\n- date", collectUntil(until)))
	}
}

func collectIdentifier() string {
	var identifier strings.Builder
	for char != -1 {
		if unicode.IsLetter(char) || unicode.IsDigit(char) || char == '_' {
			identifier.WriteRune(char)
			advance()
			continue
		}

		break
	}

	return identifier.String()
}

func collectDefinition() {
	switch {
	case tokenAhead(Name):
		collectNameDefinition()
	case tokenAhead(Color):
		advance()
		collectColorDefinition()
	case tokenAhead(Glyph):
		advance()
		collectGlyphDefinition()
	case tokenAhead(Inputs):
		advance()
		collectTypeValues("content item", contentItems, &inputs)
	case tokenAhead(Outputs):
		advance()
		collectTypeValues("content item", contentItems, &outputs)
	case tokenAhead(From):
		advance()
		collectTypeValues("workflow", workflowTypes, &definedWorkflowTypes)
	case tokenAhead(NoInput):
		advance()
		collectNoInputDefinition()
	case tokenAhead(Mac):
		advance()
		collectBooleanDefinition("mac")
	case tokenAhead(QuickActions):
		advance()
		collectTypeValues("quick action", quickActions, &definedQuickActions)
	case tokenAhead(Version):
		collectVersionDefinition()
	case tokenAhead(NativeClientVersion):
		collectNativeClientVersionDefinition()
	}
}

func collectNameDefinition() {
	advance()
	workflowName = collectUntil('\n')
	if strings.Trim(workflowName, " \n\t") == "" {
		parserError("Expected name")
	}
}

func collectVersionDefinition() {
	var collectVersion = collectUntil('\n')
	if version, found := versions[collectVersion]; found {
		clientVersion = version
		iosVersion, _ = strconv.ParseFloat(collectVersion, 32)
		iosVersionString = collectVersion
	} else {
		var list = makeKeyList("Available versions:", versions, collectVersion)
		parserError(fmt.Sprintf("Invalid minimum version '%s'\n\n%s", collectVersion, list))
	}
}

// Native client build strings are header metadata, not iOS target versions.
// Keep the existing #define version lookup and availability state unchanged.
func collectNativeClientVersionDefinition() {
	literal := strings.TrimSpace(collectUntil('\n'))
	var value string
	if !strings.HasPrefix(literal, "\"") || json.Unmarshal([]byte(literal), &value) != nil {
		parserError("nativeClientVersion requires a double-quoted string literal")
		return
	}
	clientVersion = value
}

func collectColorDefinition() {
	var collectColor = strings.ToLower(collectUntil('\n'))
	if color, found := colors[collectColor]; found {
		iconColor = color
		return
	}

	var colorNames = make([]string, 0, len(colors))
	for name := range colors {
		colorNames = append(colorNames, name)
	}

	var list = makeValueList("Available icon colors:", colorNames, collectColor)
	parserError(fmt.Sprintf("Invalid icon color '%s'\n\n%s", collectColor, list))
}

func collectTypeValues(typeName string, valueTypes map[string]string, slice *[]string) {
	if lookAheadUntil('\n') == "" {
		parserError("Expected type")
	}

	val := strings.TrimSpace(lookAheadUntil('\n'))
	if val == "none" {
		advanceTimes(len(val))
		*slice = []string{"__NONE__"}
		return
	}

	var list = valueList{name: fmt.Sprintf("%s type", typeName), mapList: &valueTypes}
	for _, definedType := range list.parseList('\n') {
		if slices.Contains(*slice, definedType) {
			continue
		}
		*slice = append(*slice, definedType)
	}
}

func collectGlyphDefinition() {
	var collectGlyph = collectUntil('\n')
	if glyph, found := glyphs[collectGlyph]; found {
		glyphInt, hexErr := strconv.ParseInt(fmt.Sprintf("%d", glyph), 10, 64)
		handle(hexErr)
		iconGlyph = glyphInt
	} else {
		if !args.Using("no-ansi") {
			fmt.Println(ansi("Build an icon for your Shortcut at https://glyphs.cherrilang.org/.", cyan))
			args.Args["glyph"] = collectGlyph
			glyphsSearch()
		}
		parserError(fmt.Sprintf("Invalid icon glyph '%s'", collectGlyph))
	}
}

func collectNoInputDefinition() {
	switch {
	case tokenAhead(StopWith):
		advanceTimes(2)
		var stopWithError = collectString()
		noInput = map[string]any{
			"Name": "WFWorkflowNoInputBehaviorShowError",
			"Parameters": map[string]string{
				"Error": stopWithError,
			},
		}
	case tokenAhead(AskFor):
		advance()
		var contentItemType = collectUntil('\n')
		if itemClass, found := contentItems[contentItemType]; found {
			noInput = map[string]any{
				"Name": "WFWorkflowNoInputBehaviorAskForInput",
				"Parameters": map[string]string{
					"ItemClass": itemClass,
				},
			}
		} else {
			var list = makeKeyList("Available content item types:", contentItems, itemClass)
			parserError(fmt.Sprintf("Invalid content item type '%s'\n\n%s", itemClass, list))
		}
	case tokenAhead(GetClipboard):
		noInput = map[string]any{
			"Name": "WFWorkflowNoInputBehaviorGetClipboard",
		}
	}
}

func collectBooleanDefinition(key string) {
	switch {
	case tokenAhead(True):
		definitions[key] = true
	case tokenAhead(False):
		definitions[key] = false
	default:
		parserError(fmt.Sprintf("Invalid value for boolean definition '%s'", key))
	}
}

var questions map[string]*question

type question struct {
	parameter    string
	actionIndex  int
	text         string
	defaultValue string
	used         bool
}

func collectQuestion() {
	advance()
	var identifier = collectIdentifier()
	if _, found := questions[identifier]; found {
		parserError(fmt.Sprintf("Duplicate declaration of import question '%s'.", identifier))
	}
	if validReference(identifier) {
		parserError(fmt.Sprintf("Import question conflicts with defined variable, constant or global '%s'.", identifier))
	}
	advance()

	if char != '"' {
		parserError("Expected question prompt string.")
	}
	advance()

	var text = collectString()
	advance()

	if char != '"' {
		parserError("Expected question default string value.")
	}
	advance()

	var defaultValue = collectString()
	questions[identifier] = &question{
		text:         text,
		defaultValue: defaultValue,
	}
}

func collectEncodedReference() {
	var identifier = collectIdentifier()
	if _, found := references[identifier]; found {
		parserError(fmt.Sprintf("Duplicate declaration of reference '%s'.", identifier))
	}
	if validReference(identifier) {
		parserError(fmt.Sprintf("Reference identifier conflicts with defined variable, constant or global '%s'.", identifier))
	}
	advance()

	var hash = collectUntil('\n')
	var ref, err = decodeReferenceHash(hash)
	if err != nil {
		parserError(fmt.Sprintf("Failed to decode reference hash: %v\n\nCollected hash: %s", err, hash))
	}
	references[identifier] = ref
}

var repeatItemIndex = 1
var repeatIndexDepth = 1

func collectRepeat(identifier string) {
	reachable()
	var group = groupStatement(Repeat, &identifier)

	var index string
	if depth := legacyNativeRepeatOrdinal(); depth > 1 {
		index = fmt.Sprintf(" %d", depth)
	}
	var repeatIndexIdentifier = collectIdentifier()

	advance()
	if !tokenAhead(RepeatWithEach) {
		parserError(fmt.Sprintf("Expected `for`, got: %c", char))
	}

	if char == '{' {
		parserError("Expected number of times to repeat")
	}

	for char == ' ' || char == '\t' {
		advance()
	}

	var timesType tokenType
	var timesValue any
	if consumeKeyword("none") {
		timesType = Nil
		timesValue = nil
		advanceUntil('{')
	} else {
		collectValue(&timesType, &timesValue, '{')
	}
	// Reuse ordinary inline materialization before opening the native loop.
	// A scoped producer must execute once in the enclosing header context.
	times := materializeLegacyActionArgument(actionArgument{valueType: timesType, value: timesValue})
	timesType, timesValue = times.valueType, times.value
	advanceTimes(2)

	tokens = append(tokens,
		token{
			typeof:    Repeat,
			ident:     group.uuid,
			valueType: timesType,
			value:     timesValue,
		},
	)
	group.pendingLoopHeader = false
	controlFlowGroups[groupingIdx] = group

	if repeatIndexIdentifier != "_" {
		tokens = append(tokens, token{
			typeof:    Variable,
			ident:     repeatIndexIdentifier,
			valueType: Variable,
			value: varValue{
				valueType: Variable,
				value:     fmt.Sprintf("Repeat Index%s", index),
			},
		})
		variables[repeatIndexIdentifier] = varValue{
			variableType: "Variable",
			valueType:    Integer,
			value:        repeatIndexIdentifier,
			repeatItem:   true,
		}
	}

	repeatIndexDepth++
}

func collectRepeatEach(identifier string) {
	reachable()
	var group = groupStatement(RepeatWithEach, &identifier)

	var index string
	if depth := legacyNativeRepeatOrdinal(); depth > 1 {
		index = fmt.Sprintf(" %d", depth)
	}
	var repeatItemIdentifier = collectIdentifier()

	advance()
	if !tokenAhead(In) {
		parserError(fmt.Sprintf("Expected `in`, got: %c", char))
	}
	advance()

	if char == '{' {
		parserError("Expected value")
	}

	var iterableType tokenType
	var iterableValue any
	collectValue(&iterableType, &iterableValue, '{')
	header := materializeLegacyActionArgument(actionArgument{valueType: iterableType, value: iterableValue})
	iterable, selectedItem, selectedType := legacySelectedLoop(header, fmt.Sprintf("Repeat Item%s", index))
	iterableType, iterableValue = iterable.valueType, iterable.value
	advanceTimes(2)

	tokens = append(tokens,
		token{
			typeof:    RepeatWithEach,
			ident:     group.uuid,
			valueType: iterableType,
			value:     iterableValue,
		},
	)
	group.pendingLoopHeader = false
	controlFlowGroups[groupingIdx] = group

	if repeatItemIdentifier != "_" {
		tokens = append(tokens, token{
			typeof:    Variable,
			ident:     repeatItemIdentifier,
			valueType: Variable,
			value: varValue{
				valueType: Variable,
				value:     fmt.Sprintf("Repeat Item%s", index),
			},
		})
		if selectedItem != nil {
			tokens[len(tokens)-1].valueType, tokens[len(tokens)-1].value = Action, *selectedItem
		}
	}

	if repeatItemIdentifier != "_" {
		variables[repeatItemIdentifier] = varValue{
			variableType: "Variable",
			valueType:    String,
			value:        repeatItemIdentifier,
			repeatItem:   true,
			selected:     selectedType,
		}
	}

	repeatItemIndex++
}

func collectConditionals(identifier string) {
	reachable()
	advance()

	var group = groupStatement(Conditional, &identifier)

	var conditions = collectConditionList()

	tokens = append(tokens, token{
		typeof:    Conditional,
		ident:     group.uuid,
		valueType: If,
		value:     conditions,
	})
}

func collectConditionList() WFConditions {
	producerStart := len(tokens)
	var stages [][]token
	var conditions WFConditions
	conditions.WFActionParameterFilterPrefix = -1
	for char != 1 && (len(conditions.conditions) == 0 || char != '{') {
		collectLegacyComparisonFlag(&conditions)

		stageStart := len(tokens)
		var conditional = collectConditional()
		stages = append(stages, append([]token(nil), tokens[stageStart:]...))

		collectFilterPrefix(&conditions)
		conditions.conditions = append(conditions.conditions, conditional)
	}

	advance()

	if len(conditions.conditions) > 1 && (iosVersion < 18 || legacyConditionalStagesRequireGuards(stages)) {
		tokens = tokens[:producerStart]
		conditions = lowerLegacyConditionalStages(conditions, stages)
	}

	return conditions
}

// moveAboveIf moves the actions of an else if condition above the if that
// opened the chain. Between two branches they would run as part of the first one.
func moveAboveIf(group controlFlowGroup, tokensBefore int) {
	var start = slices.IndexFunc(tokens, func(t token) bool {
		return t.typeof == Conditional && t.valueType == If && t.ident == group.uuid
	})
	var inserted = slices.Clone(tokens[tokensBefore:])
	tokens = slices.Insert(tokens[:tokensBefore], start, inserted...)
}

// collectLegacyComparisonFlag consumes an optional `legacy` keyword placed
// before the first condition of an if statement. Real Shortcuts exports carry
// WFConditionalLegacyComparisonBehavior on conditionals re-saved by modern
// clients; the keyword opts a statement into emitting that flag.
func collectLegacyComparisonFlag(wfConditions *WFConditions) {
	var ahead = lookAheadUntil(' ')
	if ahead != "legacy" {
		return
	}

	tokenAhead("legacy")
	skipInlineWhitespace()
	if char == '{' {
		parserError("Expected condition after 'legacy' keyword in if statement.")
	}
	wfConditions.legacyComparison = true
}

func collectFilterPrefix(wfConditions *WFConditions) {
	var ahead = lookAheadUntil(' ')
	if !containsTokens(&ahead, And, Or) {
		return
	}

	var collectedFilterPrefix tokenType
	switch {
	case tokenAhead(And):
		collectedFilterPrefix = And
	case tokenAhead(Or):
		collectedFilterPrefix = Or
	}

	if wfConditions.WFActionParameterFilterPrefix != -1 &&
		wfConditions.WFActionParameterFilterPrefix != conditionFilterPrefixes[collectedFilterPrefix] {
		var initLogicOperator = convertFilterPrefix(wfConditions.WFActionParameterFilterPrefix)
		parserError(fmt.Sprintf("Due to limitations in Shortcuts, only the initially set logical operator '%s' is allowed for all other comparisons.", initLogicOperator))
	}

	skipWhitespace()

	if wfConditions.WFActionParameterFilterPrefix == -1 {
		wfConditions.WFActionParameterFilterPrefix = conditionFilterPrefixes[collectedFilterPrefix]
	}
}

func convertFilterPrefix(filterPrefix int) string {
	switch filterPrefix {
	case conditionFilterPrefixes[And]:
		return "&&"
	case conditionFilterPrefixes[Or]:
		return "||"
	}
	return "||"
}

func collectConditional() (conditional condition) {
	var booleanHelper bool
	defer func() {
		if booleanHelper && len(conditional.arguments) == 1 {
			// Literal Bool bindings are Number actions. Native Boolean outputs
			// and explicit Boolean coercions use operand-free predicates.
			var ref = legacyConditionalReference(conditional.arguments)
			if legacyBooleanLiteral(ref) {
				conditional.arguments = append(conditional.arguments, actionArgument{valueType: Bool, value: true})
			}
		}
		conditional = normalizeLegacySelectedCondition(conditional)
	}()
	var positive = consumeFuncPrefix("isTrue")
	if positive || consumeFuncPrefix("isFalse") {
		booleanHelper = true
		conditional.condition = conditions[Not]
		if positive {
			conditional.condition = conditions[Is]
		}
		for char == ' ' || char == '\t' {
			advance()
		}
		var variableOneType tokenType
		var variableOneValue any
		collectLegacyConditionalValue(&variableOneType, &variableOneValue, ')')
		for char == ' ' || char == '\t' {
			advance()
		}
		advanceUntil(')')
		advance()
		skipWhitespace()
		conditional.arguments = append(conditional.arguments, materializeLegacyConditionalInput(actionArgument{
			valueType: variableOneType,
			value:     variableOneValue,
		}))
		return
	}

	if isChar('!') {
		conditional.condition = conditions[Empty]
	} else {
		conditional.condition = conditions[Any]
	}

	var variableOneType tokenType
	var variableOneValue any
	collectLegacyConditionalValue(&variableOneType, &variableOneValue, ' ')
	conditional.arguments = append(conditional.arguments, materializeLegacyConditionalInput(actionArgument{
		valueType: variableOneType,
		value:     variableOneValue,
	}))

	skipWhitespace()

	var ahead = lookAheadUntil(' ')
	if containsTokens(&ahead, And, Or) {
		return
	}

	if char != '{' {
		var collectConditional = collectUntil(' ')
		var collectConditionalToken = tokenType(collectConditional)
		if condition, found := conditions[collectConditionalToken]; found {
			conditional.condition = condition
		} else if collectConditionalToken == IsTrue {
			booleanHelper = true
			conditional.condition = conditions[Is]
		} else if collectConditionalToken == IsFalse {
			booleanHelper = true
			conditional.condition = conditions[Not]
		} else {
			parserError(fmt.Sprintf("Invalid conditional '%s'", collectConditional))
		}

		skipWhitespace()

		if char == '{' || char == '&' || char == '|' {
			checkConditionalTypes(&collectConditionalToken, variableOneType, variableOneValue, "")
			return
		}

		var variableTwoType tokenType
		var variableTwoValue any
		tokenStart := len(tokens)
		collectConditionalOperand(&variableTwoType, &variableTwoValue, ' ')
		argument := materializeLegacyConditionalOperand(actionArgument{valueType: variableTwoType, value: variableTwoValue})
		snapshotLegacyArgumentsBefore(conditional.arguments, tokenStart)
		checkConditionalTypes(&collectConditionalToken, variableOneType, variableOneValue, variableTwoType)
		conditional.arguments = append(conditional.arguments, argument)

		skipWhitespace()

		if char != '{' && char != '&' && char != '|' {
			var variableThreeType tokenType
			var variableThreeValue any

			tokenStart := len(tokens)
			collectConditionalOperand(&variableThreeType, &variableThreeValue, '{')
			argument := materializeLegacyConditionalOperand(actionArgument{valueType: variableThreeType, value: variableThreeValue})
			snapshotLegacyArgumentsBefore(conditional.arguments, tokenStart)
			conditional.arguments = append(conditional.arguments, argument)
			skipWhitespace()
		}
	}

	return
}

func checkConditionalTypes(conditional *tokenType, variableType tokenType, value any, rhsType tokenType) {
	var hasActionOrigin bool
	if variableType == Variable {
		var variable = value.(varValue)
		if variable.descriptor != nil {
			return
		}
		if variable.getAs != "" || strings.Contains(variable.value.(string), "[") {
			return
		}
		variableType = variable.valueType
		var variableValue, found = getVariableValue(variable.value.(string))
		if found && variableValue.valueType != Variable {
			variableType = variableValue.valueType
		}
		if variableType == Action {
			if a, ok := variableValue.value.(action); ok && a.def != nil {
				hasActionOrigin = true
				variableType = a.def.outputType
			}
		}
		if !hasActionOrigin {
			if ident, ok := variable.value.(string); ok {
				if _, hasOut := importedSymbolOutputNames[ident]; hasOut || importedSymbolValueTypes[ident] != "" {
					hasActionOrigin = true
				}
			}
		}
		if variable.coerce != "" {
			variableType = tokenType(variable.coerce)
			if variableType == "richtext" || variableType == "url" || variableType == "phonenumber" || variableType == "emailaddress" {
				variableType = String
			}
		}
	}
	if variableType == Expression {
		variableType = Integer
	}
	// Raw and interpolated text share native comparison capabilities.
	if variableType == RawString {
		variableType = String
	}
	if variableType == "" || variableType == Variable || variableType == Nil {
		return
	}
	if variableType == Arr && hasActionOrigin && (*conditional == Is || *conditional == Not) && rhsType == String {
		return
	}

	if len(allowedConditionalTypes[*conditional]) != 0 && !slices.Contains(allowedConditionalTypes[*conditional], variableType) {
		parserError(
			fmt.Sprintf("Invalid type '%s' for conditional '%s'\nAllowed types: %s",
				variableType,
				*conditional,
				allowedConditionalTypes[*conditional],
			),
		)
	}
}

func consumeKeyword(kw string) bool {
	// Decode only the matched prefix. Failed lookahead does not need a complete
	// temporary rune slice, and the cursor remains unchanged until success.
	width := 0
	for _, r := range kw {
		if next(width) != r {
			return false
		}
		width++
	}
	after := next(width)
	if unicode.IsLetter(after) || unicode.IsDigit(after) || after == '_' {
		return false
	}
	advanceTimes(width)
	return true
}

func consumeFuncPrefix(name string) bool {
	runes := []rune(name)
	for i, r := range runes {
		if next(i) != r {
			return false
		}
	}
	if next(len(runes)) != '(' {
		return false
	}
	advanceTimes(len(runes) + 1)
	return true
}

func collectConditionalOperand(valType *tokenType, val *any, until rune) {
	if consumeFuncPrefix("numeric") {
		for char == ' ' || char == '\t' {
			advance()
		}
		if char != '"' {
			parserError("Expected quoted string argument in numeric(...)")
		}
		advance()
		strVal := collectString()
		for char == ' ' || char == '\t' {
			advance()
		}
		if char != ')' {
			advanceUntil(')')
		}
		advance()
		*valType = Integer
		*val = legacyNumericString(strVal)
		return
	}
	if consumeFuncPrefix("condEnum") {
		for char == ' ' || char == '\t' {
			advance()
		}
		if char != '"' {
			parserError("Expected quoted string argument in condEnum(...)")
		}
		advance()
		strVal := collectString()
		for char == ' ' || char == '\t' {
			advance()
		}
		if char != ')' {
			advanceUntil(')')
		}
		advance()
		*valType = Enumeration
		*val = legacyCondEnum(strVal)
		return
	}
	collectLegacyConditionalValue(valType, val, until)
}

func collectMenu(identifier string) {
	if len(menus) == 0 {
		menus = make(map[string][]varValue)
	}

	reachable()
	var group = groupStatement(Menu, &identifier)
	for char == ' ' || char == '\t' {
		advance()
	}

	legacyCancel := consumeKeyword("legacyCancel")
	for char == ' ' || char == '\t' {
		advance()
	}

	var promptType tokenType = Nil
	var promptValue any
	if char != '{' {
		collectValue(&promptType, &promptValue, '{')
		for char == ' ' || char == '\t' {
			advance()
		}
		if !legacyCancel && consumeKeyword("legacyCancel") {
			legacyCancel = true
			for char == ' ' || char == '\t' {
				advance()
			}
		}
	}
	advanceUntil('{')
	advance()

	hasEmptyPrompt := promptType == String && fmt.Sprintf("%v", promptValue) == ""
	var menuTokType = promptType
	var menuTokVal = promptValue
	if legacyCancel || hasEmptyPrompt {
		menuTokType = Menu
		menuTokVal = legacyMenuStartSpec{
			PromptType:     promptType,
			PromptValue:    promptValue,
			HasEmptyPrompt: hasEmptyPrompt,
			LegacyCancel:   legacyCancel,
		}
	}

	menus[group.uuid] = []varValue{}
	tokens = append(tokens, token{
		typeof:    Menu,
		ident:     group.uuid,
		valueType: menuTokType,
		value:     menuTokVal,
	})
}

func collectMenuItem() {
	if _, ok := controlFlowGroups[groupingIdx]; !ok {
		parserError("Item has no starting menu statement.")
	}
	var group = controlFlowGroups[groupingIdx]
	for char == ' ' || char == '\t' {
		advance()
	}

	var itemType tokenType
	var itemValue any
	collectValue(&itemType, &itemValue, ':')

	var customTitle string
	var hasTitle bool
	var plain bool
	for {
		for char == ' ' || char == '\t' {
			advance()
		}
		if consumeKeyword("title") {
			for char == ' ' || char == '\t' {
				advance()
			}
			if char != '"' {
				parserError("Expected quoted string after menu item 'title'")
			}
			advance()
			customTitle = collectString()
			hasTitle = true
			continue
		}
		if consumeKeyword("plain") {
			plain = true
			continue
		}
		break
	}
	advanceUntil(':')
	advance()

	var storedType = itemType
	var storedVal = itemValue
	if hasTitle || plain {
		storedType = Item
		storedVal = legacyMenuItemSpec{
			ValueType: itemType,
			Value:     itemValue,
			Title:     customTitle,
			HasTitle:  hasTitle,
			Plain:     plain,
		}
	}

	menus[group.uuid] = append(menus[group.uuid], varValue{
		valueType: storedType,
		value:     storedVal,
	})

	tokens = append(tokens,
		token{
			typeof:    Item,
			ident:     group.uuid,
			valueType: storedType,
			value:     storedVal,
		},
	)
}

func collectEndStatement() {
	// parse already consumed the closing brace. Only whitespace belongs to
	// this boundary; the next token may be else, another brace or a statement.
	skipWhitespace()

	if consumeKeyword("else") {
		var group, ok = controlFlowGroups[groupingIdx]
		if !ok || group.groupType != Conditional {
			parserError("Else has no starting if statement.")
		}
		if group.hasElse {
			parserError("Else or else if cannot follow an else.")
		}
		skipWhitespace()
		if consumeKeyword("if") {
			if iosVersion < 27 {
				parserError("'else if' requires iOS 27 or macOS 27. Nest an if in the else for older versions.")
			}
			skipWhitespace()
			var tokensBefore = len(tokens)
			var conditions = collectConditionList()
			moveAboveIf(group, tokensBefore)
			tokens = append(tokens, token{
				typeof:    Conditional,
				ident:     group.uuid,
				valueType: Else,
				value:     conditions,
			})
			return
		}
		if !tokenAhead(LeftBrace) {
			parserError("Expected '{' after else.")
		}
		group.hasElse = true
		controlFlowGroups[groupingIdx] = group
		tokens = append(tokens, token{
			typeof:    Conditional,
			ident:     group.uuid,
			valueType: Else,
			value:     nil,
		})
		return
	}

	if _, ok := controlFlowGroups[groupingIdx]; !ok {
		parserError("Ending has no starting statement.")
	}

	var controlFlowGroup = controlFlowGroups[groupingIdx]
	if controlFlowGroup.groupType == Repeat || controlFlowGroup.groupType == RepeatWithEach {
		if controlFlowGroup.groupType == RepeatWithEach {
			repeatItemIndex--
		} else {
			repeatIndexDepth--
		}
		reachable()
	}

	// if controlFlowGroup.identifier == "" {
	// 	addNothing()
	// }

	variables[controlFlowGroup.identifier] = varValue{
		constant: true,
	}

	tokens = append(tokens, token{
		typeof:    controlFlowGroup.groupType,
		ident:     controlFlowGroup.uuid,
		valueType: EndClosure,
		value:     controlFlowGroup.identifier,
	})
	groupingIdx--
	// addNothing()
}

// groupStatement creates a grouping UUID for a statement and adds to the statement groupings.
func groupStatement(groupType tokenType, identifier *string) controlFlowGroup {
	groupingIdx++
	controlFlowGroups[groupingIdx] = controlFlowGroup{
		uuid:              createUUID(identifier),
		identifier:        *identifier,
		groupType:         groupType,
		pendingLoopHeader: groupType == Repeat || groupType == RepeatWithEach,
	}

	return controlFlowGroups[groupingIdx]
}

// addNothing helps reduce memory usage by not passing anything to the next action.
func addNothing() {
	var lastToken = getLastAddedToken()
	if lastToken.typeof == Action && lastToken.ident == "nothing" {
		return
	}

	tokens = append(tokens, token{
		typeof:    Action,
		ident:     "nothing",
		valueType: Action,
		value:     makeActionValue("nothing", []actionArgument{}),
	})
}

func intChar(ch rune) bool {
	return (ch >= '0' && ch <= '9') || ch == '.'
}

func collectInteger() string {
	var collection strings.Builder
	hasDot := false
	if char == '-' {
		collection.WriteRune(char)
		advance()
	}
	for (char >= '0' && char <= '9') || (char == '.' && !hasDot) {
		if char == '.' {
			hasDot = true
		}
		collection.WriteRune(char)
		advance()
	}

	return collection.String()
}

func collectIntegerValue(valueType *tokenType, value *any) {
	var integerString = collectInteger()
	if integerString == "" || integerString == "-" {
		parserError("Invalid number format")
	}
	if *valueType == Integer {
		var integer, convErr = strconv.Atoi(integerString)
		if convErr != nil {
			if float, floatErr := strconv.ParseFloat(integerString, 64); floatErr == nil {
				*valueType = Float
				*value = float
				return
			}
		}
		handle(convErr)

		*value = integer
	} else {
		var float, floatErr = strconv.ParseFloat(integerString, 64)
		handle(floatErr)

		*value = float
	}
}

func collectString() string {
	var collection strings.Builder
	for char != -1 {
		if char == '\\' {
			switch next(1) {
			case '"':
				collection.WriteRune('"')
			case 'n':
				collection.WriteRune('\n')
			case 't':
				collection.WriteRune('\t')
			case 'r':
				collection.WriteRune('\r')
			case '\\':
				collection.WriteRune('\\')
			default:
				collection.WriteRune(next(1))
			}
			advanceTimes(2)
			continue
		} else if char == '"' {
			break
		}

		collection.WriteRune(char)
		advance()
	}
	advance()

	return collection.String()
}

func collectRawString() string {
	var collection strings.Builder
	for char != -1 {
		if char == '\\' && next(1) == '\'' {
			collection.WriteRune('\'')
			advanceTimes(2)
			continue
		}
		if char == '\'' {
			break
		}

		collection.WriteRune(char)
		advance()
	}
	advance()

	return collection.String()
}

func collectArray() (array interface{}) {
	// Keep the original JSON decoder and delimiter ownership. A closing
	// bracket terminates this literal only outside strings and nested arrays;
	// object-contained arrays and escaped quotes follow the same JSON rules.
	var contents strings.Builder
	depth, quoted, escaped := 0, false, false
	for char != -1 {
		if quoted {
			if escaped {
				escaped = false
			} else if char == '\\' {
				escaped = true
			} else if char == '"' {
				quoted = false
			}
		} else {
			if char == ']' {
				if depth == 0 {
					break
				}
				depth--
			} else if char == '[' {
				depth++
			} else if char == '"' {
				quoted = true
			}
		}
		contents.WriteRune(char)
		advance()
	}
	if char == -1 {
		parserError("JSON array error: unterminated array literal")
	}
	checkLegacyLiteralKeys("["+contents.String()+"]", idx+1)
	var rawJSON = "{\"array\":[" + contents.String() + "]}"
	if err := json.Unmarshal([]byte(rawJSON), &array); err != nil {
		if args.Using("debug") {
			fmt.Println(ansi("\n### COLLECTED ARRAY ###", bold))
			fmt.Println(rawJSON)
			fmt.Print("\n")
		}
		parserError(fmt.Sprintf("JSON array error: %s", err))
	}
	array = array.(map[string]interface{})["array"]
	checkLegacyCollectionReads(array, false)
	advance()
	return
}

func collectDictionary() (dictionary interface{}) {
	if char == '}' {
		advance()
		return map[string]interface{}{}
	}
	var rawJSON = "{" + collectObject() + "}"
	checkLegacyLiteralKeys(rawJSON, idx)
	if args.Using("debug") {
		fmt.Println(ansi("\n\n### COLLECTED DICTIONARY ###", bold))
		fmt.Println(rawJSON)
		fmt.Print("\n")
	}
	var err error
	if currentAction.identifier == "rawAction" {
		// Native parameters retain integer/real lexical kinds and 64-bit precision.
		dictionary, err = decodeShortcutRawMap([]byte(rawJSON))
	} else {
		err = json.Unmarshal([]byte(rawJSON), &dictionary)
	}
	if err != nil {
		parserError(fmt.Sprintf("JSON error: %s", err))
	}
	// Raw reads need the resolved native action before deciding severity.
	checkLegacyDictionaryReads(dictionary)
	return
}

func collectObject() string {
	var jsonStr strings.Builder
	var innerObjectDepth = 0
	var insideString = false
	for char != -1 {
		if char == '"' {
			if insideString {
				if prev(1) != '\\' {
					insideString = false
				}
			} else {
				insideString = true
			}
		}
		if !insideString {
			if char == '{' {
				innerObjectDepth++
			} else if char == '}' {
				if innerObjectDepth == 0 {
					break
				}
				innerObjectDepth--
			}
		}
		jsonStr.WriteRune(char)
		advance()
	}
	advance()

	return jsonStr.String()
}

func collectActionCall() {
	reachable()
	callStart := idx
	var identifier = collectIdentifier()
	if _, found := functions[identifier]; found {
		tokens = append(tokens, token{
			typeof:    Action,
			ident:     "runSelf",
			valueType: Action,
			value:     makeFunctionRef(&identifier),
		})
		actionIndex++
		return
	}

	var value = collectAction(&identifier, '\n', callStart)

	if identifier == "comment" && usingFunctions && isFirstCommentAction {
		isFirstCommentAction = false
		tokens = append([]token{{
			typeof:    Action,
			ident:     identifier,
			valueType: Action,
			value:     value,
		}}, tokens...)
		return
	}

	tokens = append(tokens, token{
		typeof:    Action,
		ident:     identifier,
		valueType: Action,
		value:     value,
	})
	actionIndex++
}

func collectAction(identifier *string, until rune, callStart int) (value action) {
	capturePreview := legacyPreviewSource != nil && legacyPreviewSource.argumentDepth == 0 &&
		legacyScopedParsing == nil && groupingIdx == 0
	// Nested arguments have their own action context. Restore the actual
	// parent's definition before checking the parent's remaining arguments.
	previousAction, previousSaved := currentAction, savedAction
	defer func() { currentAction, savedAction = previousAction, previousSaved }()
	if legacyScopedParsing != nil && *identifier == "rawAction" {
		parserError("E_BLOCK_RAW_NATIVE: raw native calls use absolute variable names and cannot promise lexical block scope")
	}
	if _, found := actions[*identifier]; !found {
		if legacyScopedBlockAvailable(*identifier) {
			return collectLegacyScopedBlockAction(*identifier)
		}
		if diagnostic := legacyScopedBlockDiagnostic(*identifier); diagnostic != "" {
			parserError(diagnostic)
		}
		if *identifier != "" {
			checkMissingStandardInclude(identifier, true)
			args.Args["action"] = *identifier
			actionsSearch()
		}
		parserError(fmt.Sprintf("Undefined action '%s()'", *identifier))
	}
	advance()
	setCurrentAction(*identifier, actions[*identifier])

	var argumentSpans []source.Span
	var arguments = collectArgumentsWithPreviewSpans(&argumentSpans)
	callEnd := idx + 1
	capturePreview = capturePreview && char == ')'
	currentAction.arguments = arguments

	if *identifier == "rawAction" {
		if len(arguments) > 0 && arguments[0].valueType == Variable {
			if id := legacyKnownArgument(arguments[0]); id.valueType == String || id.valueType == RawString {
				arguments[0] = id
			}
		}
		// Check original literals before resolving dictionary aliases.
		checkLegacyRawReads(arguments)
		if len(arguments) > 1 && arguments[1].valueType == Variable {
			arguments[1] = legacyRawParameters(arguments[1])
		}
		for _, arg := range arguments {
			var dict map[string]interface{}
			switch v := arg.value.(type) {
			case map[string]interface{}:
				dict = v
			case rawPlistDict:
				dict = v.Data
			}
			if dict != nil {
				if vName, ok := dict["WFVariableName"].(string); ok && vName != "" {
					sName := vName
					sanitizeIdentifier(&sName)
					if sName != "" {
						if _, found := variables[sName]; !found {
							variables[sName] = varValue{
								variableType: "Variable",
								value:        sName,
							}
						}
					}
					if _, found := variables[vName]; !found {
						variables[vName] = varValue{
							variableType: "Variable",
							value:        vName,
						}
					}
				}
			}
		}
	}

	arguments, selected := prepareLegacySelectedCall(*identifier, arguments)
	currentAction.arguments = arguments
	checkAction()
	if *identifier == "getListItem" && len(arguments) == 2 {
		checkLegacyListIndex(arguments[0], arguments[1])
	}
	value = makeActionValue(*identifier, arguments)
	if capturePreview && selected == nil {
		value.previewSourceOrigin = legacyPreviewParsedCall(callStart, callEnd, argumentSpans)
	}
	if selected != nil {
		definition := *value.def
		definition.outputType = legacySelectedTokenType(selected.Output.Type)
		value.def, value.selected = &definition, selected
	}

	advance()
	if (*identifier == "paginate" || *identifier == "paginateSelect") && legacyPaginateBodyAhead(*identifier == "paginate" && until == '{') {
		skipInlineWhitespace()
		value = collectLegacyScopedBody(*identifier, value.def, value.args, nil, "paginate", true)
	} else if *identifier == "paginateSelect" {
		parserError("E_PAGINATE_SELECTOR_REQUIRED: paginateSelect requires its original inline selector")
	}
	return
}

// advance advances the character cursor.
func advance() {
	if char == '\n' {
		lineCharIdx = 0
		lineIdx++
	} else {
		lineCharIdx++
	}

	idx++
	if len(chars) <= idx {
		char = -1
		return
	}
	char = chars[idx]
}

// advanceTimes advances the character cursor by `times`.
func advanceTimes(times int) {
	for i := 0; i < times; i++ {
		advance()
	}
}

// advanceUntil advances the character cursor until we reach `ch`.
func advanceUntil(ch rune) {
	for char != ch && char != -1 {
		advance()
	}
}

// advanceUntilExpect advances the character cursor until we reach `ch`.
// However, it expects to reach this character by no more than `maxAdvances` advances and throws a parser error if it doesn't.
func advanceUntilExpect(ch rune, maxAdvances int) {
	var advances int
	for char != ch && char != -1 {
		if advances > maxAdvances {
			parserError(fmt.Sprintf("Expected %c", ch))
		}
		advances++
		advance()
	}
}

// If char is tokenChar, advance.
func isChar(tokenChar rune) bool {
	if char != tokenChar {
		return false
	}
	advance()
	return true
}

func commentAhead() bool {
	var nextChar = next(1)
	return isChar('/') && (nextChar == '/' || nextChar == '*')
}

func startOfLineTokenAhead(token tokenType) bool {
	return lineCharIdx == 0 && tokenAhead(token)
}

func tokenAhead(token tokenType) bool {
	var tokenLen = len(token)
	if tokenLen > 0 {
		last, _ := utf8.DecodeLastRuneInString(string(token))
		if unicode.IsLetter(last) || unicode.IsDigit(last) || last == '_' {
			// Reuse whole-word matching so keyword prefixes remain identifiers.
			return consumeKeyword(string(token))
		}
	}
	for i, tokenChar := range token {
		if (i == 0 && unicode.ToLower(char) != tokenChar) || next(i) != tokenChar {
			return false
		}
	}

	advanceTimes(tokenLen)
	return true
}

func containsExpressionTokens(str string) bool {
	return containsTokens(&str, Plus, Minus, Multiply, Divide, Modulus, LeftParen, RightParen)
}

func containsTokens(str *string, v ...tokenType) bool {
	for _, aheadToken := range v {
		if strings.Contains(*str, string(aheadToken)) {
			return true
		}
	}
	return false
}

func next(mov int) rune {
	return seek(&mov, false)
}

func prev(mov int) rune {
	return seek(&mov, true)
}

func seek(mov *int, reverse bool) rune {
	var nextChar = idx
	if reverse {
		nextChar -= *mov
	} else {
		nextChar += *mov
	}

	return getChar(nextChar)
}

func getChar(atIndex int) rune {
	if atIndex < 0 {
		return -1
	}
	if len(chars) > atIndex {
		return chars[atIndex]
	}
	return -1
}

func firstChar() {
	char = 0
	lineIdx = 0
	lineCharIdx = -1
	idx = -1
	advance()
}

func skipWhitespace() {
	for char == ' ' || char == '\t' || char == '\n' || char == '\r' {
		advance()
	}
}

func skipInlineWhitespace() {
	for char == ' ' || char == '\t' || char == '\r' {
		advance()
	}
}

func printVariables() {
	for identifier, v := range variables {
		if v.constant {
			fmt.Print("const ")
		} else {
			fmt.Print("@")
		}
		fmt.Print(identifier)

		if v.getAs != "" {
			fmt.Printf("[%s]", v.getAs)
		}
		if v.coerce != "" {
			fmt.Printf(".%s", v.coerce)
		}
		if v.variableType != "Variable" {
			fmt.Printf(" (%s)", v.variableType)
		}
		if v.value != nil {
			fmt.Printf(" = %s", v.value)
		}
		if string(v.valueType) != "" {
			fmt.Printf(" (%s)", v.valueType)
		}
		if v.repeatItem {
			fmt.Print(" (repeat item var)")
		}
		fmt.Print("\n")
	}
}

func printTokens(tokens []token) {
	var size = len(tokens)
	var pad = len(fmt.Sprintf("%d", size))
	for i, token := range tokens {
		var idx = i + 1
		var spaces = pad - len(fmt.Sprintf("%d", idx))
		fmt.Printf("%s%d | %s\n", strings.Repeat(" ", spaces), idx, token)
	}
}

func parserWarning(message string) {
	var errorFilename, errorLine, errorCol = delinquentFile()
	var warning = fmt.Sprintf("%s %s", ansi("\nWarning:", yellow, bold), message)

	if !args.Using("no-ansi") {
		warning += fmt.Sprintf(" %s:%d:%d", errorFilename, errorLine, errorCol)
	} else {
		warning += fmt.Sprintf(" (%d:%d)", errorLine, errorCol)
	}

	fmt.Println(warning + "\n")
}

// valueList represents a list of values to parse, with built-in validation.
type valueList struct {
	name   string // name for the type of values (lowercase)
	plural string // plural form of name to use (optional)

	// either list or mapList can be set, but not both
	list    *[]string
	mapList *map[string]string

	values []string // collected values
}

// parseList reads one or more comma-separated values up to `until`, validating
// each as soon as it's collected so a bad value is reported where it sits
// rather than after the cursor has already skipped past the whole list.
func (v *valueList) parseList(until rune) []string {
	if v.plural == "" {
		v.plural = fmt.Sprintf("%ss", v.name)
	}

	for {
		var stop = until
		if strings.Contains(lookAheadUntil(until), ",") {
			stop = ','
		}

		var collectedValue = strings.TrimSpace(collectUntil(stop))
		v.validate(&collectedValue)

		if v.mapList != nil {
			collectedValue = (*v.mapList)[collectedValue]
		}
		v.values = append(v.values, collectedValue)

		if char != ',' {
			break
		}
		advance()
	}

	return v.values
}

// parse reads a single validated value. Indexing [0] is safe because
// parseList never returns without appending at least once; an invalid value
// terminates the program in validate before parseList can return.
func (v *valueList) parse(until rune) string {
	return v.parseList(until)[0]
}

func (v *valueList) validate(value *string) {
	var match bool
	if v.mapList != nil {
		_, match = (*v.mapList)[*value]
	} else {
		match = slices.Contains(*v.list, *value)
	}

	if match {
		return
	}

	var list string
	if v.mapList != nil {
		list = makeKeyList(fmt.Sprintf("Available %s:", v.plural), *v.mapList, *value)
	} else {
		list = makeValueList(fmt.Sprintf("Available %s:", v.plural), *v.list, *value)
	}

	parserError(fmt.Sprintf("Invalid %s '%s'\n\n%s", v.name, *value, list))
}

func makeKeyList(title string, list map[string]string, value string) string {
	var keys = make([]string, 0, len(list))
	for key := range list {
		keys = append(keys, key)
	}

	return makeValueList(title, keys, value)
}

func makeValueList(title string, list []string, value string) string {
	var formattedList strings.Builder
	formattedList.WriteString("\033[0m")
	formattedList.WriteString(ansi(fmt.Sprintf("%s\n", title), yellow, italic, bold))
	for _, item := range list {
		var matchedItem = item
		var matched, result = matchString(&item, &value)
		if matched {
			matchedItem = result
		}
		formattedList.WriteString(fmt.Sprintf("- %s\n", matchedItem))
	}
	formattedList.WriteString("\033[0m")

	return formattedList.String()
}

func parserError(message string) {
	if embeddedCompilerMode {
		panic(embeddedCompilerPanic{message: message})
	}
	lines = strings.Split(contents, "\n")
	var errorFilename, errorLine, errorCol = delinquentFile()

	if args.Using("no-ansi") {
		fmt.Printf("Error: %s (%d:%d)\n", message, errorLine, errorCol)
		os.Exit(1)
	}

	excerptError(message, errorFilename, errorLine, errorCol)

	if args.Using("debug") {
		panicDebug(nil)
	} else {
		os.Exit(1)
	}
}

// excerptError prints the error message followed by a colored excerpt of the source around it, underlining the offending character.
func excerptError(message string, errorFilename string, errorLine int, errorCol int) {
	fmt.Printf("\n%s\n", ansi(message, red, bold))
	fmt.Printf("\n%s%s:%d:%d\n", ansi("----- ", dim), errorFilename, errorLine, errorCol)

	if len(lines) > (lineIdx-1) && errorLine != 1 {
		fmt.Println(ansi(fmt.Sprintf("%d | %s", errorLine-1, lines[lineIdx-1]), dim))
	}

	if len(lines) > lineIdx {
		var currentLine strings.Builder
		currentLine.WriteString(fmt.Sprintf("%d | ", errorLine))
		for c, chr := range strings.Split(lines[lineIdx], "") {
			if c == lineCharIdx {
				currentLine.WriteString(ansi(chr, underline))
			} else {
				currentLine.WriteString(chr)
			}
		}
		fmt.Println(ansi(currentLine.String(), red, bold))
	}

	var spaces = strings.Repeat(" ", lineCharIdx+4)
	fmt.Println(ansi(fmt.Sprintf("%s^", spaces), red))

	if len(lines) > (lineIdx + 1) {
		fmt.Print(ansi(fmt.Sprintf("%d | %s\n-----\n\n", errorLine+1, lines[lineIdx+1]), dim))
	}
}
