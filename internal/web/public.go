package web

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/pocketbase/dbx"
	"github.com/pocketbase/pocketbase/core"

	"github.com/fastygo/starter/internal/content"
	"github.com/fastygo/starter/internal/preset"
	"github.com/fastygo/starter/internal/security"
	"github.com/fastygo/starter/internal/shop"
	"github.com/fastygo/starter/internal/view"
	"github.com/fastygo/starter/internal/web/screens"
	"github.com/fastygo/starter/ui/blocks"
)

func (s *Server) home(e *core.RequestEvent) error {
	st := s.settings()
	p := s.page(e, st, st.Brand, st.Tagline)
	key := "home." + st.Preset + "."
	h := screens.Home{Hero: blocks.HeroProps{
		Eyebrow: s.t(key + "eyebrow"),
		Title:   firstNonEmpty(st.Tagline, s.t(key+"title")),
		Lead:    s.t(key + "lead"),
	}}
	secs := preset.Sections(st.Preset)
	if len(secs) > 0 {
		h.Hero.PrimaryLabel, h.Hero.PrimaryHref = s.t(key+"cta"), secs[0].Path
	}
	if preset.HasLeads(st.Preset) {
		h.Hero.SecondaryLabel, h.Hero.SecondaryHref = s.t("nav.contact"), "/contact"
	} else if len(secs) > 1 {
		h.Hero.SecondaryLabel, h.Hero.SecondaryHref = s.t(secs[1].Label), secs[1].Path
	}
	for i, sec := range secs {
		limit, cols := 3, "3"
		if sec.Collection == "products" {
			limit, cols = 8, "4"
		}
		if st.Preset == preset.Blog {
			limit = 6
		}
		cards, err := content.List(s.App, sec, st, limit)
		if err != nil {
			return s.fail(e, err)
		}
		if i > 0 && len(cards) == 0 {
			continue
		}
		h.Sections = append(h.Sections, screens.HomeSection{
			Title: s.t(sec.Label), Lead: s.t("lead." + sec.Collection), LinkLabel: s.t("list.all"), LinkHref: sec.Path,
			Label: s.t(sec.Label), Cards: cards, Cols: cols,
		})
	}
	h.ShowStore = preset.HasCart(st.Preset)
	return s.render(e, http.StatusOK, p, screens.HomeScreen(p, h))
}

func (s *Server) list(col string) func(*core.RequestEvent) error {
	return func(e *core.RequestEvent) error {
		st := s.settings()
		sec, ok := preset.Find(st.Preset, col)
		if !ok {
			return s.notFound(e)
		}
		cards, err := content.List(s.App, sec, st, 200)
		if err != nil {
			return s.fail(e, err)
		}
		cols := "3"
		if col == "products" {
			cols = "4"
		}
		p := s.page(e, st, s.t(sec.Label), s.t("lead."+col))
		return s.render(e, http.StatusOK, p, screens.ListScreen(p, screens.List{Title: s.t(sec.Label), Lead: s.t("lead." + col), Label: s.t(sec.Label), Cards: cards, Cols: cols}))
	}
}

func (s *Server) detail(col string) func(*core.RequestEvent) error {
	return func(e *core.RequestEvent) error {
		st := s.settings()
		sec, ok := preset.Find(st.Preset, col)
		if !ok {
			return s.notFound(e)
		}
		rec, err := content.FindPublished(s.App, col, e.Request.PathValue("slug"))
		if err != nil {
			return s.notFound(e)
		}
		d := content.Detail(sec, st, rec, s.t)
		p := s.page(e, st, d.Title, d.Excerpt)
		if d.Image.Src != "" {
			p.OGImage = p.Site.BaseURL + d.Image.Src
		}
		data := screens.Detail{Item: d, BackHref: sec.Path, BackLabel: s.t(sec.Label)}
		if d.Product {
			data.InCart = s.readCart(e).Qty(d.Slug)
		}
		return s.render(e, http.StatusOK, p, screens.DetailScreen(p, data))
	}
}

