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
}

const discountBadgeSwitch = "discount-badge"

// withBadge returns a copy of p with the badge set when on and discounted.
// It never writes to the products map.
func withBadge(p Product, on bool) Product {
	if on && p.DiscountPercent > 0 {
		p.DiscountBadge = fmt.Sprintf("-%d%%", p.DiscountPercent)
	}
	return p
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
	on := SwitchOn(discountBadgeSwitch)
	out := make([]Product, 0, len(ids))
	for _, id := range ids {
		out = append(out, withBadge(products[id], on))
	}
	writeJSON(w, http.StatusOK, out)
}

func getProduct(w http.ResponseWriter, r *http.Request) {
	p, ok := products[r.PathValue("id")]
	if !ok {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "unknown product"})
		return
	}
	writeJSON(w, http.StatusOK, withBadge(p, SwitchOn(discountBadgeSwitch)))
}
