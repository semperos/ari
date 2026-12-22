//nolint:mnd // MT, AS241 and asymptotic constants are transcribed verbatim from R's C sources.
package rng

import "math"

// Ported from R 4.6.2: src/main/RNG.c (Mersenne-Twister, RNG_Init, fixup),
// src/nmath/snorm.c (INVERSION), src/nmath/qnorm.c (qnorm5, AS241).

const (
	mtN       = 624
	mtM       = 397
	matrixA   = 0x9908b0df
	upperMask = 0x80000000
	lowerMask = 0x7fffffff
	i2_32m1   = 2.328306437080797e-10 // 1/(2^32 - 1)
	big27     = 134217728             // 2^27
)

// MT is R's default "Mersenne-Twister" uniform generator.
// dummy[0] is mti and dummy[1:] is the state, as in R's .Random.seed[-1].
type MT struct {
	dummy [mtN + 1]uint32
}

// Seed mimics set.seed(seed) for kind "Mersenne-Twister" (RNG_Init in RNG.c).
func (g *MT) Seed(seed int32) {
	s := uint32(seed) //nolint:gosec // R reinterprets the int seed as unsigned
	for j := 0; j < 50; j++ {
		s = 69069*s + 1
	}
	for j := range g.dummy {
		s = 69069*s + 1
		g.dummy[j] = s
	}
	g.dummy[0] = mtN // FixupSeeds(kind, initial=1)
}

func (g *MT) genrand() float64 {
	mt := g.dummy[1:]
	mti := int(g.dummy[0])
	if mti >= mtN {
		if mti == mtN+1 {
			g.sgenrand(4357)
		}
		var mag01 = [2]uint32{0, matrixA}
		kk := 0
		for ; kk < mtN-mtM; kk++ {
			y := (mt[kk] & upperMask) | (mt[kk+1] & lowerMask)
			mt[kk] = mt[kk+mtM] ^ (y >> 1) ^ mag01[y&1]
		}
		for ; kk < mtN-1; kk++ {
			y := (mt[kk] & upperMask) | (mt[kk+1] & lowerMask)
			mt[kk] = mt[kk+(mtM-mtN)] ^ (y >> 1) ^ mag01[y&1]
		}
		y := (mt[mtN-1] & upperMask) | (mt[0] & lowerMask)
		mt[mtN-1] = mt[mtM-1] ^ (y >> 1) ^ mag01[y&1]
		mti = 0
	}
	y := mt[mti]
	mti++
	y ^= y >> 11
	y ^= (y << 7) & 0x9d2c5680
	y ^= (y << 15) & 0xefc60000
	y ^= y >> 18
	g.dummy[0] = uint32(mti)
	return float64(y) * 2.3283064365386963e-10
}

func (g *MT) sgenrand(seed uint32) {
	mt := g.dummy[1:]
	for i := 0; i < mtN; i++ {
		mt[i] = seed & 0xffff0000
		seed = 69069*seed + 1
		mt[i] |= (seed & 0xffff0000) >> 16
		seed = 69069*seed + 1
	}
	g.dummy[0] = mtN
}

// Unif mimics unif_rand(): a draw in (0,1).
func (g *MT) Unif() float64 {
	x := g.genrand()
	if x <= 0 {
		return 0.5 * i2_32m1
	}
	if 1-x <= 0 {
		return 1 - 0.5*i2_32m1
	}
	return x
}

// Norm mimics norm_rand() with normal kind "Inversion".
func (g *MT) Norm() float64 {
	u := g.Unif()
	u = float64(int32(big27*u)) + g.Unif()
	return Qnorm(u / big27)
}

