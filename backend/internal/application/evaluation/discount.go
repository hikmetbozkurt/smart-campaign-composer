package evaluation

import (
	"fmt"
	"regexp"
	"slices"
)

// DiscountUnit tells what the amount of a discount counts. Values match evals/briefs.json.
type DiscountUnit string

const (
	UnitPercent DiscountUnit = "percent"
	UnitLira    DiscountUnit = "lira"
)

const amount = `(\d+(?:[.,]\d+)*)`

// discountPatterns find an amount only together with its unit: "%30" and "30 TL" are different offers.
var discountPatterns = map[DiscountUnit]*regexp.Regexp{
	UnitPercent: regexp.MustCompile(`(?i)(?:%\s*|yüzde\s+)` + amount + `|` + amount + `\s*(?:%|percent\b)`),
	UnitLira:    regexp.MustCompile(`(?i)₺\s*` + amount + `|` + amount + `\s*(?:₺|(?:TL|TRY|(?:türk\s+)?lira)(?:[^\p{L}]|s[ıi]|l[ıi]k|$))`),
}

// Discount is the offer of a brief, such as 30 percent.
type Discount struct {
	Amount string       `json:"amount"`
	Unit   DiscountUnit `json:"unit"`
}

func (d Discount) validate() error {
	// Its own form must be found, otherwise no text could ever pass.
	if discountPatterns[d.Unit] == nil || !d.isIn(d.String()) {
		return fmt.Errorf("invalid discount: amount %q, unit %q", d.Amount, d.Unit)
	}
	return nil
}

func (d Discount) isIn(text string) bool {
	return slices.ContainsFunc(discountPatterns[d.Unit].FindAllStringSubmatch(text, -1), func(match []string) bool {
		return match[1] == d.Amount || match[2] == d.Amount
	})
}

// String writes the discount as in a Turkish text.
func (d Discount) String() string {
	if d.Unit == UnitPercent {
		return "%" + d.Amount
	}
	return d.Amount + " TL"
}