// contact (corporate)

func (s *Server) contact(e *core.RequestEvent) error {
	st := s.settings()
	if !preset.HasLeads(st.Preset) {
		return s.notFound(e)
	}
	p := s.page(e, st, s.t("contact.title"), s.t("contact.lead"))
	return s.render(e, http.StatusOK, p, screens.ContactScreen(p, screens.ContactForm{}))
}

func (s *Server) contactPost(e *core.RequestEvent) error {
	st := s.settings()
	if !preset.HasLeads(st.Preset) {
		return s.notFound(e)
	}
	p := s.page(e, st, s.t("contact.title"), s.t("contact.lead"))
	p.NoIndex = true
	f := screens.ContactForm{
		Name:    limit(e.Request.FormValue("name"), 120),
		Contact: limit(e.Request.FormValue("contact"), 200),
		Message: limit(e.Request.FormValue("message"), 4000),
	}
	if e.Request.FormValue("website") != "" { // honeypot: pretend success
		f.Sent = true
		return s.render(e, http.StatusOK, p, screens.ContactScreen(p, f))
	}
	if ok, wait := s.LeadLimit.Allow("lead:" + security.ClientIP(e.Request, s.Cfg.Trusted)); !ok {
		security.RetryAfter(e.Response, wait)
		f.Error = s.t("error.rate_limited")
		return s.render(e, http.StatusTooManyRequests, p, screens.ContactScreen(p, f))
	}
	if f.Name == "" || f.Contact == "" {
		f.Error = s.t("contact.required")
		return s.render(e, http.StatusUnprocessableEntity, p, screens.ContactScreen(p, f))
	}
	col, err := s.App.FindCollectionByNameOrId("leads")
	if err != nil {
		return s.fail(e, err)
	}
	rec := core.NewRecord(col)
	rec.Set("name", f.Name)
	rec.Set("contact", f.Contact)
	rec.Set("message", f.Message)
	rec.Set("status", "new")
	if err := s.App.Save(rec); err != nil {
		return s.fail(e, err)
	}
	f = screens.ContactForm{Sent: true}
	return s.render(e, http.StatusOK, p, screens.ContactScreen(p, f))
}

// shop: cart and order request

// pricedCart loads the products of the cart (published only) and prices it
// from the DB; lines of missing products are dropped.
func (s *Server) pricedCart(st content.Settings, c shop.Cart) (view.Cart, []shop.Item, string, error) {
	var out view.Cart
	if len(c.Lines) == 0 {
		return out, nil, st.Price(0), nil
	}
	slugs := make([]any, 0, len(c.Lines))
	for _, l := range c.Lines {
		slugs = append(slugs, l.Slug)
	}
	recs, err := s.App.FindAllRecords("products", dbx.In("slug", slugs...), dbx.HashExp{"status": content.Published})
	if err != nil {
		return out, nil, "", err
	}
	bySlug := map[string]*core.Record{}
	for _, r := range recs {
		bySlug[r.GetString("slug")] = r
	}
	var total int64
	var items []shop.Item
	for _, l := range c.Lines {
		r, ok := bySlug[l.Slug]
		if !ok {
			continue
		}
		unit := int64(r.GetInt("price"))
		line := unit * int64(l.Qty)
		total += line
		out.Lines = append(out.Lines, view.CartLine{
			Slug: l.Slug, Title: r.GetString("title"), Href: "/products/" + l.Slug, Qty: l.Qty,
			Price: st.Price(unit), Total: st.Price(line), Image: view.Image{Src: content.CoverURL(r), Alt: r.GetString("title")},
		})
		out.Count += l.Qty
		items = append(items, shop.Item{Title: r.GetString("title"), Qty: l.Qty, Price: st.Price(unit), Total: st.Price(line)})
	}
	out.Total = st.Price(total)
	return out, items, out.Total, nil
}

