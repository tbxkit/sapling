package tebextheme

import (
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"strings"
)

// Fixtures is compile-time preview data for a theme build: a stand-in for
// the store/basket/package/category/customer context a real Tebex storefront
// injects into every page at request time, so `sapling build`/`sapling
// serve` can render a theme that looks like a real, populated store instead
// of leaving every store.*/basket.*/package.* reference as an undefined
// placeholder.
//
// This is deliberately NOT the Tebex data model tebextheme/doc.go says this
// package will never own. That reasoning still holds: there is no live
// Store/Basket/Package API type here, and Fixtures doesn't attempt to be
// one — it never talks to the Headless API, never reflects what's actually
// in a real customer's basket, and isn't wired into tebexruntime's
// browser-side behavior at all. It exists purely to give a template author
// something realistic to look at while editing a theme, exactly the way a
// design tool's "Lorem Ipsum" placeholder text works: fixed, hand-authored,
// and disposable. Types here are named Fixture* specifically so they're
// never mistaken for a future generated SDK's real Store/Basket/Package
// types, if one appears — those would be a different, live-data package,
// not this one.
//
// It's also unrelated to schema.json/Schema: that file backs the config()
// function's theme-author-configurable settings (nav style, colors, that
// sort of thing). fixtures.json backs the storefront *content* a theme
// renders (store name, categories, basket contents) — two independent
// concerns that happen to both be theme-root JSON files.
//
// The shape here was reverse-engineered from a real bridge server
// (C-h-a-r/Tebex-Legacy-Render on GitHub) that reconstructs Tebex's old
// server-side-injected Twig context via the Headless API, cross-checked
// against its actual theme templates. See LoadFixtures.
type Fixtures struct {
	Store      *FixtureStore     `json:"store,omitempty"`
	Basket     *FixtureBasket    `json:"basket,omitempty"`
	Package    *FixturePackage   `json:"package,omitempty"`
	Category   *FixtureCategory  `json:"category,omitempty"`
	Categories []FixtureCategory `json:"categories,omitempty"`
	Index      *FixtureIndex     `json:"index,omitempty"`
	Page       *FixturePage      `json:"page,omitempty"`
	Customer   *FixtureCustomer  `json:"customer,omitempty"`

	// Modules is a single pre-rendered HTML string. Real themes only ever
	// do {{ modules|raw }}, never loop over structured module data, so
	// that's all Fixtures models too — building an actual module-rendering
	// system is a separate, future piece of work.
	Modules string `json:"modules,omitempty"`

	// Extra holds every other field in the file; see decodeFixture.
	Extra map[string]any `json:"-"`
}

// UnmarshalJSON implements json.Unmarshaler; see decodeFixture.
func (f *Fixtures) UnmarshalJSON(data []byte) (err error) {
	type plain Fixtures // without this method, or decoding would never end
	f.Extra, err = decodeFixture(data, (*plain)(f))
	return err
}

// FixtureStore mirrors store.* in a real Tebex theme: {{ store.name }},
// {{ store.currency }}, {% for category in store.categories %}, etc.
type FixtureStore struct {
	Name       string            `json:"name"`
	Locale     string            `json:"locale"`
	Favicon    string            `json:"favicon"`
	Logo       string            `json:"logo"`
	CSS        string            `json:"css"`
	Currency   string            `json:"currency"`
	NoLogin    bool              `json:"noLogin"`
	Categories []FixtureCategory `json:"categories,omitempty"`
	// Pages isn't further specified by the confirmed shape beyond
	// "pages[]" (a store's nav-page listing), so it's left open-ended
	// rather than guessed at.
	Pages []any `json:"pages,omitempty"`

	// Extra holds every other field in the file; see decodeFixture.
	Extra map[string]any `json:"-"`
}

// UnmarshalJSON implements json.Unmarshaler; see decodeFixture.
func (f *FixtureStore) UnmarshalJSON(data []byte) (err error) {
	type plain FixtureStore // without this method, or decoding would never end
	f.Extra, err = decodeFixture(data, (*plain)(f))
	return err
}

