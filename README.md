# rule72

Rule-of-72 arithmetic for FIRE planning, in Go. Stdlib-free (it does not
even import `math`), fully tested, typed errors.

A doubling-time estimate is only useful when you can chain it: how many
doublings a 25x target needs, what a 1% fee does across all of them, and
when inflation doubles the target itself. That chain is five small
functions, worth auditing directly instead of trusting a single number.

The conventions follow [the Rule-of-72 timeline math on FIREnomics](https://firenomics.com):
25x expenses is about 4.64 doublings, one point of fee drag adds roughly
1.3 years per doubling, and 3% inflation doubles a fixed spending target
in about 24 years.

## Usage

```go
import "github.com/scrapertweeter3-prog/rule72"

n, _ := rule72.DoublingsTo(25)        // 4.64 doublings to 25x
y, _ := rule72.FeeDragYears(4.64, 8, 1) // ~6 extra years from a 1% fee
d, _ := rule72.InflationDoubleYears(3)  // 24 years to 2x the target
```

## Functions

- `DoublingYears(r)` - 72/r, the classic estimate, one doubling at r percent.
- `DoublingsTo(mult)` - log2 of the multiple; 25x is 4.64.
- `FeeDragYears(n, r, f)` - extra years across n doublings when fee drag
  shaves f points off the rate.
- `InflationDoubleYears(i)` - 72/i, the doubling time of the target itself.
- `YearsTo(r, f, mult)` - the whole chain: nominal rate minus drag, times
  doublings needed.

Errors are typed and exported: `ErrZeroRate`, `ErrNegative`,
`ErrNonPositive`. Zero-value inputs fail loudly instead of returning
garbage timelines.

## Test

```bash
go test ./...
```

Part of the [Flat Rate Dev](https://poketdev.com) tool family.

## License

MIT
