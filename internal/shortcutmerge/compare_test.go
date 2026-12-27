package shortcutmerge

import (
	"slices"
	"strings"
	"testing"
)

func TestCompareAligned(t *testing.T) {
	var a = doc("A", literal("A", "first"), literal("B", "second"), display(output("A")), stop("old"), marker("removed"))
	var b = doc("B", literal("Y", "second"), literal("X", "first"), display(output("X")), stop("new"), set("added"))
	var c, err = Compare(a.Root, b.Root)
	if err != nil || len(c.OnlyA) != 1 || c.OnlyA[0].A != 5 || len(c.OnlyB) != 1 || c.OnlyB[0].B != 5 || len(c.Changed) != 1 || c.Changed[0].A != 4 || len(c.Moved) != 1 {
		t.Fatalf("%v %v", err, c)
	}
	obj(list(b.Root[actions])[2])[params] = dict{"Text": output("Y")}
	c, err = Compare(a.Root, b.Root)
	if err != nil || len(c.Changed) != 2 || c.Changed[0].A != 3 {
		t.Fatalf("reference retargeting lost: %v %v", err, c)
	}
}

func TestCompareRenamingAndDuplicates(t *testing.T) {
	var makeDoc = func(g, id string) Input {
		return doc("D", action(prefix+"repeat.count", dict{group: g, "WFControlFlowMode": 0, "WFRepeatCount": 2}), literal(id, "same"), display(token("🍒", output(id))), action(prefix+"repeat.count", dict{group: g, "WFControlFlowMode": 2}))
	}
	var a, b = makeDoc("left", "X"), makeDoc("right", "Y")
	b.Root[actions] = slices.Insert(list(b.Root[actions]), 0, any(marker("added")))
	var c, err = Compare(a.Root, b.Root)
	if err != nil || len(c.OnlyB) != 1 || len(c.Moved)+len(c.Changed)+len(c.OnlyA) != 0 {
		t.Fatal(c, err)
	}
	a = doc("A", literal("A", "same"), literal("B", "same"), literal("C", "remove"))
	b = doc("B", literal("X", "same"), literal("Y", "remove"))
	c, err = Compare(a.Root, b.Root)
	if err != nil || len(c.OnlyA) != 1 || c.OnlyA[0].A != 2 || len(c.Moved)+len(c.Changed)+len(c.OnlyB) != 0 {
		t.Fatal(c, err)
	}
}

func TestCompareTypedAndRedacted(t *testing.T) {
	var a = doc("A", action("app.example.Intent", dict{"blob": []byte{1}, "value": true}), stop("sk-syntheticPrivateValue12345678"))
	var b = doc("B", action("app.example.Intent", dict{"blob": []byte{1}, "value": 1}), stop("new"))
	var c, err = Compare(a.Root, b.Root)
	if err != nil || len(c.Changed) != 2 || strings.Contains(c.String(), "syntheticPrivate") {
		t.Fatal(c, err)
	}
}

func TestCompareOptionalProducerID(t *testing.T) {
	var left = doc("A", literal("X", "hello"))
	var right = doc("B", action(text, dict{"WFTextActionText": "hello"}))
	var c, err = Compare(left.Root, right.Root)
	if err != nil || len(c.Changed)+len(c.Moved)+len(c.OnlyA)+len(c.OnlyB) != 0 {
		t.Fatal(c, err)
	}
	if obj(obj(list(right.Root[actions])[0])[params])["UUID"] != nil {
		t.Fatal("comparison changed source")
	}
}
