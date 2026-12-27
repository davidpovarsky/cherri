package migrate

import (
	"fmt"
	"regexp"
	"strings"
)

// ExpandForOne uses the Legacy scanner so an include in a comment or a
// quoted payload can never cause a file read.
func ExpandForOne(text string, read func(string, int) (string, error)) (string, error) {
	tokens, diags := scanMigrationLexemes(text)
	if len(diags) > 0 {
		return "", fmt.Errorf("%s", diags[0])
	}
	var b strings.Builder
	last := 0
	for _, tok := range tokens {
		if tok.kind != "directive" {
			continue
		}
		fields := strings.Fields(tok.text)
		if len(fields) < 2 || fields[0] != "#include" {
			continue
		}
		path, _, ok := strings.Cut(strings.TrimPrefix(strings.TrimSpace(tok.text[len("#include"):]), "'"), "'")
		if !ok || strings.HasPrefix(path, "actions/") || path == "stdfunc" || path == "stdlib" {
			continue
		}
		content, err := read(path, 1+strings.Count(text[:tok.start], "\n"))
		if err != nil {
			return "", err
		}
		b.WriteString(text[last:tok.start])
		b.WriteString(content)
		last = tok.end
	}
	b.WriteString(text[last:])
	return b.String(), nil
}

var classicPair = regexp.MustCompile(`(\bfor[ \t]+)([\pL_][\pL\pN_]*)[ \t]*,[ \t]*([\pL_][\pL\pN_]*)[ \t]+in[ \t]+`)

// A declaration immediately followed by initialization becomes one binding.
// Empty containers still need a contextual type.
func combineInitializer(lines []string, i int, name string) bool {
	if i+1 >= len(lines) || !strings.HasPrefix(strings.TrimSpace(lines[i+1]), "@"+name+" =") {
		return false
	}
	lines[i] = ""
	switch strings.TrimSpace(strings.SplitN(lines[i+1], "=", 2)[1]) {
	case "[]":
		lines[i+1] = strings.Replace(lines[i+1], "@"+name, "var "+name+": List<AnyContent>", 1)
	case "{}":
		lines[i+1] = strings.Replace(lines[i+1], "@"+name, "var "+name+": Map<Text, AnyContent>", 1)
	}
	return true
}

// Header generation gathers directives from different source lines. Keep
// their locations separate from the body, including synthetic menu braces.
func headerLines(header string, directives []migrationDirective) []int {
	byName := map[string][]int{}
	for _, d := range directives {
		parts := strings.Fields(d.text)
		if len(parts) < 2 {
			continue
		}
		key := parts[0]
		if key == "#define" {
			key = parts[1]
		}
		byName[key] = append(byName[key], d.line)
	}
	var result []int
	last := 1
	for _, line := range strings.SplitAfter(header, "\n") {
		if line == "" {
			continue
		}
		if fields := strings.Fields(line); len(fields) > 0 {
			key := strings.TrimSuffix(fields[0], ":")
			switch key {
			case "shortcut":
				key = "name"
			case "setup":
				key = "#question"
			case "trigger":
				key = "#trigger"
			case "let":
				key = "#ref"
			case "import":
				key = "#include"
			}
			if lines := byName[key]; len(lines) > 0 {
				last = lines[0]
				byName[key] = lines[1:]
			}
		}
		result = append(result, last)
	}
	return result
}
