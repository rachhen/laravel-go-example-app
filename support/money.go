package support

import (
	"fmt"
	"strconv"
)

// Money formats an amount in minor units for display, such as "$1,234.56".
func Money(cents int64, currency string) string {
	sign := ""
	if cents < 0 {
		sign = "-"
		cents = -cents
	}

	value := withThousands(cents/100) + fmt.Sprintf(".%02d", cents%100)

	switch currency {
	case "USD", "":
		return sign + "$" + value
	case "EUR":
		return sign + "€" + value
	case "GBP":
		return sign + "£" + value
	}

	return sign + value + " " + currency
}

func withThousands(value int64) string {
	digits := strconv.FormatInt(value, 10)
	if len(digits) <= 3 {
		return digits
	}

	var out []byte
	offset := len(digits) % 3
	if offset > 0 {
		out = append(out, digits[:offset]...)
	}
	for i := offset; i < len(digits); i += 3 {
		if len(out) > 0 {
			out = append(out, ',')
		}
		out = append(out, digits[i:i+3]...)
	}

	return string(out)
}
