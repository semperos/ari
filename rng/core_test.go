package rng //nolint:testpackage // tests compare the unexported MT state with R's .Random.seed

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"runtime"
	"strconv"
	"strings"
	"testing"
)

// Reference values in testdata/ were produced by R 4.6.2 for x86-64
// (RNGkind "Mersenne-Twister", "Inversion") with sprintf("%a") so they are
// exact. R's normals differ in the last bit between architectures: arm64
// builds fuse a*b+c into one FMA instruction and x86-64 builds do not, and Go
// makes the same choice. So these tests run only on amd64, which is what CI
// uses. On an arm64 Mac, run them under Rosetta: GOARCH=amd64 go test ./rng/

func refSeeds() []int32 { return []int32{1234, 1, 42, -7, 0, 2147483647} }

func readLines(t *testing.T, name string) []string {
	t.Helper()
	if runtime.GOARCH != "amd64" {
		t.Skipf("R reference values are for amd64; run GOARCH=amd64 go test ./rng/")
	}
	f, err := os.Open("testdata/" + name)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var lines []string
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		lines = append(lines, sc.Text())
	}
	return lines
}

func parseF(t *testing.T, s string) float64 {
	t.Helper()
	if s == "-Inf" || s == "Inf" {
		return math.Inf(map[string]int{"-Inf": -1, "Inf": 1}[s])
	}
	x, err := strconv.ParseFloat(s, 64)
	if err != nil {
		t.Fatal(err)
	}
	return x
}

func TestSeedStateMatchesR(t *testing.T) {
	for _, s := range refSeeds() {
		var g MT
		g.Seed(s)
		for i, l := range readLines(t, fmt.Sprintf("state_%d.txt", s)) {
			want, _ := strconv.ParseInt(l, 10, 32)
			if got := int32(g.dummy[i]); int64(got) != want {
				t.Fatalf("seed %d: .Random.seed[%d] = %d, want %d", s, i+2, got, want)
			}
		}
	}
}

func TestDrawsMatchR(t *testing.T) {
	for _, kind := range []string{"runif", "rnorm"} {
		for _, s := range refSeeds() {
			var g MT
			g.Seed(s)
			draw := g.Unif
			if kind == "rnorm" {
				draw = g.Norm
			}
			for i, l := range readLines(t, fmt.Sprintf("%s_%d.txt", kind, s)) {
				if got, want := draw(), parseF(t, l); got != want {
					t.Fatalf("%s seed %d draw %d: got %v (%x), want %v (%x)", kind, s, i+1, got, got, want, want)
				}
			}
		}
	}
}

func TestQnormMatchesR(t *testing.T) {
	bad := 0
	lines := readLines(t, "qnorm.txt")
	for _, l := range lines {
		f := strings.Fields(l)
		p, want := parseF(t, f[0]), parseF(t, f[1])
		if got := Qnorm(p); got != want {
			if bad < 10 {
				t.Errorf("qnorm(%x) = %x, want %x", p, got, want)
			}
			bad++
		}
	}
	if bad > 0 {
		t.Errorf("%d/%d qnorm values differ", bad, len(lines))
	}
}

// Mirrors the R calls in the comments, including recycled parameter vectors
// and the degenerate sd==0 / min==max cases, which consume no draws.
func TestParameterisedDrawsMatchR(t *testing.T) {
	cases := []struct {
		file string
		f    func(g *MT) []float64
	}{
		// set.seed(1234); c(rnorm(10,3,0.1), rnorm(10,mean=1:10,sd=c(0.5,2)), rnorm(3,5,0), rnorm(2))
		{"rnorm_meansd.txt", func(g *MT) []float64 {
			var r []float64
			for i := 0; i < 10; i++ {
				r = append(r, g.Rnorm(3, 0.1))
			}
			for i := 0; i < 10; i++ {
				r = append(r, g.Rnorm(float64(i+1), []float64{0.5, 2}[i%2]))
			}
			for i := 0; i < 3; i++ {
				r = append(r, g.Rnorm(5, 0))
			}
			return append(r, g.Rnorm(0, 1), g.Rnorm(0, 1))
		}},
		// set.seed(1234); c(runif(10,3,7.5), runif(10,min=-(1:5),max=c(2,2.5)), runif(3,2,2), runif(2))
		{"runif_minmax.txt", func(g *MT) []float64 {
			var r []float64
			for i := 0; i < 10; i++ {
				r = append(r, g.Runif(3, 7.5))
			}
			for i := 0; i < 10; i++ {
				r = append(r, g.Runif(-float64(i%5+1), []float64{2, 2.5}[i%2]))
			}
			for i := 0; i < 3; i++ {
				r = append(r, g.Runif(2, 2))
			}
			return append(r, g.Runif(0, 1), g.Runif(0, 1))
		}},
	}
	for _, c := range cases {
		var g MT
		g.Seed(1234)
		got := c.f(&g)
		want := readLines(t, c.file)
		if len(got) != len(want) {
			t.Fatalf("%s: %d values, want %d", c.file, len(got), len(want))
		}
		for i, l := range want {
			if w := parseF(t, l); got[i] != w {
				t.Errorf("%s[%d] = %x, want %x", c.file, i, got[i], w)
			}
		}
	}
}
