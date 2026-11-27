package web_test

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"net/url"
	"regexp"
	"strings"
	"testing"

	"github.com/pocketbase/pocketbase/apis"
	"github.com/pocketbase/pocketbase/core"

	"github.com/fastygo/starter/internal/config"
	"github.com/fastygo/starter/internal/content"
	"github.com/fastygo/starter/internal/i18n"
	_ "github.com/fastygo/starter/internal/migrations"
	"github.com/fastygo/starter/internal/preset"
	"github.com/fastygo/starter/internal/seed"
	"github.com/fastygo/starter/internal/web"
	"github.com/fastygo/starter/ui/dict"
)

const pass = "test-password-123"

type site struct {
	t   *testing.T
	app core.App
	h   http.Handler
}

func newSite(t *testing.T, name string) *site {
	t.Helper()
	app := core.NewBaseApp(core.BaseAppConfig{DataDir: t.TempDir()})
	if err := app.Bootstrap(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = app.ResetBootstrapState() })
	if err := app.RunAllMigrations(); err != nil {
		t.Fatal(err)
	}
	seed.Covers = false
	if _, err := seed.Run(app, name, false); err != nil {
		t.Fatal(err)
	}
	users, _ := app.FindCollectionByNameOrId("users")
	u := core.NewRecord(users)
	u.SetEmail("editor@example.test")
	u.SetPassword(pass)
	u.Set("role", "admin")
	if err := app.Save(u); err != nil {
		t.Fatal(err)
	}
	words, err := i18n.Parse(dict.EN)
	if err != nil {
		t.Fatal(err)
	}
	cfg := config.Config{AdminAllow: []netip.Prefix{netip.MustParsePrefix("127.0.0.1/32")}}
	r, err := apis.NewRouter(app)
	if err != nil {
		t.Fatal(err)
	}
	web.New(app, cfg, words).Register(r)
	h, err := r.BuildMux()
	if err != nil {
		t.Fatal(err)
	}
	return &site{t: t, app: app, h: h}
}

func (s *site) do(method, target string, body *strings.Reader, hdr map[string]string, cookies ...*http.Cookie) *httptest.ResponseRecorder {
	var req *http.Request
	if body == nil {
		req = httptest.NewRequest(method, target, nil)
	} else {
		req = httptest.NewRequest(method, target, body)
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	req.RemoteAddr = "192.0.2.10:4000"
	for k, v := range hdr {
		req.Header.Set(k, v)
	}
	for _, c := range cookies {
		req.AddCookie(c)
	}
	rec := httptest.NewRecorder()
	s.h.ServeHTTP(rec, req)
	return rec
}

func (s *site) get(target string, cookies ...*http.Cookie) *httptest.ResponseRecorder {
	return s.do("GET", target, nil, nil, cookies...)
}

func form(v url.Values) *strings.Reader { return strings.NewReader(v.Encode()) }

func cookie(rec *httptest.ResponseRecorder, name string) *http.Cookie {
	for _, c := range rec.Result().Cookies() {
		if c.Name == name {
			return c
		}
	}
	return nil
}

func TestPresetsSmoke(t *testing.T) {
	for _, name := range preset.All {
		t.Run(name, func(t *testing.T) {
			s := newSite(t, name)
			st, _ := content.LoadSettings(s.app)
			paths := []string{"/", "/robots.txt", "/sitemap.xml", "/healthz", "/cabinet/login"}
			for _, sec := range preset.Sections(name) {
				paths = append(paths, sec.Path)
				cards, err := content.List(s.app, sec, st, 1)
				if err != nil || len(cards) == 0 {
					t.Fatalf("%s: no demo cards (%v)", sec.Collection, err)
				}
				paths = append(paths, cards[0].Href)
			}
			if preset.HasLeads(name) {
				paths = append(paths, "/contact")
			}
			if preset.HasCart(name) {
				paths = append(paths, "/cart", "/checkout")
			}
			for _, p := range paths {
				rec := s.get(p)
				if rec.Code != http.StatusOK {
					t.Fatalf("GET %s = %d", p, rec.Code)
				}
				if strings.HasPrefix(rec.Header().Get("Content-Type"), "text/html") {
					assertCSP(t, p, rec)
				}
			}
			for _, p := range []string{"/nope", "/products/missing"} {
				if rec := s.get(p); rec.Code != http.StatusNotFound {
					t.Fatalf("GET %s = %d, want 404", p, rec.Code)
				}
			}
			// sections of other presets are 404
			for _, col := range preset.ContentCollections {
				if _, ok := preset.Find(name, col); !ok {
					if rec := s.get("/" + col); rec.Code != http.StatusNotFound {
						t.Fatalf("%s: /%s = %d, want 404", name, col, rec.Code)
					}
				}
			}
			if rec := s.get("/cabinet"); rec.Code != http.StatusSeeOther {
				t.Fatalf("cabinet without session = %d", rec.Code)
			}
		})
	}
}

var nonceRe = regexp.MustCompile(`<script nonce="([^"]+)"`)

func assertCSP(t *testing.T, p string, rec *httptest.ResponseRecorder) {
	t.Helper()
	csp := rec.Header().Get("Content-Security-Policy")
	m := nonceRe.FindStringSubmatch(rec.Body.String())
	if m == nil || !strings.Contains(csp, "'nonce-"+m[1]+"'") || strings.Contains(csp, "unsafe-inline") {
		t.Fatalf("%s: CSP %q does not match the page nonce", p, csp)
	}
	if rec.Header().Get("Access-Control-Allow-Origin") != "" {
		t.Fatalf("%s: CORS header on an HTML page", p)
	}
	if rec.Header().Get("X-Frame-Options") != "DENY" {
		t.Fatalf("%s: missing baseline headers", p)
	}
}

func TestAdminAndAPIHidden(t *testing.T) {
	s := newSite(t, preset.Blog)
	for _, p := range []string{"/_/", "/api/collections/users/records", "/api/collections/_superusers/auth-with-password", "/api/settings"} {
		rec := s.get(p)
		if rec.Code != http.StatusNotFound || strings.Contains(rec.Body.String(), "<html") {
			t.Fatalf("public %s = %d %q", p, rec.Code, rec.Body.String())
		}
	}
	if rec := s.get("/api/health"); rec.Code != http.StatusOK {
		t.Fatalf("/api/health = %d", rec.Code)
	}
	// through the tunnel (loopback, no proxy headers) PocketBase answers itself
	req := httptest.NewRequest("GET", "/api/collections/articles/records", nil)
	req.RemoteAddr = "127.0.0.1:5000"
	rec := httptest.NewRecorder()
	s.h.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("tunnel API with closed rules = %d, want 403 from PocketBase", rec.Code)
	}
	// loopback but forwarded by the edge proxy: hidden again
	req = httptest.NewRequest("GET", "/api/collections/articles/records", nil)
	req.RemoteAddr = "127.0.0.1:5000"
	req.Header.Set("X-Forwarded-For", "203.0.113.1")
	rec = httptest.NewRecorder()
	s.h.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("proxied API = %d, want 404", rec.Code)
	}
}

