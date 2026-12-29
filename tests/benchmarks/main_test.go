package main

import (
	"strings"
	"testing"
)

func TestSamples(t *testing.T) {
	input := "BenchmarkAPI/hello-4   configuration log\n  10  2.3 ns/op  10 B/op  0 allocs/op\n"
	if _, err := parse(strings.NewReader(input)); err == nil {
		t.Fatal("accepted incomplete run")
	}
	data, err := parse(strings.NewReader(strings.Repeat(input, 5)))
	if err != nil || data["BenchmarkAPI/hello"][0][0] != 2.3 {
		t.Fatal(data, err)
	}
}
func TestChange(t *testing.T) {
	for _, c := range []struct {
		a, b float64
		warn bool
	}{{100, 110, false}, {100, 111, true}, {0, 1, true}, {0, 0, false}, {10, 9, false}} {
		if strings.Contains(change(c.a, c.b), "⚠") != c.warn {
			t.Error(c)
		}
	}
	if median([]float64{10, 1, 5, 4, 100}) != 5 {
		t.Fatal("incorrect median")
	}
}