// GetAttr implements sapling.AttrGetter so {{ store.name }} resolves
// without the engine needing to reflect into exported Go field names (see
// ssg.Config.GetAttr for the same pattern).
func (s *FixtureStore) GetAttr(name string) (any, bool) {
	if s == nil {
		return nil, false
	}
	switch name {
	case "name":
		return s.Name, true
	case "locale":
		return s.Locale, true
	case "favicon":
		return s.Favicon, true
	case "logo":
		return s.Logo, true
	case "css":
		return s.CSS, true
	case "currency":
		return s.Currency, true
	case "noLogin":
		return s.NoLogin, true
	case "categories":
		return s.Categories, true
	case "pages":
		return s.Pages, true
	}
	v, ok := s.Extra[name]
	return v, ok
}

// FixtureCategory mirrors category.* — both a category detail page's own
// context and one entry of store.categories[]/category.subcategories[].
type FixtureCategory struct {
	ID            any               `json:"id"`
	Slug          string            `json:"slug"`
	Name          string            `json:"name"`
	Image         string            `json:"image"`
	Active        bool              `json:"active"`
	Description   string            `json:"description"`
	DisplayType   string            `json:"displayType"`
	Subcategories []FixtureCategory `json:"subcategories,omitempty"`
	Packages      []FixturePackage  `json:"packages,omitempty"`

	// Extra holds every other field in the file; see decodeFixture.
	Extra map[string]any `json:"-"`
}

// UnmarshalJSON implements json.Unmarshaler; see decodeFixture.
func (f *FixtureCategory) UnmarshalJSON(data []byte) (err error) {
	type plain FixtureCategory // without this method, or decoding would never end
	f.Extra, err = decodeFixture(data, (*plain)(f))
	return err
}

// GetAttr implements sapling.AttrGetter; see FixtureStore.GetAttr.
func (c FixtureCategory) GetAttr(name string) (any, bool) {
	switch name {
	case "id":
		return c.ID, true
	case "slug":
		return c.Slug, true
	case "name":
		return c.Name, true
	case "image":
		return c.Image, true
	case "active":
		return c.Active, true
	case "description":
		return c.Description, true
	case "displayType":
		return c.DisplayType, true
	case "subcategories":
		return c.Subcategories, true
	case "packages":
		return c.Packages, true
	}
	v, ok := c.Extra[name]
	return v, ok
}

// FixtureDiscount mirrors package.discount — see FixturePackage.
type FixtureDiscount struct {
	Applied  bool    `json:"applied"`
	Original float64 `json:"original"`

	// Extra holds every other field in the file; see decodeFixture.
	Extra map[string]any `json:"-"`
}

// UnmarshalJSON implements json.Unmarshaler; see decodeFixture.
func (f *FixtureDiscount) UnmarshalJSON(data []byte) (err error) {
	type plain FixtureDiscount // without this method, or decoding would never end
	f.Extra, err = decodeFixture(data, (*plain)(f))
	return err
}

// GetAttr implements sapling.AttrGetter; see FixtureStore.GetAttr.
func (d FixtureDiscount) GetAttr(name string) (any, bool) {
	switch name {
	case "applied":
		return d.Applied, true
	case "original":
		return d.Original, true
	}
	v, ok := d.Extra[name]
	return v, ok
}

// FixturePackage mirrors package.* — a single purchasable package, both a
// package detail page's own context and one entry of
// category.packages[]. Price fields are plain numbers, not pre-formatted
// strings: the money filter (see MoneyFilter) does that formatting, not
// this fixture data.
type FixturePackage struct {
	ID            any              `json:"id"`
	Identifier    string           `json:"identifier"`
	Name          string           `json:"name"`
	Type          string           `json:"type"`
	Price         float64          `json:"price"`
	CustomPrice   bool             `json:"customPrice"`
	Purchasable   bool             `json:"purchasable"`
	Reason        string           `json:"reason"`
	Discount      *FixtureDiscount `json:"discount,omitempty"`
	Description   string           `json:"description"`
	Media         []any            `json:"media,omitempty"`
	CountdownEnds any              `json:"countdownEnds,omitempty"`

	// Extra holds every other field in the file; see decodeFixture.
	Extra map[string]any `json:"-"`
}

