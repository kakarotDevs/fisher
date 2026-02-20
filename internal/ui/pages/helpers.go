package pages

import "fmt"

func formatMoney(cents int, currency string) string {
	symbol := "$"
	switch currency {
	case "eur":
		symbol = "€"
	case "gbp":
		symbol = "£"
	}

	return fmt.Sprintf("%s%.2f", symbol, float64(cents)/100)
}
