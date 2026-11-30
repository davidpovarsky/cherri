package plist

import (
	"encoding/binary"
	"math"
	"testing"
	"time"
)

func TestBinaryDatePrecision(t *testing.T) {
	for _, date := range []time.Time{
		time.Date(1, time.January, 1, 0, 0, 0, 250000000, time.UTC),
		time.Date(1969, time.December, 31, 23, 59, 59, 875000000, time.UTC),
		time.Date(2001, time.January, 1, 0, 0, 0, 1, time.UTC),
		time.Date(2026, time.November, 30, 6, 30, 15, 250000000, time.UTC),
		time.Date(2500, time.January, 1, 0, 0, 0, 250000000, time.UTC),
		time.Date(4001, time.January, 1, 0, 0, 0, 125000000, time.UTC),
	} {
		t.Run(date.Format(time.RFC3339Nano), func(t *testing.T) {
			encoded, err := Marshal(date, BinaryFormat)
			if err != nil {
				t.Fatal(err)
			}
			var decoded time.Time
			if _, err := Unmarshal(encoded, &decoded); err != nil {
				t.Fatal(err)
			}
			if !date.Equal(decoded) {
				t.Fatalf("native Date changed: %s -> %s", date.Format(time.RFC3339Nano), decoded.Format(time.RFC3339Nano))
			}
		})
	}
}

func TestBinaryDateRejectsMalformedInstant(t *testing.T) {
	original, err := Marshal(time.Date(2001, time.January, 1, 0, 0, 0, 0, time.UTC), BinaryFormat)
	if err != nil {
		t.Fatal(err)
	}
	if len(original) < 17 || string(original[:8]) != "bplist00" || original[8] != 0x33 {
		t.Fatal("expected one native Date object")
	}
	for _, specimen := range []struct {
		name  string
		value float64
	}{
		{"nan", math.NaN()},
		{"positive_infinity", math.Inf(1)},
		{"negative_infinity", math.Inf(-1)},
		{"positive_integer_overflow", 9223372036854775808.0},
		{"negative_integer_overflow", -18446744073709551616.0},
		{"epoch_addition_overflow", math.Nextafter(9223372036854775808.0, 0)},
	} {
		t.Run(specimen.name, func(t *testing.T) {
			data := append([]byte(nil), original...)
			binary.BigEndian.PutUint64(data[9:17], math.Float64bits(specimen.value))
			var decoded time.Time
			if _, err := Unmarshal(data, &decoded); err == nil {
				t.Fatalf("malformed native Date became an instant: %v", decoded)
			}
		})
	}
}

func TestBinaryDateRejectsEpochSubtractionOverflow(t *testing.T) {
	invalid := time.Unix(-9223372036854775808, 0)
	if _, err := Marshal(invalid, BinaryFormat); err == nil {
		t.Fatal("Date outside the supported binary epoch range was encoded")
	}
}
