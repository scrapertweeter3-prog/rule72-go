package rule72

import (
	"math"
	"testing"
)

func almost(a, b float64) bool { return math.Abs(a-b) < 0.01 }

func TestDoublingYears(t *testing.T) {
	y, err := DoublingYears(8)
	if err != nil || !almost(y, 9) {
		t.Fatalf("DoublingYears(8) = %v, %v; want 9", y, err)
	}
	if _, err := DoublingYears(0); err != ErrZeroRate {
		t.Fatalf("want ErrZeroRate, got %v", err)
	}
}

func TestDoublingsTo(t *testing.T) {
	n, err := DoublingsTo(25)
	if err != nil || !almost(n, 4.64) {
		t.Fatalf("DoublingsTo(25) = %v, %v; want 4.64", n, err)
	}
	n2, _ := DoublingsTo(2)
	if !almost(n2, 1) {
		t.Fatalf("DoublingsTo(2) = %v; want 1", n2)
	}
}

func TestFeeDragYears(t *testing.T) {
	y, err := FeeDragYears(4.64, 8, 1)
	if err != nil || !almost(y, 5.97) {
		t.Fatalf("FeeDragYears = %v, %v; want ~5.97", y, err)
	}
	if _, err := FeeDragYears(1, 1, 1); err != ErrZeroRate {
		t.Fatalf("want ErrZeroRate at r-f=0, got %v", err)
	}
}

func TestInflationDoubleYears(t *testing.T) {
	y, err := InflationDoubleYears(3)
	if err != nil || !almost(y, 24) {
		t.Fatalf("InflationDoubleYears(3) = %v; want 24", y)
	}
}

func TestYearsTo(t *testing.T) {
	y, err := YearsTo(8, 1, 25)
	if err != nil || !almost(y, 47.77) {
		t.Fatalf("YearsTo(8,1,25) = %v, %v; want ~47.77", y, err)
	}
}

func TestLnAccuracy(t *testing.T) {
	for _, x := range []float64{25, 2, 1.5, 10, 100, 0.5} {
		if !almost(ln(x), math.Log(x)) {
			t.Fatalf("ln(%v) = %v, want %v", x, ln(x), math.Log(x))
		}
	}
}