func TestShopOrderRequest(t *testing.T) {
	s := newSite(t, preset.Shop)
	rec := s.do("POST", "/cart/add", form(url.Values{"slug": {"ceramic-mug"}, "qty": {"2"}}), nil)
	if rec.Code != http.StatusSeeOther {
		t.Fatalf("add = %d", rec.Code)
	}
	cart := cookie(rec, "site_cart")
	if cart == nil || cart.Value != "ceramic-mug:2" || !cart.HttpOnly {
		t.Fatalf("cart cookie %+v", cart)
	}
	// out of stock and unknown products are refused
	if rec := s.do("POST", "/cart/add", form(url.Values{"slug": {"scented-candle"}}), nil); rec.Code != http.StatusNotFound {
		t.Fatalf("out of stock add = %d", rec.Code)
	}
	// cross-site posts are refused
	if rec := s.do("POST", "/cart/add", form(url.Values{"slug": {"ceramic-mug"}}), map[string]string{"Sec-Fetch-Site": "cross-site"}); rec.Code != http.StatusForbidden {
		t.Fatalf("cross-site add = %d", rec.Code)
	}
	page := s.get("/cart", cart).Body.String()
	if !strings.Contains(page, "Ceramic mug") || !strings.Contains(page, "$36") {
		t.Fatal("cart page misses the line or total")
	}
	rec = s.do("POST", "/checkout", form(url.Values{"name": {"Ann"}, "contact": {"@ann"}, "note": {"Gift wrap"}}), nil, cart)
	body := rec.Body.String()
	for _, want := range []string{"1. Ceramic mug x 2 ($18) = $36", "Total: $36", "Name: Ann", "Contact: @ann", "Comment: Gift wrap", `id="copy-order"`} {
		if !strings.Contains(body, want) {
			t.Fatalf("checkout misses %q", want)
		}
	}
	if n := strings.Count(body, `data-contact="true"`); n != 1 {
		t.Fatalf("checkout has %d contact buttons, want exactly 1", n)
	}
	if !strings.Contains(body, `href="mailto:hello@example.com?subject=`) {
		t.Fatal("mailto contact must carry the message")
	}
	if n, _ := s.app.CountRecords("leads"); n != 0 {
		t.Fatal("orders must not be stored")
	}
}

