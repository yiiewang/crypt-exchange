package domain

import (
	"encoding/json"
	"fmt"
	"math"
	"math/big"
	"strconv"
)

// PriceTicks is a fixed-point price in the market's smallest price unit.
type PriceTicks int64

// QtyUnits is a fixed-point quantity in the market's smallest quantity unit.
type QtyUnits int64

// MarketSpec defines the fixed-point configuration for a market.
// Concrete production values are intentionally not hard-coded here.
type MarketSpec struct {
	PriceScale int64      // price ticks per 1 real price unit
	QtyScale   int64      // quantity units per 1 real quantity unit
	TickSize   PriceTicks // allowed price step in price ticks
	LotSize    QtyUnits   // allowed quantity step in quantity units
}

// Validate checks that all precision parameters are positive.
func (s MarketSpec) Validate() error {
	if s.PriceScale <= 0 {
		return fmt.Errorf("%w: PriceScale must be > 0", ErrInvalidMarketSpec)
	}
	if s.QtyScale <= 0 {
		return fmt.Errorf("%w: QtyScale must be > 0", ErrInvalidMarketSpec)
	}
	if s.TickSize <= 0 {
		return fmt.Errorf("%w: TickSize must be > 0", ErrInvalidMarketSpec)
	}
	if s.LotSize <= 0 {
		return fmt.Errorf("%w: LotSize must be > 0", ErrInvalidMarketSpec)
	}
	return nil
}

func (s MarketSpec) validatePrice(p PriceTicks) error {
	if err := s.Validate(); err != nil {
		return err
	}
	if p <= 0 {
		return fmt.Errorf("%w: price %d", ErrInvalidPrice, p)
	}
	if int64(p)%int64(s.TickSize) != 0 {
		return fmt.Errorf("%w: price=%d tickSize=%d", ErrInvalidPriceStep, p, s.TickSize)
	}
	return nil
}

func (s MarketSpec) validateQty(q QtyUnits) error {
	if err := s.Validate(); err != nil {
		return err
	}
	if q <= 0 {
		return fmt.Errorf("%w: quantity %d", ErrInvalidQuantity, q)
	}
	if int64(q)%int64(s.LotSize) != 0 {
		return fmt.Errorf("%w: quantity=%d lotSize=%d", ErrInvalidLotSize, q, s.LotSize)
	}
	return nil
}

// ParsePriceTicks parses an exact decimal string into fixed-point price ticks.
// No binary floating point is used at any point and no rounding is permitted.
func ParsePriceTicks(text string, spec MarketSpec) (PriceTicks, error) {
	if err := spec.Validate(); err != nil {
		return 0, err
	}
	v, err := parseScaledDecimal(text, spec.PriceScale, int64(spec.TickSize), ErrInvalidPriceStep)
	if err != nil {
		return 0, err
	}
	return PriceTicks(v), nil
}

// ParsePriceTicksNumber parses a json.Number (raw decimal token) as price ticks.
func ParsePriceTicksNumber(n json.Number, spec MarketSpec) (PriceTicks, error) {
	return ParsePriceTicks(string(n), spec)
}

// ParseQtyUnits parses an exact decimal string into fixed-point quantity units.
// No binary floating point is used at any point and no rounding is permitted.
func ParseQtyUnits(text string, spec MarketSpec) (QtyUnits, error) {
	if err := spec.Validate(); err != nil {
		return 0, err
	}
	v, err := parseScaledDecimal(text, spec.QtyScale, int64(spec.LotSize), ErrInvalidLotSize)
	if err != nil {
		return 0, err
	}
	return QtyUnits(v), nil
}

// ParseQtyUnitsNumber parses a json.Number (raw decimal token) as quantity units.
func ParseQtyUnitsNumber(n json.Number, spec MarketSpec) (QtyUnits, error) {
	return ParseQtyUnits(string(n), spec)
}

