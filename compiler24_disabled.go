//go:build !ios && !cherri24

package main

import "errors"

func runCompiler24(string) ([]byte, error) {
	return nil, errors.New("This build does not embed Cherri 2.4. Use the paired CLI.")
}