func signIn(t *testing.T, s *site) *http.Cookie {
	t.Helper()
	rec := s.do("POST", "/cabinet/login", form(url.Values{"email": {"editor@example.test"}, "password": {pass}}), nil)
	c := cookie(rec, "site_session")
	if rec.Code != http.StatusSeeOther || c == nil || !c.HttpOnly {
		t.Fatalf("login = %d", rec.Code)
	}
	return c
}

func TestCabinetFlows(t *testing.T) {
	s := newSite(t, preset.Corporate)
	if rec := s.do("POST", "/cabinet/login", form(url.Values{"email": {"editor@example.test"}, "password": {"wrong-password"}}), nil); rec.Code != http.StatusUnauthorized {
		t.Fatalf("bad login = %d", rec.Code)
	}
	sess := signIn(t, s)
	for _, p := range []string{"/cabinet", "/cabinet/cases", "/cabinet/services", "/cabinet/articles", "/cabinet/leads", "/cabinet/settings", "/cabinet/cases/new"} {
		if rec := s.get(p, sess); rec.Code != http.StatusOK {
			t.Fatalf("GET %s = %d", p, rec.Code)
		}
	}
	if rec := s.get("/cabinet/products", sess); rec.Code != http.StatusNotFound {
		t.Fatalf("corporate has no products section, got %d", rec.Code)
	}

	// create a published case with a PNG cover; it is stored as WebP
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	for k, v := range map[string]string{"title": "New case study", "excerpt": "Short", "body": "## Hello", "client": "ACME", "result": "+1", "status": "published"} {
		_ = mw.WriteField(k, v)
	}
	fw, _ := mw.CreateFormFile("cover", "cover.png")
	img := image.NewRGBA(image.Rect(0, 0, 40, 20))
	img.Set(1, 1, color.RGBA{255, 0, 0, 255})
	_ = png.Encode(fw, img)
	_ = mw.Close()
	req := httptest.NewRequest("POST", "/cabinet/cases/new", &body)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	req.RemoteAddr = "192.0.2.10:4000"
	req.AddCookie(sess)
	rec := httptest.NewRecorder()
	s.h.ServeHTTP(rec, req)
	if rec.Code != http.StatusSeeOther {
		t.Fatalf("create case = %d %s", rec.Code, rec.Body.String())
	}
	r, err := s.app.FindFirstRecordByData("cases", "slug", "new-case-study")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(r.GetString("cover"), ".webp") || r.GetString("status") != "published" {
		t.Fatalf("cover %q status %q", r.GetString("cover"), r.GetString("status"))
	}
	if rec := s.get("/cases/new-case-study"); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "<h2") {
		t.Fatalf("public case = %d", rec.Code)
	}
	if rec := s.get(content.CoverURL(r)); rec.Code != http.StatusOK || rec.Header().Get("Content-Type") != "image/webp" {
		t.Fatalf("cover = %d %s", rec.Code, rec.Header().Get("Content-Type"))
	}

	// settings refuse unsafe contact links
	rec = s.do("POST", "/cabinet/settings", form(url.Values{"brand_name": {"X"}, "contact_url": {"javascript:alert(1)"}}), nil, sess)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("unsafe contact = %d", rec.Code)
	}
	rec = s.do("POST", "/cabinet/settings", form(url.Values{"brand_name": {"Acme"}, "contact_url": {"https://t.me/acme"}, "contact_label": {"Telegram"}, "currency": {"EUR"}, "lang": {"en"}}), nil, sess)
	if rec.Code != http.StatusSeeOther {
		t.Fatalf("settings save = %d", rec.Code)
	}
	if st, _ := content.LoadSettings(s.app); st.ContactURL != "https://t.me/acme" || st.Preset != preset.Corporate {
		t.Fatalf("settings %+v", st)
	}

	// contact form stores a lead
	rec = s.do("POST", "/contact", form(url.Values{"name": {"Bob"}, "contact": {"bob@example.test"}, "message": {"Hi"}}), nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("lead = %d", rec.Code)
	}
	if n, _ := s.app.CountRecords("leads"); n != 1 {
		t.Fatalf("leads = %d", n)
	}

	// sign-out invalidates the token
	if rec := s.do("POST", "/cabinet/logout", form(url.Values{}), nil, sess); rec.Code != http.StatusSeeOther {
		t.Fatalf("logout = %d", rec.Code)
	}
	if rec := s.get("/cabinet", sess); rec.Code != http.StatusSeeOther {
		t.Fatalf("old session still works: %d", rec.Code)
	}
}

func TestLoginRateLimit(t *testing.T) {
	s := newSite(t, preset.Blog)
	var last int
	for i := 0; i < 6; i++ {
		last = s.do("POST", "/cabinet/login", form(url.Values{"email": {"x@example.test"}, "password": {"nope-nope-nope"}}), nil).Code
	}
	if last != http.StatusTooManyRequests {
		t.Fatalf("6th attempt = %d, want 429", last)
	}
}
