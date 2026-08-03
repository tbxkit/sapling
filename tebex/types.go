package tebex

// Monetary amounts (Package.Price, Discount.Original, Basket.Price) are
// plain float64, not a distinct Money type. An earlier version of this
// package used one; real theme code multiplies a price directly
// (package.quantity * package.price|money, from checkout.html), and the
// engine's arithmetic only recognizes int/int64/float64 by exact type —
// a distinct numeric type is invisible to it. float64 is both simpler
// and the only choice that actually works against real theme code; see
// the money filter in functions.go for the {{ price|money }} formatting
// Tebex's own docs document.

// Image mirrors package.image.url / package.image.borderless, seen
// wherever a real theme renders a package's artwork, e.g.:
//
//	<img src="{{ package.image.url }}" class="{% if package.image.borderless %}img-rounded{% else %}img-thumbnail{% endif %}" />
type Image struct {
	URL        string
	Borderless bool
}

// GetAttr implements sapling.AttrGetter.
func (i Image) GetAttr(name string) (any, bool) {
	switch name {
	case "url":
		return i.URL, true
	case "borderless":
		return i.Borderless, true
	}
	return nil, false
}

// Discount mirrors package.discount.applied / package.discount.original,
// used to show a struck-through original price next to a discounted one:
//
//	{% if package.discount.applied %}<del>{{ package.discount.original|money }}</del>{% endif %}
type Discount struct {
	Applied  bool
	Original float64
}

// GetAttr implements sapling.AttrGetter.
func (d Discount) GetAttr(name string) (any, bool) {
	switch name {
	case "applied":
		return d.Applied, true
	case "original":
		return d.Original, true
	}
	return nil, false
}

// Package mirrors the package.* attributes real themes reference, both
// for a basket line item and a category-listing entry: package.id,
// .name, .price, .currency, .image.url, .description (rendered with
// |raw), .discount.*, .quantity, .disableQuantity, .customPrice.
type Package struct {
	ID              int
	Name            string
	Price           float64
	Currency        string
	Image           Image
	Description     string
	Discount        Discount
	Quantity        int
	DisableQuantity bool
	CustomPrice     bool
}

// GetAttr implements sapling.AttrGetter.
func (p Package) GetAttr(name string) (any, bool) {
	switch name {
	case "id":
		return p.ID, true
	case "name":
		return p.Name, true
	case "price":
		return p.Price, true
	case "currency":
		return p.Currency, true
	case "image":
		return p.Image, true
	case "description":
		return p.Description, true
	case "discount":
		return p.Discount, true
	case "quantity":
		return p.Quantity, true
	case "disableQuantity":
		return p.DisableQuantity, true
	case "customPrice":
		return p.CustomPrice, true
	}
	return nil, false
}

// Basket mirrors the basket.* attributes real themes reference:
//
//	{% for package in basket.packages %}...{% endfor %}
//	{{ basket.price|money }} {{ basket.currency }}
//	{% if basket.username %}Welcome, {{ basket.ign }}{% else %}<a href="/login">Guest</a>{% endif %}
//
// Real themes check basket.username (or basket.ign) for login state
// rather than a separate customer object, so there's no Customer type
// here — it isn't a shape any observed real theme actually uses.
type Basket struct {
	Packages []Package
	Price    float64
	Currency string
	Username string
	IGN      string
}

// GetAttr implements sapling.AttrGetter.
func (b Basket) GetAttr(name string) (any, bool) {
	switch name {
	case "packages":
		return b.Packages, true
	case "price":
		return b.Price, true
	case "currency":
		return b.Currency, true
	case "username":
		return b.Username, true
	case "ign":
		return b.IGN, true
	case "count":
		return len(b.Packages), true
	}
	return nil, false
}

// Store mirrors the store.* attributes real themes reference:
// store.name, .currency, .logo, .favicon, .css (rendered with |raw, e.g.
// <style>{{ store.css|raw }}</style>), .useCheckout, .googleAnalytics.
type Store struct {
	Name            string
	Currency        string
	Logo            string
	Favicon         string
	CSS             string
	UseCheckout     bool
	GoogleAnalytics string
}

// GetAttr implements sapling.AttrGetter.
func (s Store) GetAttr(name string) (any, bool) {
	switch name {
	case "name":
		return s.Name, true
	case "currency":
		return s.Currency, true
	case "logo":
		return s.Logo, true
	case "favicon":
		return s.Favicon, true
	case "css":
		return s.CSS, true
	case "useCheckout":
		return s.UseCheckout, true
	case "googleAnalytics":
		return s.GoogleAnalytics, true
	}
	return nil, false
}
