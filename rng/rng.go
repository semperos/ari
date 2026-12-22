// Package rng provides Goal bindings for an R-compatible random number
// generator: R's default "Mersenne-Twister" uniform generator with
// "Inversion" normals, seeded exactly like set.seed. With the same seed, draws
// are bit-for-bit identical to R's (checked against R 4.6.2).
//
// Import registers rng.* verbs into a Goal context. Call it as:
//
//	rng.Import(ctx, "")
//
// # Verb summary
//
//	rng.seed i            – like set.seed(i); returns i
//	rng.runif i           – like runif(i): i uniform draws in (0,1)
//	rng.runif[i;min;max]  – like runif(i,min,max) (min/max atoms or recycled lists)
//	rng.rnorm i           – like rnorm(i): i standard normal draws
//	rng.rnorm[i;mean;sd]  – like rnorm(i,mean,sd) (mean/sd atoms or recycled lists)
//	rng.qnorm p           – like qnorm(p): standard normal quantiles
//	rng.state 0           – like .Random.seed[-1]: generator state (625 ints)
//
// The generator state is per Goal context and independent of Goal's own
// rt.seed / ? generator. Before any rng.seed it is seeded from the clock.
package rng

import (
	"math"
	"time"

	goal "codeberg.org/anaseto/goal"
)

// Import registers all rng.* verbs into ctx.
func Import(ctx *goal.Context, pfx string) {
	ctx.RegisterExtension("rng", "")
	if pfx != "" {
		pfx += "."
	}
	g := &MT{}
	g.Seed(int32(time.Now().UnixNano())) //nolint:gosec // truncation is fine for a clock seed

	reg := func(name string, f goal.VariadicFunc) {
		fullname := pfx + name
		v := ctx.RegisterMonad("."+fullname, f)
		ctx.AssignGlobal(fullname, v)
	}
	reg("rng.seed", func(_ *goal.Context, args []goal.V) goal.V {
		if len(args) != 1 || !args[0].IsI() {
			return goal.Panicf("rng.seed i : expected one integer argument")
		}
		i := args[0].I()
		if i < math.MinInt32 || i > math.MaxInt32 {
			return goal.Panicf("rng.seed i : seed out of 32-bit range (%d)", i)
		}
		g.Seed(int32(i))
		return args[0]
	})
	reg("rng.runif", draws("rng.runif", "min", "max", 0, 1, g.Runif))
	reg("rng.rnorm", draws("rng.rnorm", "mean", "sd", 0, 1, g.Rnorm))
	reg("rng.qnorm", goal.MonadicFloatFunc("rng.qnorm", Qnorm))
	reg("rng.state", func(_ *goal.Context, _ []goal.V) goal.V {
		st := make([]int64, len(g.dummy))
		for i, u := range g.dummy {
			st[i] = int64(int32(u)) //nolint:gosec // .Random.seed shows the words as signed ints
		}
		return goal.NewAI(st)
	})
}

// draws builds rng.runif / rng.rnorm: f[i] or f[i;a;b], where a and b are
// numeric atoms or lists recycled like R's do_random2.
func draws(name, an, bn string, a0, b0 float64, f func(a, b float64) float64) goal.VariadicFunc {
	usage := name + "[i;" + an + ";" + bn + "]"
	return func(_ *goal.Context, args []goal.V) goal.V {
		// Goal passes arguments in reverse order.
		var n goal.V
		as, bs := []float64{a0}, []float64{b0}
		switch len(args) {
		case 1:
			n = args[0]
		case 3:
			n = args[2]
			var ok bool
			if as, ok = floats(args[1]); !ok {
				return goal.Panicf("%s : %s must be numeric, got %q", usage, an, args[1].Type())
			}
			if bs, ok = floats(args[0]); !ok {
				return goal.Panicf("%s : %s must be numeric, got %q", usage, bn, args[0].Type())
			}
			if len(as) == 0 || len(bs) == 0 {
				return goal.Panicf("%s : empty %s or %s", usage, an, bn)
			}
		default:
			return goal.Panicf("%s : expected 1 or 3 arguments, got %d", usage, len(args))
		}
		if !n.IsI() || n.I() < 0 {
			return goal.Panicf("%s : i must be a non-negative integer, got %q", usage, n.Type())
		}
		r := make([]float64, n.I())
		for i := range r {
			r[i] = f(as[i%len(as)], bs[i%len(bs)])
		}
		return goal.NewAF(r)
	}
}

func floats(x goal.V) ([]float64, bool) {
	switch {
	case x.IsI():
		return []float64{float64(x.I())}, true
	case x.IsF():
		return []float64{x.F()}, true
	}
	if xv, ok := x.BV().(goal.ArrayN); ok {
		r := make([]float64, xv.Len())
		for i := range r {
			r[i] = xv.AtF(i)
		}
		return r, true
	}
	return nil, false
}