// UnmarshalJSON implements json.Unmarshaler; see decodeFixture.
func (f *FixturePackage) UnmarshalJSON(data []byte) (err error) {
	type plain FixturePackage // without this method, or decoding would never end
	f.Extra, err = decodeFixture(data, (*plain)(f))
	return err
}

// GetAttr implements sapling.AttrGetter; see FixtureStore.GetAttr.
func (p FixturePackage) GetAttr(name string) (any, bool) {
	switch name {
	case "id":
		return p.ID, true
	case "identifier":
		return p.Identifier, true
	case "name":
		return p.Name, true
	case "type":
		return p.Type, true
	case "price":
		return p.Price, true
	case "customPrice":
		return p.CustomPrice, true
	case "purchasable":
		return p.Purchasable, true
	case "reason":
		return p.Reason, true
	case "discount":
		if p.Discount == nil {
			return nil, true
		}
		return p.Discount, true
	case "description":
		return p.Description, true
	case "media":
		return p.Media, true
	case "countdownEnds":
		return p.CountdownEnds, true
	}
	v, ok := p.Extra[name]
	return v, ok
}

// FixtureBasketPackage mirrors one entry of basket.packages[] — a package
// as it sits in a basket, distinct from FixturePackage's category-listing
// shape (it carries quantity/expiry/options instead of discount/media).
type FixtureBasketPackage struct {
	ID              any     `json:"id"`
	Identifier      string  `json:"identifier"`
	Name            string  `json:"name"`
	Type            string  `json:"type"`
	Price           float64 `json:"price"`
	Quantity        int     `json:"quantity"`
	DisableQuantity bool    `json:"disableQuantity"`
	ExpiryPeriod    string  `json:"expiryPeriod"`
	// Options isn't further specified by the confirmed shape beyond
	// "options[]", so it's left open-ended rather than guessed at.
	Options []any `json:"options,omitempty"`

	// Extra holds every other field in the file; see decodeFixture.
	Extra map[string]any `json:"-"`
}

// UnmarshalJSON implements json.Unmarshaler; see decodeFixture.
func (f *FixtureBasketPackage) UnmarshalJSON(data []byte) (err error) {
	type plain FixtureBasketPackage // without this method, or decoding would never end
	f.Extra, err = decodeFixture(data, (*plain)(f))
	return err
}

// GetAttr implements sapling.AttrGetter; see FixtureStore.GetAttr.
func (p FixtureBasketPackage) GetAttr(name string) (any, bool) {
	switch name {
	case "id":
		return p.ID, true
	case "identifier":
		return p.Identifier, true
	case "name":
		return p.Name, true
	case "type":
		return p.Type, true
	case "price":
		return p.Price, true
	case "quantity":
		return p.Quantity, true
	case "disableQuantity":
		return p.DisableQuantity, true
	case "expiryPeriod":
		return p.ExpiryPeriod, true
	case "options":
		return p.Options, true
	}
	v, ok := p.Extra[name]
	return v, ok
}

// FixtureBasket mirrors basket.* — the current session's basket.
type FixtureBasket struct {
	ID       any                    `json:"id"`
	Ident    string                 `json:"ident"`
	Username string                 `json:"username"`
	IGN      string                 `json:"ign"`
	UUID     string                 `json:"uuid"`
	Currency string                 `json:"currency"`
	Price    float64                `json:"price"`
	Packages []FixtureBasketPackage `json:"packages,omitempty"`
	Coupons  []any                  `json:"coupons,omitempty"`
	// Links isn't further specified by the confirmed shape beyond
	// "links", so it's left open-ended rather than guessed at.
	Links any `json:"links,omitempty"`

	// Extra holds every other field in the file; see decodeFixture.
	Extra map[string]any `json:"-"`
}

// UnmarshalJSON implements json.Unmarshaler; see decodeFixture.
func (f *FixtureBasket) UnmarshalJSON(data []byte) (err error) {
	type plain FixtureBasket // without this method, or decoding would never end
	f.Extra, err = decodeFixture(data, (*plain)(f))
	return err
}