func (s *Server) cart(e *core.RequestEvent) error {
	st := s.settings()
	if !preset.HasCart(st.Preset) {
		return s.notFound(e)
	}
	vc, _, _, err := s.pricedCart(st, s.readCart(e))
	if err != nil {
		return s.fail(e, err)
	}
	p := s.page(e, st, s.t("cart.title"), "")
	p.NoIndex = true
	e.Response.Header().Set("Cache-Control", "no-store")
	return s.render(e, http.StatusOK, p, screens.CartScreen(p, vc))
}

func (s *Server) cartAdd(e *core.RequestEvent) error {
	st := s.settings()
	if !preset.HasCart(st.Preset) {
		return s.notFound(e)
	}
	slug := e.Request.FormValue("slug")
	rec, err := content.FindPublished(s.App, "products", slug)
	if err != nil || !rec.GetBool("in_stock") {
		return s.notFound(e)
	}
	qty, err := strconv.Atoi(e.Request.FormValue("qty"))
	if err != nil || qty < 1 {
		qty = 1
	}
	c := s.readCart(e)
	c.Add(slug, qty)
	s.writeCart(e, c)
	return e.Redirect(http.StatusSeeOther, "/cart")
}

func (s *Server) cartUpdate(e *core.RequestEvent) error {
	st := s.settings()
	if !preset.HasCart(st.Preset) {
		return s.notFound(e)
	}
	qty, err := strconv.Atoi(e.Request.FormValue("qty"))
	if err != nil {
		qty = 0
	}
	c := s.readCart(e)
	c.Set(e.Request.FormValue("slug"), qty)
	s.writeCart(e, c)
	return e.Redirect(http.StatusSeeOther, "/cart")
}

// checkout renders the order request. GET shows the template; POST (no
// JavaScript) fills the buyer fields server-side. Nothing is stored.
func (s *Server) checkout(e *core.RequestEvent) error {
	st := s.settings()
	if !preset.HasCart(st.Preset) {
		return s.notFound(e)
	}
	vc, items, total, err := s.pricedCart(st, s.readCart(e))
	if err != nil {
		return s.fail(e, err)
	}
	labels := shop.Labels{
		Greeting: s.t("order.msg_greeting"), Items: s.t("order.msg_items"), Total: s.t("cart.total"),
		Name: s.t("order.msg_name"), Contact: s.t("order.msg_contact"), Note: s.t("order.msg_note"),
	}
	buyer := shop.Buyer{}
	if e.Request.Method == http.MethodPost {
		buyer = shop.Buyer{Name: limit(e.Request.FormValue("name"), 120), Contact: limit(e.Request.FormValue("contact"), 200), Note: limit(e.Request.FormValue("note"), 1000)}
	}
	subject := s.Dict.F("order.subject", "brand", st.Brand)
	msg := shop.Message(st.Brand, labels, items, total, buyer)
	o := view.Order{
		Cart: vc, Message: msg, Template: shop.Template(st.Brand, labels, items, total), Subject: subject,
		BuyerName: buyer.Name, BuyerReach: buyer.Contact, BuyerNote: buyer.Note,
	}
	if st.ContactURL != "" {
		o.ContactHref = shop.ContactHref(st.ContactURL, subject, msg)
	}
	p := s.page(e, st, s.t("order.title"), "")
	p.NoIndex = true
	e.Response.Header().Set("Cache-Control", "no-store")
	return s.render(e, http.StatusOK, p, screens.CheckoutScreen(p, o))
}

func limit(v string, max int) string {
	v = strings.TrimSpace(v)
	if r := []rune(v); len(r) > max {
		return string(r[:max])
	}
	return v
}

func firstNonEmpty(v ...string) string {
	for _, s := range v {
		if s != "" {
			return s
		}
	}
	return ""
}