// Qnorm mimics qnorm(p, 0, 1, lower.tail=TRUE, log.p=FALSE).
func Qnorm(p float64) float64 {
	switch {
	case math.IsNaN(p):
		return p
	case p < 0 || p > 1:
		return math.NaN()
	case p == 0:
		return math.Inf(-1)
	case p == 1:
		return math.Inf(1)
	}
	q := p - 0.5
	var r, val float64
	if math.Abs(q) <= .425 {
		r = .180625 - q*q
		val = q * (((((((r*2509.0809287301226727+
			33430.575583588128105)*r+67265.770927008700853)*r+
			45921.953931549871457)*r+13731.693765509461125)*r+
			1971.5909503065514427)*r+133.14166789178437745)*r +
			3.387132872796366608) /
			(((((((r*5226.495278852854561+
				28729.085735721942674)*r+39307.89580009271061)*r+
				21213.794301586595867)*r+5394.1960214247511077)*r+
				687.1870074920579083)*r+42.313330701600911252)*r + 1.)
		return val
	}
	var lp float64
	if q > 0 {
		lp = crLog(0.5 - p + 0.5) // R_DT_CIv(p)
	} else {
		lp = crLog(p)
	}
	r = math.Sqrt(-lp)
	switch {
	case r <= 5.:
		r += -1.6
		val = (((((((r*7.7454501427834140764e-4+
			.0227238449892691845833)*r+.24178072517745061177)*
			r+1.27045825245236838258)*r+
			3.64784832476320460504)*r+5.7694972214606914055)*
			r+4.6303378461565452959)*r +
			1.42343711074968357734) /
			(((((((r*
				1.05075007164441684324e-9+5.475938084995344946e-4)*
				r+.0151986665636164571966)*r+
				.14810397642748007459)*r+.68976733498510000455)*
				r+1.6763848301838038494)*r+
				2.05319162663775882187)*r + 1.)
	case r <= 27:
		r += -5.
		val = (((((((r*2.01033439929228813265e-7+
			2.71155556874348757815e-5)*r+
			.0012426609473880784386)*r+.026532189526576123093)*
			r+.29656057182850489123)*r+
			1.7848265399172913358)*r+5.4637849111641143699)*
			r + 6.6579046435011037772) /
			(((((((r*
				2.04426310338993978564e-15+1.4215117583164458887e-7)*
				r+1.8463183175100546818e-5)*r+
				7.868691311456132591e-4)*r+.0148753612908506148525)*
				r+.13692988092273580531)*r+
				.59983220655588793769)*r + 1.)
	case r >= 6.4e8:
		val = r * math.Sqrt2
	default:
		val = qnormTail(lp, r)
	}
	if q < 0 {
		val = -val
	}
	return val
}

// qnormTail is qnorm5's asymptotic expansion for r > 27, where r = sqrt(-lp).
func qnormTail(lp, r float64) float64 {
	// R nests these refinements; each applies only below its threshold.
	s2 := -math.Ldexp(lp, 1)
	x2 := s2 - math.Log(2*math.Pi*s2)
	if r >= 36000. {
		return math.Sqrt(x2)
	}
	x2 = s2 - math.Log(2*math.Pi*x2) - 2./(2.+x2)
	if r >= 840. {
		return math.Sqrt(x2)
	}
	x2 = s2 - math.Log(2*math.Pi*x2) + 2*math.Log1p(-(1-1/(4+x2))/(2.+x2))
	if r >= 109. {
		return math.Sqrt(x2)
	}
	x2 = s2 - math.Log(2*math.Pi*x2) +
		2*math.Log1p(-(1-(1-5/(6+x2))/(4.+x2))/(2.+x2))
	if r >= 55. {
		return math.Sqrt(x2)
	}
	x2 = s2 - math.Log(2*math.Pi*x2) +
		2*math.Log1p(-(1-(1-(5-9/(8.+x2))/(6.+x2))/(4.+x2))/(2.+x2))
	return math.Sqrt(x2)
}

// Rnorm mimics R's rnorm(mu, sigma) for one draw (src/nmath/rnorm.c).
func (g *MT) Rnorm(mu, sigma float64) float64 {
	if math.IsNaN(mu) || math.IsInf(sigma, 0) || sigma < 0 {
		return math.NaN()
	}
	if sigma == 0 || math.IsInf(mu, 0) {
		return mu // no draw consumed
	}
	return mu + sigma*g.Norm()
}

// Runif mimics R's runif(a, b) for one draw (src/nmath/runif.c).
func (g *MT) Runif(a, b float64) float64 {
	if math.IsInf(a, 0) || math.IsNaN(a) || math.IsInf(b, 0) || math.IsNaN(b) || b < a {
		return math.NaN()
	}
	if a == b {
		return a // no draw consumed
	}
	u := g.Unif()
	for u <= 0 || u >= 1 {
		u = g.Unif()
	}
	return a + (b-a)*u
}
