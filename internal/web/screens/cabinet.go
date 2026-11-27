package screens

import "github.com/fastygo/starter/internal/view"

// Login is the sign-in page state.
type Login struct {
	Email string
	Error string
	Next  string
}

// CabinetList is a section list in the cabinet.
type CabinetList struct {
	Title   string
	NewHref string
	Rows    []view.Row
}

// SettingsForm is the site settings page state (admin only).
type SettingsForm struct {
	Brand        string
	Tagline      string
	About        string
	ContactLabel string
	ContactURL   string
	Currency     string
	Lang         string
	Preset       string
	Saved        bool
	Error        string
}
