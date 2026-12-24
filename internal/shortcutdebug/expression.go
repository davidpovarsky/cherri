/*
 * Copyright (c) Cherri
 */

package shortcutdebug

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"unicode"
)

type expressionParser struct {
	text  []rune
	at    int
	depth int
}

func evaluateExpression(text string) (float64, error) {
	var parser = &expressionParser{text: []rune(text)}
	var value, err = parser.sum()
	if err != nil {
		return 0, err
	}
	parser.space()
	if parser.at < len(parser.text) {
		return 0, fmt.Errorf("unexpected %q", string(parser.text[parser.at]))
	}
	return value, nil
}

func (p *expressionParser) space() {
	for p.at < len(p.text) && unicode.IsSpace(p.text[p.at]) {
		p.at++
	}
}

func (p *expressionParser) take(symbols string) rune {
	p.space()
	if p.at < len(p.text) && strings.ContainsRune(symbols, p.text[p.at]) {
		p.at++
		return p.text[p.at-1]
	}
	return 0
}

func (p *expressionParser) sum() (float64, error) {
	var left, err = p.product()
	for err == nil {
		var operator = p.take("+-−")
		if operator == 0 {
			break
		}
		var right float64
		right, err = p.product()
		if operator == '+' {
			left += right
		} else {
			left -= right
		}
	}
	return left, err
}

func (p *expressionParser) product() (float64, error) {
	var left, err = p.unary()
	for err == nil {
		var operator = p.take("*×/÷%")
		if operator == 0 {
			break
		}
		var right float64
		right, err = p.unary()
		if err != nil {
			break
		}
		if operator == '*' || operator == '×' {
			left *= right
			continue
		}
		if right == 0 {
			return 0, fmt.Errorf("it divides by zero")
		}
		if operator == '%' {
			left = math.Mod(left, right)
		} else {
			left /= right
		}
	}
	return left, err
}

func (p *expressionParser) unary() (float64, error) {
	p.depth++
	defer func() { p.depth-- }()
	if p.depth > 200 {
		return 0, fmt.Errorf("it is nested too deeply")
	}
	if sign := p.take("+-−"); sign != 0 {
		var value, err = p.unary()
		if sign != '+' {
			value = -value
		}
		return value, err
	}
	var base, err = p.atom()
	if err != nil || p.take("^") == 0 {
		return base, err
	}
	var power, powerErr = p.unary()
	return math.Pow(base, power), powerErr
}

func (p *expressionParser) atom() (float64, error) {
	if p.take("(") != 0 {
		var value, err = p.sum()
		if err == nil && p.take(")") == 0 {
			err = fmt.Errorf("a closing parenthesis is missing")
		}
		return value, err
	}
	p.space()
	var start = p.at
	for p.at < len(p.text) && (unicode.IsDigit(p.text[p.at]) || p.text[p.at] == '.') {
		p.at++
	}
	if p.at > start {
		var value, err = strconv.ParseFloat(string(p.text[start:p.at]), 64)
		if err != nil {
			return 0, fmt.Errorf("%q is not a number", string(p.text[start:p.at]))
		}
		return value, nil
	}
	for p.at < len(p.text) && unicode.IsLetter(p.text[p.at]) {
		p.at++
	}
	var name = strings.ToLower(string(p.text[start:p.at]))
	switch name {
	case "":
		if p.at < len(p.text) {
			return 0, fmt.Errorf("unexpected %q", string(p.text[p.at]))
		}
		return 0, fmt.Errorf("it ends too early")
	case "pi", "π":
		return math.Pi, nil
	case "e":
		return math.E, nil
	}
	var function, known = map[string]func(float64) float64{"sqrt": math.Sqrt, "cbrt": math.Cbrt, "abs": math.Abs, "sin": math.Sin,
		"cos": math.Cos, "tan": math.Tan, "ln": math.Log, "log": math.Log10, "exp": math.Exp, "floor": math.Floor,
		"ceil": math.Ceil, "round": math.Round}[name]
	if !known {
		return 0, fmt.Errorf("%q is not a known function", name)
	}
	if p.take("(") == 0 {
		return 0, fmt.Errorf("%s needs parentheses", name)
	}
	var value, err = p.sum()
	if err == nil && p.take(")") == 0 {
		err = fmt.Errorf("a closing parenthesis is missing")
	}
	return function(value), err
}