// GetAttr implements sapling.AttrGetter; see FixtureStore.GetAttr.
func (b *FixtureBasket) GetAttr(name string) (any, bool) {
	if b == nil {
		return nil, false
	}
	switch name {
	case "id":
		return b.ID, true
	case "ident":
		return b.Ident, true
	case "username":
		return b.Username, true
	case "ign":
		return b.IGN, true
	case "uuid":
		return b.UUID, true
	case "currency":
		return b.Currency, true
	case "price":
		return b.Price, true
	case "packages":
		return b.Packages, true
	case "coupons":
		return b.Coupons, true
	case "links":
		return b.Links, true
	}
	v, ok := b.Extra[name]
	return v, ok
}

// FixtureIndex mirrors index.* — the storefront home page's own context.
type FixtureIndex struct {
	Description string `json:"description"`

	// Extra holds every other field in the file; see decodeFixture.
	Extra map[string]any `json:"-"`
}

// UnmarshalJSON implements json.Unmarshaler; see decodeFixture.
func (f *FixtureIndex) UnmarshalJSON(data []byte) (err error) {
	type plain FixtureIndex // without this method, or decoding would never end
	f.Extra, err = decodeFixture(data, (*plain)(f))
	return err
}

// GetAttr implements sapling.AttrGetter; see FixtureStore.GetAttr.
func (i *FixtureIndex) GetAttr(name string) (any, bool) {
	if i == nil {
		return nil, false
	}
	if name == "description" {
		return i.Description, true
	}
	v, ok := i.Extra[name]
	return v, ok
}

// FixturePageMessage mirrors page.message — a flash-style notice (e.g. "you
// must log in to view this page").
type FixturePageMessage struct {
	Type    string `json:"type"`
	Display bool   `json:"display"`
	Text    string `json:"text"`

	// Extra holds every other field in the file; see decodeFixture.
	Extra map[string]any `json:"-"`
}

// UnmarshalJSON implements json.Unmarshaler; see decodeFixture.
func (f *FixturePageMessage) UnmarshalJSON(data []byte) (err error) {
	type plain FixturePageMessage // without this method, or decoding would never end
	f.Extra, err = decodeFixture(data, (*plain)(f))
	return err
}

// GetAttr implements sapling.AttrGetter; see FixtureStore.GetAttr.
func (m FixturePageMessage) GetAttr(name string) (any, bool) {
	switch name {
	case "type":
		return m.Type, true
	case "display":
		return m.Display, true
	case "text":
		return m.Text, true
	}
	v, ok := m.Extra[name]
	return v, ok
}

// FixturePage mirrors page.* — metadata about whichever page is currently
// rendering (title, breadcrumb category, any flash message).
type FixturePage struct {
	Title    string              `json:"title"`
	Category any                 `json:"category"`
	MetaData any                 `json:"metaData"`
	Message  *FixturePageMessage `json:"message,omitempty"`

	// Extra holds every other field in the file; see decodeFixture.
	Extra map[string]any `json:"-"`
}

// UnmarshalJSON implements json.Unmarshaler; see decodeFixture.
func (f *FixturePage) UnmarshalJSON(data []byte) (err error) {
	type plain FixturePage // without this method, or decoding would never end
	f.Extra, err = decodeFixture(data, (*plain)(f))
	return err
}

// GetAttr implements sapling.AttrGetter; see FixtureStore.GetAttr.
func (p *FixturePage) GetAttr(name string) (any, bool) {
	if p == nil {
		return nil, false
	}
	switch name {
	case "title":
		return p.Title, true
	case "category":
		return p.Category, true
	case "metaData":
		return p.MetaData, true
	case "message":
		if p.Message == nil {
			return nil, true
		}
		return p.Message, true
	}
	v, ok := p.Extra[name]
	return v, ok
}

