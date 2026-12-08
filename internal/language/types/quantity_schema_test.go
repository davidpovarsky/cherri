package types

import "testing"

func TestGenericQuantityCanonicalName(t *testing.T) {
	var quantity = QuantityType{}
	if quantity.Name() != "Quantity" || quantity.String() != "Quantity" {
		t.Fatalf("generic quantity must have a usable canonical name, got %q", quantity.Name())
	}
	var parsed, ok = ParseNamedType(quantity.Name())
	if !ok || !parsed.Equals(quantity) {
		t.Fatalf("canonical quantity name cannot be resolved: %v, %t", parsed, ok)
	}
	if quantity.Kind() != KindQuantity {
		t.Fatalf("quantity kind changed: %v", quantity.Kind())
	}
}

func TestQuantityFamilyIsolation(t *testing.T) {
	var families = []string{"", "duration", "length", "mass"}
	for _, family := range families {
		t.Run("family="+family, func(t *testing.T) {
			var quantity = QuantityType{UnitFamily: family}
			if family != "" && quantity.Name() != "Quantity<"+family+">" {
				t.Fatalf("named family changed: %q", quantity.Name())
			}
			for _, other := range families {
				var target = QuantityType{UnitFamily: other}
				if quantity.Equals(target) != (family == other) || quantity.AssignableTo(target) != (family == other) {
					t.Fatalf("family isolation changed: %q -> %q", family, other)
				}
			}
			for _, target := range []Type{Unknown, AnyContent} {
				if !quantity.AssignableTo(target) {
					t.Fatalf("existing broad target rejected: %s -> %s", quantity, target)
				}
			}
			for _, target := range []Type{Text, Number, Bool, Date, NewList(Number), NewMap(Text, Number)} {
				if quantity.AssignableTo(target) || target.AssignableTo(quantity) {
					t.Fatalf("quantity acquired an unrelated conversion: %s <-> %s", quantity, target)
				}
			}
		})
	}
}
