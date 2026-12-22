package rng

import (
	"math"
	"math/big"
)

// crLog returns ln(x) correctly rounded to float64, for finite x > 0.
//
// R calls the platform libm log, which (macOS, glibc) returns the correctly
// rounded result; Go's math.Log is sometimes 1 ulp off, which changes the
// last bits of qnorm in its tail branch. We compute with 128-bit math/big and
// round once.
func crLog(x float64) float64 {
	m, e := math.Frexp(x) // x = m * 2^e, m in [0.5, 1)
	if m < math.Sqrt2/2 {
		m *= 2
		e--
	}
	// ln(m) = 2*atanh(z), z = (m-1)/(m+1), |z| <= 0.172
	mb := newBig(m)
	z := newBig(0).Quo(newBig(0).Sub(mb, newBig(1)), newBig(0).Add(mb, newBig(1)))
	z2 := newBig(0).Mul(z, z)
	sum := newBig(0).Set(z)
	pow := newBig(0).Set(z)
	t := newBig(0)
	for k := int64(3); pow.Sign() != 0; k += 2 {
		pow.Mul(pow, z2)
		t.Quo(pow, newBig(float64(k)))
		sum.Add(sum, t)
		if t.Sign() == 0 || t.MantExp(nil)-sum.MantExp(nil) < -bigPrec-2 {
			break
		}
	}
	sum.Mul(sum, newBig(2))
	sum.Add(sum, newBig(0).Mul(ln2(), newBig(float64(e))))
	f, _ := sum.Float64()
	return f
}

const bigPrec = 128

const decimal = 10

const ln2Digits = "0.69314718055994530941723212145817656807550013436025525412068000949" +
	"3393621969694715605863326996418687542"

func ln2() *big.Float {
	f, _, _ := big.ParseFloat(ln2Digits, decimal, bigPrec, big.ToNearestEven)
	return f
}

func newBig(x float64) *big.Float {
	return new(big.Float).SetPrec(bigPrec).SetMode(big.ToNearestEven).SetFloat64(x)
}
