// Package view is the contract between data and markup: typed view models
// that templ components receive. Screens and blocks never see a PocketBase
// record; internal/content maps records to these structs. Change the schema
// or the markup independently, and keep this file the single meeting point.
package view

// Site is the brand and navigation every page shares.
type Site struct {
	Brand     string
	Tagline   string
	About     string
	Lang      string
	Preset    string
	BaseURL   string
	Nav       []NavLink
	Contact   Contact
	HasCart   bool
	CartCount int
	Year      int
}

// NavLink is one header or footer link. Label is display text.
type NavLink struct {
	Label   string
	Href    string
	Icon    string
	Current bool
}

// Contact is the one seller contact link set in the cabinet. Href is empty
// until the owner sets it.
type Contact struct {
	Label   string
	Href    string
	Prefill string // "mailto", "whatsapp" or "": how the order message can travel
}

// Image is a cover. Src is empty when the record has none.
type Image struct {
	Src string
	Alt string
}

// Card is one item of a list (article, case, service, product).
type Card struct {
	Title   string
	Href    string
	Excerpt string
	Meta    string // date, client, price note
	Price   string // formatted, products only
	Image   Image
}

// Meta is a label/value pair on a detail page (client, result, tags).
type Meta struct {
	Label string
	Value string
}

// Detail is a full item page.
type Detail struct {
	Slug     string
	Title    string
	Excerpt  string
	BodyHTML string // sanitized HTML rendered from markdown
	Image    Image
	Date     string
	Meta     []Meta
	Price    string
	InStock  bool
	Product  bool
}

// CartLine is one priced line of the cart (prices from the DB).
type CartLine struct {
	Slug  string
	Title string
	Href  string
	Qty   int
	Price string
	Total string
	Image Image
}

// Cart is the cart page.
type Cart struct {
	Lines []CartLine
	Total string
	Count int
}

// Order is the order request page: the message the buyer copies and the
// one contact button. Buyer values are echoed back, never stored.
type Order struct {
	Cart        Cart
	Message     string
	Template    string
	Subject     string
	ContactHref string
	BuyerName   string
	BuyerReach  string
	BuyerNote   string
}

// Lead is one contact-form submission (corporate preset).
type Lead struct {
	Name    string
	Contact string
	Message string
	Date    string
}

// Row is one record in a cabinet list.
type Row struct {
	ID        string
	Title     string
	Status    string
	Updated   string
	EditHref  string
	PublicURL string
}

// Field is one input of a generated cabinet form.
type Field struct {
	Name     string
	Label    string
	Kind     string
	Value    string
	Checked  bool
	Required bool
	Max      int
	ImageSrc string
	Help     string
}

// Form is a cabinet create/edit form.
type Form struct {
	Section   string
	Title     string
	Action    string
	Fields    []Field
	Status    string
	Error     string
	Saved     bool
	PublicURL string
	DeleteURL string
	IsNew     bool
}

// Stat is a dashboard counter.
type Stat struct {
	Label string
	Value string
	Href  string
	Icon  string
}

// User is the signed-in cabinet user.
type User struct {
	Email string
	Name  string
	Role  string
	Admin bool
}
