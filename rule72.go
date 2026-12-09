// Package rule72 implements Rule-of-72 arithmetic for FIRE planning.
//
// The rule of 72 estimates doubling time: at r percent per year, money
// doubles in roughly 72/r years. These functions invert that estimate and
// chain it: how many doublings a target multiple needs, what fees and
// inflation do to the timeline, and the year the target actually arrives.
package rule72

import "errors"

var (
	ErrZeroRate    = errors.New("rule72: rate must be nonzero")
	ErrNegative    = errors.New("rule72: input must be nonnegative")
	ErrNonPositive = errors.New("rule72: multiple must be positive")
)

// DoublingYears estimates the years one doubling takes at rate r percent.
// Returns 72/r, the classic Rule-of-72 estimate.
func DoublingYears(r float64) (float64, error) {
	if r == 0 {
		return 0, ErrZeroRate
	}
	if r < 0 {
		return 0, ErrNegative
	}
	return 72.0 / r, nil
}

// DoublingsTo returns how many doublings turn 1x into multx.
// 25x (the "25 times expenses" FIRE target) needs log2(25) ≈ 4.64.
func DoublingsTo(mult float64) (float64, error) {
	if mult <= 0 {
		return 0, ErrNonPositive
	}
	ln2 := 0.6931471805599453
	return ln(mult) / ln2, nil
}

// FeeDragYears returns the extra years fee drag adds across n doublings
// when a fee of f percentage points shaves the compounding rate.
// At 1 point of drag that is about 1.3 extra years per doubling.
func FeeDragYears(n, r, f float64) (float64, error) {
	if r <= 0 {
		return 0, ErrNonPositive
	}
	if f < 0 || n < 0 {
		return 0, ErrNegative
	}
	with, err1 := DoublingYears(r)
	without, err2 := DoublingYears(r - f)
	if err1 != nil {
		return 0, err1
	}
	if err2 != nil {
		return 0, ErrZeroRate
	}
	return (without - with) * n, nil
}

// InflationDoubleYears returns the years for a 2x target multiple at
// inflation rate i percent: prices double in 72/i years, so a fixed
// spending target doubles too. At 3% that is 24 years.
func InflationDoubleYears(i float64) (float64, error) {
	if i <= 0 {
		return 0, ErrNonPositive
	}
	return 72.0 / i, nil
}

// YearsTo chains the estimate: years for a nominal rate r percent, after
// subtracting fee drag f points, to grow a portfolio by the multiple mult.
func YearsTo(r, f, mult float64) (float64, error) {
	n, err := DoublingsTo(mult)
	if err != nil {
		return 0, err
	}
	base, err := DoublingYears(r - f)
	if err != nil {
		return 0, err
	}
	return base * n, nil
}

func ln(x float64) float64 {
	// log via the standard library would drag in math; the identity
	// implemented here keeps the package dependency-free for embedders.
	// Range-reduce then series: ln(x) = ln(m) + 2^k * ln(2).
	if x <= 0 {
		return 0
	}
	m := x
	k := 0
	for m > 2 {
		m /= 2
		k++
	}
	for m < 1 {
		m *= 2
		k--
	}
	// atanh series on (m-1)/(m+1), converges fast in [0.5, 2]
	t := (m - 1) / (m + 1)
	t2 := t * t
	sum := 0.0
	term := t
	for i := 1; i <= 25; i += 2 {
		sum += term / float64(i)
		term *= t2
	}
	return 2*sum + float64(k)*0.6931471805599453
}
