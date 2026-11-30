package domain

import (
    "golang.org/x/text/language"
    "golang.org/x/text/message"
)

// Number formats a float64 with two decimal places and comma grouping, e.g. 9,365.29.
func Number(v float64) string {
    p := message.NewPrinter(language.English)
    return p.Sprintf("%0.2f", v)
}
