package domain

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

func TestParsePriceTicksExactDecimal(t *testing.T) {
	spec := MarketSpec{
		PriceScale: 100, // 1 real price unit == 100 ticks
		QtyScale:   1000,
		TickSize:   2, // smallest allowed price step is 2 ticks
		LotSize:    5,
	}
	if err := spec.Validate(); err != nil {
		t.Fatalf("validate spec: %v", err)
	}

	priceCases := []struct {
		name string
		text string
		want PriceTicks
		err  error
	}{
		{name: "integer", text: "10000", want: 1_000_000},
		{name: "one_decimal", text: "0.1", want: 10},
		{name: "two_decimals", text: "0.12", want: 12},
		{name: "exponent_positive", text: "1e2", want: 10_000},
		{name: "exponent_negative", text: "1E-1", want: 10},
		{name: "non_tick_odd_ticks", text: "0.010", err: ErrInvalidPriceStep},
		{name: "zero", text: "0", err: ErrNonPositive},
		{name: "negative", text: "-1", err: ErrNonPositive},
		{name: "negative_zero", text: "-0.0", err: ErrNonPositive},
		{name: "too_precise_float_would_hide", text: "0.10000000000000001", err: ErrInvalidPrecision},
		{name: "extra_digit", text: "0.001", err: ErrInvalidPrecision},
		{name: "non_tick_step", text: "0.05", err: ErrInvalidPriceStep},
		{name: "overflow", text: "999999999999999999999999", err: ErrOverflow},
		{name: "huge_exponent", text: "1e100000", err: ErrOverflow},
		{name: "tiny_exponent", text: "1e-100000", err: ErrInvalidPrecision},
		{name: "nan", text: "NaN", err: ErrMalformedDecimal},
		{name: "inf", text: "Inf", err: ErrMalformedDecimal},
		{name: "empty", text: "", err: ErrMalformedDecimal},
		{name: "missing_fraction", text: "1.", err: ErrMalformedDecimal},
		{name: "missing_integer", text: ".1", err: ErrMalformedDecimal},
		{name: "leading_zero", text: "01.0", err: ErrMalformedDecimal},
		{name: "leading_plus", text: "+1", err: ErrMalformedDecimal},
		{name: "bad_exponent", text: "1e", err: ErrMalformedDecimal},
		{name: "garbage", text: "abc", err: ErrMalformedDecimal},
		{name: "spaces", text: " 1", err: ErrMalformedDecimal},
	}
	for _, tc := range priceCases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ParsePriceTicks(tc.text, spec)
			if tc.err != nil {
				if !errors.Is(err, tc.err) {
					t.Fatalf("ParsePriceTicks(%q) error = %v, want %v", tc.text, err, tc.err)
				}
				return
			}
			if err != nil {
				t.Fatalf("ParsePriceTicks(%q) unexpected error: %v", tc.text, err)
			}
			if got != tc.want {
				t.Fatalf("ParsePriceTicks(%q) = %d, want %d", tc.text, got, tc.want)
			}
		})
	}
}

func TestParseQtyUnitsExactDecimal(t *testing.T) {
	spec := MarketSpec{
		PriceScale: 100,
		QtyScale:   1000,
		TickSize:   10,
		LotSize:    5,
	}
	cases := []struct {
		name string
		text string
		want QtyUnits
		err  error
	}{
		{name: "integer", text: "10", want: 10_000},
		{name: "fraction", text: "0.1", want: 100},
		{name: "smallest_lot", text: "0.005", want: 5},
		{name: "exponent", text: "2.5e1", want: 25_000},
		{name: "precision_reject", text: "0.10000000000000001", err: ErrInvalidPrecision},
		{name: "too_small", text: "0.0001", err: ErrInvalidPrecision},
		{name: "bad_lot", text: "0.001", err: ErrInvalidLotSize},
		{name: "zero", text: "0", err: ErrNonPositive},
		{name: "negative", text: "-1", err: ErrNonPositive},
		{name: "overflow", text: "100000000000000000000", err: ErrOverflow},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ParseQtyUnits(tc.text, spec)
			if tc.err != nil {
				if !errors.Is(err, tc.err) {
					t.Fatalf("ParseQtyUnits(%q) error = %v, want %v", tc.text, err, tc.err)
				}
				return
			}
			if err != nil {
				t.Fatalf("ParseQtyUnits(%q) unexpected error: %v", tc.text, err)
			}
			if got != tc.want {
				t.Fatalf("ParseQtyUnits(%q) = %d, want %d", tc.text, got, tc.want)
			}
		})
	}
}

func TestParseJSONNumberPreservesRawDecimalText(t *testing.T) {
	spec := MarketSpec{PriceScale: 100, QtyScale: 100, TickSize: 1, LotSize: 1}

	type request struct {
		Price json.Number `json:"price"`
		Size  json.Number `json:"size"`
	}

	// UseNumber retains 0.10000000000000001 verbatim instead of losing it
	// during float64 decoding.
	var okReq request
	dec := json.NewDecoder(strings.NewReader(`{"price":0.10000000000000001,"size":0.1}`))
	dec.UseNumber()
	if err := dec.Decode(&okReq); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if okReq.Price.String() != "0.10000000000000001" {
		t.Fatalf("raw price token = %q", okReq.Price.String())
	}
	if _, err := ParsePriceTicksNumber(okReq.Price, spec); !errors.Is(err, ErrInvalidPrecision) {
		t.Fatalf("over-precise raw token error = %v, want %v", err, ErrInvalidPrecision)
	}
	qty, err := ParseQtyUnitsNumber(okReq.Size, spec)
	if err != nil || qty != 10 {
		t.Fatalf("ParseQtyUnitsNumber(0.1) = %d, %v; want 10, nil", qty, err)
	}

	var exactReq request
	dec = json.NewDecoder(strings.NewReader(`{"price":0.12,"size":1.5}`))
	dec.UseNumber()
	if err := dec.Decode(&exactReq); err != nil {
		t.Fatalf("decode exact: %v", err)
	}
	price, err := ParsePriceTicksNumber(exactReq.Price, spec)
	if err != nil || price != 12 {
		t.Fatalf("ParsePriceTicksNumber(0.12) = %d, %v; want 12, nil", price, err)
	}
	qty, err = ParseQtyUnitsNumber(exactReq.Size, spec)
	if err != nil || qty != 150 {
		t.Fatalf("ParseQtyUnitsNumber(1.5) = %d, %v; want 150, nil", qty, err)
	}
}

func TestMarketSpecValidation(t *testing.T) {
	bad := []MarketSpec{
		{PriceScale: 0, QtyScale: 1, TickSize: 1, LotSize: 1},
		{PriceScale: 1, QtyScale: 0, TickSize: 1, LotSize: 1},
		{PriceScale: 1, QtyScale: 1, TickSize: 0, LotSize: 1},
		{PriceScale: 1, QtyScale: 1, TickSize: 1, LotSize: 0},
		{PriceScale: -1, QtyScale: 1, TickSize: 1, LotSize: 1},
	}
	for i, spec := range bad {
		if err := spec.Validate(); !errors.Is(err, ErrInvalidMarketSpec) {
			t.Fatalf("bad spec %d error = %v, want %v", i, err, ErrInvalidMarketSpec)
		}
		if _, err := ParsePriceTicks("1", spec); !errors.Is(err, ErrInvalidMarketSpec) {
			t.Fatalf("parse with bad spec %d error = %v", i, err)
		}
	}
}