// parseScaledDecimal converts a strict JSON-style decimal token to
// round(value * scale) without rounding: the scaled result must be an exact
// integer in int64 range and must be a multiple of step.
func parseScaledDecimal(text string, scale int64, step int64, stepErr error) (int64, error) {
	if scale <= 0 {
		return 0, fmt.Errorf("%w: scale must be > 0", ErrInvalidMarketSpec)
	}
	if step <= 0 {
		return 0, fmt.Errorf("%w: step must be > 0", ErrInvalidMarketSpec)
	}

	negative, digits, fracDigits, exponent, err := parseDecimalText(text)
	if err != nil {
		return 0, err
	}
	if negative {
		return 0, fmt.Errorf("%w: %q", ErrNonPositive, text)
	}

	digitsInt, ok := new(big.Int).SetString(digits, 10)
	if !ok {
		return 0, fmt.Errorf("%w: %q", ErrMalformedDecimal, text)
	}
	if digitsInt.Sign() == 0 {
		return 0, fmt.Errorf("%w: %q", ErrNonPositive, text)
	}

	effectiveExp, ok := safeSubInt64(exponent, fracDigits)
	if !ok || effectiveExp == math.MinInt64 {
		// A very negative effective exponent means the non-zero input is
		// below the representable precision.
		return 0, fmt.Errorf("%w: %q", ErrInvalidPrecision, text)
	}

	numerator := new(big.Int).Mul(digitsInt, big.NewInt(scale))

	if effectiveExp >= 0 {
		// Since digitsInt*scale >= 1, 10^effectiveExp > MaxInt64 for
		// effectiveExp > 19; reject before constructing huge integers.
		if effectiveExp > 19 {
			return 0, fmt.Errorf("%w: %q", ErrOverflow, text)
		}
		if effectiveExp > 0 {
			pow := new(big.Int).Exp(big.NewInt(10), big.NewInt(effectiveExp), nil)
			numerator.Mul(numerator, pow)
		}
		if !numerator.IsInt64() {
			return 0, fmt.Errorf("%w: %q", ErrOverflow, text)
		}
		result := numerator.Int64()
		if result <= 0 {
			return 0, fmt.Errorf("%w: %q", ErrNonPositive, text)
		}
		if result%step != 0 {
			return 0, fmt.Errorf("%w: value=%d step=%d", stepErr, result, step)
		}
		return result, nil
	}

	shift := -effectiveExp
	// If the denominator exponent is much larger than the number of
	// significant digits available, the non-zero value is between 0 and 1
	// unit and therefore fails exact precision.
	if shift > int64(len(digits))+20 {
		return 0, fmt.Errorf("%w: %q", ErrInvalidPrecision, text)
	}
	denominator := new(big.Int).Exp(big.NewInt(10), big.NewInt(shift), nil)
	quotient, remainder := new(big.Int), new(big.Int)
	quotient.QuoRem(numerator, denominator, remainder)
	if remainder.Sign() != 0 {
		return 0, fmt.Errorf("%w: %q", ErrInvalidPrecision, text)
	}
	if !quotient.IsInt64() {
		return 0, fmt.Errorf("%w: %q", ErrOverflow, text)
	}
	result := quotient.Int64()
	if result <= 0 {
		return 0, fmt.Errorf("%w: %q", ErrInvalidPrecision, text)
	}
	if result%step != 0 {
		return 0, fmt.Errorf("%w: value=%d step=%d", stepErr, result, step)
	}
	return result, nil
}

// parseDecimalText parses a strict JSON-style decimal number into its sign,
// decimal digits (without dot), fraction digit count, and base-10 exponent.
func parseDecimalText(text string) (negative bool, digits string, fracDigits int64, exponent int64, err error) {
	const maxDecimalTextLen = 4096
	if len(text) == 0 || len(text) > maxDecimalTextLen {
		return false, "", 0, 0, fmt.Errorf("%w: length", ErrMalformedDecimal)
	}

	i := 0
	switch text[i] {
	case '-':
		negative = true
		i++
	case '+':
		return false, "", 0, 0, fmt.Errorf("%w: leading plus", ErrMalformedDecimal)
	}
	if i >= len(text) || !isASCIIDigit(text[i]) {
		return false, "", 0, 0, fmt.Errorf("%w: missing integer digits", ErrMalformedDecimal)
	}
	intStart := i
	for i < len(text) && isASCIIDigit(text[i]) {
		i++
	}
	intPart := text[intStart:i]
	if len(intPart) > 1 && intPart[0] == '0' {
		return false, "", 0, 0, fmt.Errorf("%w: leading zero", ErrMalformedDecimal)
	}

	var fracPart string
	if i < len(text) && text[i] == '.' {
		i++
		fracStart := i
		for i < len(text) && isASCIIDigit(text[i]) {
			i++
		}
		if i == fracStart {
			return false, "", 0, 0, fmt.Errorf("%w: missing fraction digits", ErrMalformedDecimal)
		}
		fracPart = text[fracStart:i]
	}

	if i < len(text) && (text[i] == 'e' || text[i] == 'E') {
		i++
		expSign := int64(1)
		if i < len(text) && (text[i] == '+' || text[i] == '-') {
			if text[i] == '-' {
				expSign = -1
			}
			i++
		}
		expStart := i
		for i < len(text) && isASCIIDigit(text[i]) {
			i++
		}
		if i == expStart {
			return false, "", 0, 0, fmt.Errorf("%w: missing exponent digits", ErrMalformedDecimal)
		}
		expAbs, parseErr := strconv.ParseInt(text[expStart:i], 10, 64)
		if parseErr != nil {
			// A huge positive exponent necessarily overflows int64 ticks/units.
			// A huge negative exponent necessarily loses precision for a
			// non-zero input.
			if expSign > 0 {
				return false, "", 0, 0, fmt.Errorf("%w: exponent too large", ErrOverflow)
			}
			return false, "", 0, 0, fmt.Errorf("%w: exponent too small", ErrInvalidPrecision)
		}
		if expSign < 0 {
			if expAbs == math.MinInt64 {
				return false, "", 0, 0, fmt.Errorf("%w: exponent too small", ErrInvalidPrecision)
			}
			exponent = -expAbs
		} else {
			exponent = expAbs
		}
	}

	if i != len(text) {
		return false, "", 0, 0, fmt.Errorf("%w: trailing characters", ErrMalformedDecimal)
	}

	digits = intPart + fracPart
	fracDigits = int64(len(fracPart))
	return negative, digits, fracDigits, exponent, nil
}

func isASCIIDigit(b byte) bool {
	return b >= '0' && b <= '9'
}

func safeSubInt64(a, b int64) (int64, bool) {
	if b > 0 && a < math.MinInt64+b {
		return 0, false
	}
	return a - b, true
}
