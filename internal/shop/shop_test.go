package shop

import (
	"strings"
	"testing"
)

func TestCartCodec(t *testing.T) {
	c := Decode("mug:2|bad slug:1|tee:x|tee:3|mug:500|<x>:1")
	if got := c.Encode(); got != "mug:99|tee:3" {
		t.Fatalf("encode = %q", got)
	}
	c.Add("tee", 1)
	c.Set("mug", 0)
	if c.Encode() != "tee:4" || c.Count() != 4 {
		t.Fatalf("after edits %q", c.Encode())
	}
	var big Cart
	for i := 0; i < MaxLines+5; i++ {
		big.Add("p"+strings.Repeat("a", i%3)+string(rune('a'+i%26))+string(rune('a'+i/26)), 1)
	}
	if len(big.Lines) > MaxLines {
		t.Fatal("max lines")
	}
}

func TestMessage(t *testing.T) {
	l := Labels{Greeting: "Hello, {brand}! I would like to order:", Items: "Items", Total: "Total", Name: "Name", Contact: "Contact", Note: "Note"}
	items := []Item{{Title: "Mug", Qty: 2, Price: "$10", Total: "$20"}}
	m := Message("Acme", l, items, "$20", Buyer{Name: "Ann\nSmith", Contact: "@ann", Note: ""})
	for _, want := range []string{"Hello, Acme!", "1. Mug x 2 ($10) = $20", "Total: $20", "Name: Ann Smith", "Contact: @ann"} {
		if !strings.Contains(m, want) {
			t.Fatalf("message misses %q:\n%s", want, m)
		}
	}
	if strings.Contains(m, "Note:") {
		t.Fatal("empty note must be omitted")
	}
	tpl := Template("Acme", l, items, "$20")
	if !strings.Contains(tpl, PhName) || !strings.Contains(tpl, PhNote) {
		t.Fatal("template placeholders")
	}
}

func TestContactURL(t *testing.T) {
	good := []string{"https://t.me/acme", "https://wa.me/15551234567", "https://vk.com/acme", "mailto:shop@example.com", "tel:+1-555-0100"}
	for _, u := range good {
		if _, err := ValidContactURL(u); err != nil {
			t.Errorf("%s: %v", u, err)
		}
	}
	bad := []string{"", "javascript:alert(1)", "http://t.me/acme", "data:text/html,x", "https://", "mailto:nobody", "https://user:pw@x.test", "ftp://x.test", "tg://resolve?domain=acme", "https://x.test/\"onmouseover"}
	for _, u := range bad {
		if _, err := ValidContactURL(u); err == nil {
			t.Errorf("%s must be refused", u)
		}
	}
	if h := ContactHref("mailto:shop@example.com", "Order", "a b"); h != "mailto:shop@example.com?subject=Order&body=a%20b" {
		t.Fatalf("mailto href %s", h)
	}
	if h := ContactHref("https://wa.me/1555", "", "hi there"); h != "https://wa.me/1555?text=hi+there" {
		t.Fatalf("wa href %s", h)
	}
	if h := ContactHref("https://t.me/acme", "", "x"); h != "https://t.me/acme" {
		t.Fatalf("tg href %s", h)
	}
}
