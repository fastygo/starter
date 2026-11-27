// Package shop is the payment-free store: a cart kept in a cookie, an order
// request message the buyer copies and sends to the seller, and the one
// contact link the seller sets in the cabinet. Orders are never stored.
package shop

import (
	"regexp"
	"strconv"
	"strings"
)

// Cart limits.
const (
	MaxLines = 50
	MaxQty   = 99
)

var slugRe = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)

// Line is one product in the cart (by slug; prices are read from the DB).
type Line struct {
	Slug string
	Qty  int
}

// Cart is the ordered list of lines.
type Cart struct {
	Lines []Line
}

// Decode parses the cookie value "slug:qty|slug:qty"; bad entries are
// dropped, never trusted.
func Decode(v string) Cart {
	var c Cart
	for _, part := range strings.Split(v, "|") {
		slug, q, ok := strings.Cut(part, ":")
		if !ok || !slugRe.MatchString(slug) {
			continue
		}
		n, err := strconv.Atoi(q)
		if err != nil {
			continue
		}
		c.Set(slug, n)
	}
	return c
}

// Encode renders the cookie value.
func (c Cart) Encode() string {
	parts := make([]string, 0, len(c.Lines))
	for _, l := range c.Lines {
		parts = append(parts, l.Slug+":"+strconv.Itoa(l.Qty))
	}
	return strings.Join(parts, "|")
}

// Count is the number of items (sum of quantities).
func (c Cart) Count() int {
	n := 0
	for _, l := range c.Lines {
		n += l.Qty
	}
	return n
}

// Qty returns the quantity of slug (0 when absent).
func (c Cart) Qty(slug string) int {
	for _, l := range c.Lines {
		if l.Slug == slug {
			return l.Qty
		}
	}
	return 0
}

// Set puts slug at qty (clamped to MaxQty); qty <= 0 removes it.
func (c *Cart) Set(slug string, qty int) {
	if !slugRe.MatchString(slug) {
		return
	}
	if qty > MaxQty {
		qty = MaxQty
	}
	for i, l := range c.Lines {
		if l.Slug == slug {
			if qty <= 0 {
				c.Lines = append(c.Lines[:i], c.Lines[i+1:]...)
				return
			}
			c.Lines[i].Qty = qty
			return
		}
	}
	if qty <= 0 || len(c.Lines) >= MaxLines {
		return
	}
	c.Lines = append(c.Lines, Line{Slug: slug, Qty: qty})
}

// Add increases slug by qty.
func (c *Cart) Add(slug string, qty int) { c.Set(slug, c.Qty(slug)+qty) }
