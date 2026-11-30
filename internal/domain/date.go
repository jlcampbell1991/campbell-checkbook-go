package domain

import "time"

// DateFormat formats a time.Time as "MM/DD/YYYY" for display in templates.
func DateFormat(t time.Time) string {
    return t.Format("01/02/2006")
}