// FixtureCustomer mirrors customer.* — the logged-in customer, if any.
// Not part of the Tebex-Legacy-Render reference project's own confirmed
// shape, but used by sapling's own tebex_fixture_test.go and real theme
// checkout pages ({{ customer.email }}), so it's included here too.
type FixtureCustomer struct {
	Name  string `json:"name"`
	Email string `json:"email"`

	// Extra holds every other field in the file; see decodeFixture.
	Extra map[string]any `json:"-"`
}

// UnmarshalJSON implements json.Unmarshaler; see decodeFixture.
func (f *FixtureCustomer) UnmarshalJSON(data []byte) (err error) {
	type plain FixtureCustomer // without this method, or decoding would never end
	f.Extra, err = decodeFixture(data, (*plain)(f))
	return err
}

// GetAttr implements sapling.AttrGetter; see FixtureStore.GetAttr.
func (c *FixtureCustomer) GetAttr(name string) (any, bool) {
	if c == nil {
		return nil, false
	}
	switch name {
	case "name":
		return c.Name, true
	case "email":
		return c.Email, true
	}
	v, ok := c.Extra[name]
	return v, ok
}

// decodeFixture decodes data into known, a pointer to a struct, and returns
// the fields known has no place for. Templates can read those as well: real
// themes use more fields than are modeled here, and dropping one would render
// the wrong thing without a warning.
func decodeFixture(data []byte, known any) (map[string]any, error) {
	if err := json.Unmarshal(data, known); err != nil {
		return nil, err
	}
	var extra map[string]any
	if err := json.Unmarshal(data, &extra); err != nil {
		return nil, err
	}
	t := reflect.TypeOf(known).Elem()
	for i := range t.NumField() {
		name, _, _ := strings.Cut(t.Field(i).Tag.Get("json"), ",")
		delete(extra, name)
	}
	return extra, nil
}

// LoadFixtures reads sourceDir/fixtures.json. A theme with no fixtures.json
// is not an error — the overwhelming majority of themes won't have one —
// LoadFixtures returns (nil, nil), and RenderVars on a nil *Fixtures
// returns an empty map, matching LoadSchema/Schema.Defaults' own
// nil-safety pattern exactly. Malformed JSON is a real error rather than
// silently ignored, for the same reason LoadSchema treats a malformed
// schema.json as an error: a theme author who takes the time to write a
// fixtures.json should be told when it's broken, not have it silently
// vanish into "no fixtures" behavior.
func LoadFixtures(sourceDir string) (*Fixtures, error) {
	data, err := os.ReadFile(filepath.Join(sourceDir, "fixtures.json"))
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("read fixtures.json: %w", err)
	}

	var f Fixtures
	if err := json.Unmarshal(data, &f); err != nil {
		return nil, fmt.Errorf("decode fixtures.json: %w", err)
	}
	return &f, nil
}

// RenderVars flattens Fixtures into the top-level render-var map
// Render/RenderString expect — the same top-level shape real Tebex themes
// already assume store/basket/package/category/customer arrive in (see
// tebex_fixture_test.go and realtheme_validation_test.go), not nested
// under a single "fixtures" key. Only keys the fixture data actually set
// are populated, so a template's own |default(...) fallbacks still apply
// to whatever a fixtures.json leaves out. Safe to call on a nil *Fixtures,
// matching Schema.Defaults' nil-safety pattern: it returns an empty map,
// so a theme with no fixtures.json builds exactly as it did before this
// existed.
func (f *Fixtures) RenderVars() map[string]any {
	out := map[string]any{}
	if f == nil {
		return out
	}
	maps.Copy(out, f.Extra)
	if f.Store != nil {
		out["store"] = f.Store
	}
	if f.Basket != nil {
		out["basket"] = f.Basket
	}
	if f.Package != nil {
		out["package"] = f.Package
	}
	if f.Category != nil {
		out["category"] = f.Category
	}
	if f.Categories != nil {
		out["categories"] = f.Categories
	}
	if f.Index != nil {
		out["index"] = f.Index
	}
	if f.Page != nil {
		out["page"] = f.Page
	}
	if f.Customer != nil {
		out["customer"] = f.Customer
	}
	if f.Modules != "" {
		out["modules"] = f.Modules
	}
	return out
}
