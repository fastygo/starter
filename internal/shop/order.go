package shop

import (
	"strconv"
	"strings"
)

// Item is a priced cart line, built from the DB by the handler.
type Item struct {
	Title string
	Qty   int
	Price string // formatted unit price
	Total string // formatted line total
}

// Buyer is what the buyer typed on the order page. It is never stored.
type Buyer struct {
	Name    string
	Contact string
	Note    string
}

// Labels are the dictionary words of the message, so the template stays in
// the dictionary and the message follows the site language.
type Labels struct {
	Greeting, Items, Total, Name, Contact, Note string
}

// Placeholders used in the JS template (the page fills them live).
const (
	PhName    = "[[name]]"
	PhContact = "[[contact]]"
	PhNote    = "[[note]]"
)

// Message builds the order request text the buyer copies to the seller.
func Message(brand string, l Labels, items []Item, total string, b Buyer) string {
	var s strings.Builder
	s.WriteString(strings.ReplaceAll(l.Greeting, "{brand}", brand))
	s.WriteString("\n\n")
	s.WriteString(l.Items)
	s.WriteString(":\n")
	for i, it := range items {
		s.WriteString(strconv.Itoa(i + 1))
		s.WriteString(". ")
		s.WriteString(it.Title)
		s.WriteString(" x ")
		s.WriteString(strconv.Itoa(it.Qty))
		s.WriteString(" (")
		s.WriteString(it.Price)
		s.WriteString(") = ")
		s.WriteString(it.Total)
		s.WriteString("\n")
	}
	s.WriteString("\n")
	s.WriteString(l.Total)
	s.WriteString(": ")
	s.WriteString(total)
	s.WriteString("\n\n")
	s.WriteString(l.Name + ": " + clean(b.Name, 120) + "\n")
	s.WriteString(l.Contact + ": " + clean(b.Contact, 200))
	if n := clean(b.Note, 1000); n != "" {
		s.WriteString("\n" + l.Note + ": " + n)
	}
	return s.String()
}

// Template is Message with placeholders instead of the buyer fields.
func Template(brand string, l Labels, items []Item, total string) string {
	return Message(brand, l, items, total, Buyer{Name: PhName, Contact: PhContact, Note: PhNote})
}

func clean(s string, max int) string {
	s = strings.TrimSpace(strings.Map(func(r rune) rune {
		if r == '\n' || r == '\r' || r == '\t' {
			return ' '
		}
		if r < 0x20 || r == 0x7f {
			return -1
		}
		return r
	}, s))
	if r := []rune(s); len(r) > max {
		s = string(r[:max])
	}
	return s
}
