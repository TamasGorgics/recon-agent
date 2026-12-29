package main

import (
	"errors"
	"fmt"
	"strings"

	"github.com/shopspring/decimal"
)

// dec is an exact JSON decimal literal. Report values are read as decimals (not
// float64) so threshold boundary comparisons do not depend on binary rounding.
// The original token text is preserved on output for reporter-provided values;
// computed values use decimal.Decimal.String().
type dec struct {
	text  string
	value decimal.Decimal
}

func (d *dec) UnmarshalJSON(data []byte) error {
	text := strings.TrimSpace(string(data))
	if text == "" || text == "null" {
		return errors.New("expected JSON number, got null")
	}
	if text[0] == '"' {
		return fmt.Errorf("expected JSON number, got string %s", text)
	}
	value, err := decimal.NewFromString(text)
	if err != nil {
		return fmt.Errorf("invalid JSON number %s: %w", text, err)
	}
	d.text = text
	d.value = value
	return nil
}

func (d dec) MarshalJSON() ([]byte, error) {
	if d.text == "" {
		return nil, errors.New("eval-verdict: empty decimal value")
	}
	return []byte(d.text), nil
}

func newDec(value decimal.Decimal) *dec {
	text := value.String()
	if strings.Contains(text, ".") && !strings.ContainsAny(text, "eE") {
		text = strings.TrimRight(text, "0")
		text = strings.TrimRight(text, ".")
	}
	if text == "" || text == "-0" {
		text = "0"
	}
	return &dec{text: text, value: value}
}

func copyDec(value *dec) *dec {
	if value == nil {
		return nil
	}
	copied := *value
	return &copied
}

func formatProp(value *dec) string {
	if value == nil {
		return "null"
	}
	return value.value.StringFixed(4)
}

func formatExact(value *dec) string {
	if value == nil {
		return "null"
	}
	return value.value.String()
}

func formatPP(value *dec) string {
	if value == nil {
		return "null"
	}
	return value.value.StringFixed(2)
}
