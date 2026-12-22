// Package catalog is the demo product-catalog API.
package catalog

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"sort"
)

// Product is one catalog entry. DiscountPercent is 0 when there is no
// active discount.
type Product struct {
	ID              string `json:"id"`
	Name            string `json:"name"`
	PriceCents      int    `json:"price_cents"`
	DiscountPercent int    `json:"discount_percent"`
	// DiscountBadge is set only in responses while switch `discount-badge`
	// is on; never stored.
	DiscountBadge string `json:"discount_badge,omitempty"`
	// FreeShipping is set only in responses while switch
	// `free-shipping-hint` is on and PriceCents >= 5000; never stored.
	FreeShipping bool `json:"free_shipping,omitempty"`
	// GiftWrapCents is set only in responses while switch
	// `gift-wrap-option` is on; never stored. When on it is always
	// giftWrapCents (499), so omitempty drops the key only when the switch
	// is off: an absent key means off, never 0 or null.
	GiftWrapCents int `json:"gift_wrap_cents,omitempty"`
}

const (
	discountBadgeSwitch        = "discount-badge"
	freeShippingSwitch         = "free-shipping-hint"
	freeShippingThresholdCents = 5000
	giftWrapSwitch             = "gift-wrap-option"
	giftWrapCents              = 499
)

// withBadge returns a copy of p with the badge set when on and discounted.
// It never writes to the products map.
func withBadge(p Product, on bool) Product {
	if on && p.DiscountPercent > 0 {
		p.DiscountBadge = fmt.Sprintf("-%d%%", p.DiscountPercent)
	}
	return p
}

// withFreeShipping returns a copy of p with FreeShipping set when on and
// p.PriceCents >= freeShippingThresholdCents. It never writes to the
// products map.
func withFreeShipping(p Product, on bool) Product {
	if on && p.PriceCents >= freeShippingThresholdCents {
		p.FreeShipping = true
	}
	return p
}

// withGiftWrap returns a copy of p with GiftWrapCents set to giftWrapCents
// when on. It never writes to the products map.
func withGiftWrap(p Product, on bool) Product {
	if on {
		p.GiftWrapCents = giftWrapCents
	}
	return p
}

// decorate applies every response-only field. Both handlers use it so
// list and single responses cannot diverge. Each helper reads only stored
// fields and writes only its own field, so application order does not
// affect values; struct field order sets JSON key order.
func decorate(p Product, badgeOn, shipOn, wrapOn bool) Product {
	return withGiftWrap(withFreeShipping(withBadge(p, badgeOn), shipOn), wrapOn)
}

var products = map[string]Product{
	"widget":  {ID: "widget", Name: "Widget", PriceCents: 1999, DiscountPercent: 20},
	"gadget":  {ID: "gadget", Name: "Gadget", PriceCents: 4999, DiscountPercent: 0},
	"gizmo":   {ID: "gizmo", Name: "Gizmo", PriceCents: 999, DiscountPercent: 50},
	"doohick": {ID: "doohick", Name: "Doohickey", PriceCents: 12345, DiscountPercent: 0},
}

// flagFile is the subset of the flagd format the demo reads: boolean flags
// with named variants and a default variant. No targeting.
type flagFile struct {
	Flags map[string]struct {
		State          string          `json:"state"`
		DefaultVariant string          `json:"defaultVariant"`
		Variants       map[string]bool `json:"variants"`
	} `json:"flags"`
}

// SwitchOn reports whether the named boolean switch is on. A missing file,
// missing flag, disabled flag, or malformed config all read as off: switches
// fail closed.
func SwitchOn(name string) bool {
	path := os.Getenv("FLAGS_FILE")
	if path == "" {
		path = "flags/flags.flagd.json"
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return false
	}
	var ff flagFile
	if err := json.Unmarshal(data, &ff); err != nil {
		return false
	}
	flag, ok := ff.Flags[name]
	if !ok || flag.State != "ENABLED" {
		return false
	}
	return flag.Variants[flag.DefaultVariant]
}

// Handler returns the catalog HTTP handler.
func Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /products", listProducts)
	mux.HandleFunc("GET /products/{id}", getProduct)
	return mux
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func listProducts(w http.ResponseWriter, r *http.Request) {
	ids := make([]string, 0, len(products))
	for id := range products {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	badgeOn := SwitchOn(discountBadgeSwitch)
	shipOn := SwitchOn(freeShippingSwitch)
	wrapOn := SwitchOn(giftWrapSwitch)
	out := make([]Product, 0, len(ids))
	for _, id := range ids {
		out = append(out, decorate(products[id], badgeOn, shipOn, wrapOn))
	}
	writeJSON(w, http.StatusOK, out)
}

func getProduct(w http.ResponseWriter, r *http.Request) {
	p, ok := products[r.PathValue("id")]
	if !ok {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "unknown product"})
		return
	}
	writeJSON(w, http.StatusOK, decorate(p, SwitchOn(discountBadgeSwitch), SwitchOn(freeShippingSwitch), SwitchOn(giftWrapSwitch)))
}
