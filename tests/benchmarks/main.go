// Command benchmarks compares two sequential Go benchmark runs.
package main

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

type samples map[string][3][]float64

var namePattern = regexp.MustCompile(`^(Benchmark\S+)-\d+\s+`)
var values = regexp.MustCompile(`\s+\d+\s+([\d.]+) ns/op.*?\s+(\d+) B/op\s+(\d+) allocs/op`)

func parse(r io.Reader) (samples, error) {
	s := bufio.NewScanner(r)
	data := samples{}
	var name string
	for s.Scan() {
		line := s.Text()
		// Setup logs may separate the benchmark name from its measurements.
		if m := namePattern.FindStringSubmatch(line); m != nil {
			if name != "" {
				return nil, fmt.Errorf("missing measurements for %s", name)
			}
			name = m[1]
		}
		if m := values.FindStringSubmatch(line); m != nil && name != "" {
			row := data[name]
			for i, v := range m[1:] {
				n, err := strconv.ParseFloat(v, 64)
				if err != nil {
					return nil, err
				}
				row[i] = append(row[i], n)
			}
			data[name] = row
			name = ""
		}
	}
	if err := s.Err(); err != nil {
		return nil, err
	}
	if name != "" || len(data) == 0 {
		return nil, fmt.Errorf("incomplete benchmark output")
	}
	for k, v := range data {
		if len(v[0]) != 5 {
			return nil, fmt.Errorf("%s: expected five samples, got %d", k, len(v[0]))
		}
	}
	return data, nil
}

func read(path string) samples {
	f, err := os.Open(path)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	data, err := parse(f)
	if err != nil {
		log.Fatal(path, ": ", err)
	}
	return data
}
func median(s []float64) float64 { slices.Sort(s); return s[len(s)/2] }
func change(a, b float64) string {
	delta := "0%"
	if a != 0 {
		delta = fmt.Sprintf("%+.1f%%", 100*(b-a)/a)
	} else if b > 0 {
		delta = "from zero"
	}
	if b-a > a/10 {
		delta += " ⚠"
	}
	return fmt.Sprintf("%g → %g (%s)", a, b, delta)
}

func main() {
	if len(os.Args) != 3 {
		log.Fatal("usage: benchmarks base.txt candidate.txt")
	}
	base, current := read(os.Args[1]), read(os.Args[2])
	var names []string
	for k := range base {
		names = append(names, k)
	}
	for k := range current {
		if _, ok := base[k]; !ok {
			names = append(names, k)
		}
	}
	slices.Sort(names)
	fmt.Println("Median of five runs. ⚠ indicates an increase above 10%.")
	fmt.Println("\nBenchmark | ns/op | B/op | allocs/op\n---|---|---|---")
	for _, k := range names {
		a, old := base[k]
		b, newCase := current[k]
		fmt.Print(strings.ReplaceAll(k, "|", "\\|"))
		switch {
		case !old:
			fmt.Print(" | Added | — | —")
		case !newCase:
			fmt.Print(" | Removed | — | —")
		default:
			for i := range a {
				fmt.Print(" | ", change(median(a[i]), median(b[i])))
			}
		}
		fmt.Println()
	}
}
