//go:build !wasip1

package main

import _ "modernc.org/sqlite"

func compileEmbedded() bool { return false }
