/*
 * Copyright (c) Cherri
 */

package main

import (
	"fmt"
	"reflect"
)

// scopeDebugLoopVariables gives the loops inside debug macros their real level.
// Shortcuts names loop values by nesting: "Repeat Item" is always the outermost
// loop and the next one is "Repeat Item 2". The macros are written as if they
// stood alone, so inside an author's loop, or in their own second loop, they
// read the wrong item and lost log labels, dates and exported entries.
//
// It runs last because the macro recognizers compare against the plain names.
func scopeDebugLoopVariables(actions []ShortcutAction) {
	var owned = func(index int) bool {
		return currentDebugInstrumentation.inlineIndices[index] || currentDebugInstrumentation.collectorIdxs[index]
	}
	var loops []bool // for each open loop, whether a debug macro owns it
	for index, action := range actions {
		var isLoop = action.WFWorkflowActionIdentifier == "is.workflow.actions.repeat.count" ||
			action.WFWorkflowActionIdentifier == "is.workflow.actions.repeat.each"
		var mode = fmt.Sprint(action.WFWorkflowActionParameters["WFControlFlowMode"])
		if isLoop && mode == "2" && len(loops) > 0 {
			loops = loops[:len(loops)-1]
		}
		var level = len(loops)
		if level > 1 && loops[level-1] && owned(index) {
			for key, value := range action.WFWorkflowActionParameters {
				action.WFWorkflowActionParameters[key] = scopeLoopVariable(value, level)
			}
		}
		if isLoop && mode == "0" {
			loops = append(loops, owned(index))
		}
	}
}

func scopeLoopVariable(value any, level int) any {
	if value == nil {
		return nil
	}
	return scopeLoopReflect(reflect.ValueOf(value), level).Interface()
}

// scopeLoopReflect copies what it changes: macro parameters may share values.
func scopeLoopReflect(value reflect.Value, level int) reflect.Value {
	var rename = func(name string) string {
		if name == "Repeat Item" || name == "Repeat Index" {
			return fmt.Sprintf("%s %d", name, level)
		}
		return name
	}
	switch value.Kind() {
	case reflect.Interface, reflect.Pointer:
		if value.IsNil() {
			return value
		}
		var inner = scopeLoopReflect(value.Elem(), level)
		var out = reflect.New(value.Type()).Elem()
		if value.Kind() == reflect.Pointer {
			out.Set(reflect.New(value.Type().Elem()))
			out.Elem().Set(inner)
		} else {
			out.Set(inner)
		}
		return out
	case reflect.Map:
		if value.IsNil() {
			return value
		}
		var out = reflect.MakeMapWithSize(value.Type(), value.Len())
		for _, key := range value.MapKeys() {
			var item = value.MapIndex(key)
			if key.Kind() == reflect.String && key.String() == "VariableName" {
				if name, ok := item.Interface().(string); ok {
					out.SetMapIndex(key, reflect.ValueOf(rename(name)))
					continue
				}
			}
			out.SetMapIndex(key, scopeLoopReflect(item, level))
		}
		return out
	case reflect.Slice:
		if value.IsNil() {
			return value
		}
		var out = reflect.MakeSlice(value.Type(), value.Len(), value.Len())
		for index := 0; index < value.Len(); index++ {
			out.Index(index).Set(scopeLoopReflect(value.Index(index), level))
		}
		return out
	case reflect.Struct:
		var out = reflect.New(value.Type()).Elem()
		out.Set(value)
		for index := 0; index < value.NumField(); index++ {
			if !out.Field(index).CanSet() {
				continue
			}
			if value.Type().Field(index).Name == "VariableName" && value.Field(index).Kind() == reflect.String {
				out.Field(index).SetString(rename(value.Field(index).String()))
				continue
			}
			out.Field(index).Set(scopeLoopReflect(value.Field(index), level))
		}
		return out
	}
	return value
}
