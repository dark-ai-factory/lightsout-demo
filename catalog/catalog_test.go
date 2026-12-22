package catalog

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func get(t *testing.T, path string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
	return rec
}

func TestListProducts(t *testing.T) {
	rec := get(t, "/products")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	var got []Product
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if len(got) != 4 || got[0].ID != "doohick" {
		t.Fatalf("unexpected list: %+v", got)
	}
}

func TestGetProduct(t *testing.T) {
	rec := get(t, "/products/widget")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	var got Product
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.PriceCents != 1999 || got.DiscountPercent != 20 {
		t.Fatalf("unexpected product: %+v", got)
	}
}

func TestGetUnknownProduct(t *testing.T) {
	if rec := get(t, "/products/nope"); rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", rec.Code)
	}
}

func TestSwitchOnFailsClosed(t *testing.T) {
	t.Setenv("FLAGS_FILE", filepath.Join(t.TempDir(), "missing.json"))
	if SwitchOn("anything") {
		t.Fatal("missing flag file must read as off")
	}

	path := filepath.Join(t.TempDir(), "flags.flagd.json")
	content := `{"flags":{"demo":{"state":"ENABLED","defaultVariant":"on","variants":{"on":true,"off":false}}}}`
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("FLAGS_FILE", path)
	if !SwitchOn("demo") {
		t.Fatal("enabled flag with defaultVariant on must read as on")
	}
	if SwitchOn("absent") {
		t.Fatal("absent flag must read as off")
	}
}

const realFlags = "../flags/flags.flagd.json"

const badgeOnFlags = `{"flags":{"discount-badge":{"state":"ENABLED","defaultVariant":"on","variants":{"on":true,"off":false}}}}`
const badgeOffFlags = `{"flags":{"discount-badge":{"state":"ENABLED","defaultVariant":"off","variants":{"on":true,"off":false}}}}`

func withFlags(t *testing.T, content string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "flags.flagd.json")
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("FLAGS_FILE", path)
}

func rawGet(t *testing.T, path string) map[string]any {
	t.Helper()
	rec := get(t, path)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET %s status = %d, want 200", path, rec.Code)
	}
	var m map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &m); err != nil {
		t.Fatal(err)
	}
	return m
}

func rawGetList(t *testing.T, path string) []map[string]any {
	t.Helper()
	rec := get(t, path)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET %s status = %d, want 200", path, rec.Code)
	}
	var l []map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &l); err != nil {
		t.Fatal(err)
	}
	return l
}

func assertBadge(t *testing.T, m map[string]any, want string) {
	t.Helper()
	v, present := m["discount_badge"]
	if want == "" {
		if present {
			t.Fatalf("%v: discount_badge present (%v), want absent", m["id"], v)
		}
		return
	}
	if v != want {
		t.Fatalf("%v: discount_badge = %v (present=%v), want %q", m["id"], v, present, want)
	}
}

func TestDeclaredSwitchDefaultsOff(t *testing.T) {
	t.Setenv("FLAGS_FILE", realFlags)
	if SwitchOn("discount-badge") {
		t.Fatal("discount-badge must default off")
	}
	data, err := os.ReadFile(realFlags)
	if err != nil {
		t.Fatal(err)
	}
	var ff flagFile
	if err := json.Unmarshal(data, &ff); err != nil {
		t.Fatal(err)
	}
	flag, ok := ff.Flags["discount-badge"]
	if !ok {
		t.Fatal("discount-badge not declared")
	}
	if flag.State != "ENABLED" || flag.DefaultVariant != "off" {
		t.Fatalf("flag = %+v, want state ENABLED and defaultVariant off", flag)
	}
}

func TestBadgeOff_GetUnchanged(t *testing.T) {
	t.Setenv("FLAGS_FILE", realFlags)
	rec := get(t, "/products/widget")
	want := `{"id":"widget","name":"Widget","price_cents":1999,"discount_percent":20}` + "\n"
	if rec.Code != http.StatusOK || rec.Body.String() != want {
		t.Fatalf("status=%d body=%q, want 200 %q", rec.Code, rec.Body.String(), want)
	}
}

func TestBadgeOff_ListUnchanged(t *testing.T) {
	t.Setenv("FLAGS_FILE", realFlags)
	for _, p := range rawGetList(t, "/products") {
		if _, present := p["discount_badge"]; present {
			t.Fatalf("%v: discount_badge present with switch off", p["id"])
		}
	}
	rec := get(t, "/products")
	want := `[{"id":"doohick","name":"Doohickey","price_cents":12345,"discount_percent":0},` +
		`{"id":"gadget","name":"Gadget","price_cents":4999,"discount_percent":0},` +
		`{"id":"gizmo","name":"Gizmo","price_cents":999,"discount_percent":50},` +
		`{"id":"widget","name":"Widget","price_cents":1999,"discount_percent":20}]` + "\n"
	if rec.Code != http.StatusOK || rec.Body.String() != want {
		t.Fatalf("status=%d body=%q, want 200 %q", rec.Code, rec.Body.String(), want)
	}
}

func TestBadgeOn_GetDiscounted(t *testing.T) {
	withFlags(t, badgeOnFlags)
	assertBadge(t, rawGet(t, "/products/widget"), "-20%")
	assertBadge(t, rawGet(t, "/products/gizmo"), "-50%")
}

func TestBadgeOn_GetUndiscounted(t *testing.T) {
	withFlags(t, badgeOnFlags)
	assertBadge(t, rawGet(t, "/products/gadget"), "")
	assertBadge(t, rawGet(t, "/products/doohick"), "")
}

func TestBadgeOn_List(t *testing.T) {
	withFlags(t, badgeOnFlags)
	want := map[string]string{"doohick": "", "gadget": "", "gizmo": "-50%", "widget": "-20%"}
	list := rawGetList(t, "/products")
	if len(list) != len(want) {
		t.Fatalf("len(list) = %d, want %d", len(list), len(want))
	}
	for _, p := range list {
		id, _ := p["id"].(string)
		w, ok := want[id]
		if !ok {
			t.Fatalf("unexpected product %q", id)
		}
		assertBadge(t, p, w)
		single := rawGet(t, "/products/"+id)
		sv, sp := single["discount_badge"]
		lv, lp := p["discount_badge"]
		if sp != lp || sv != lv {
			t.Fatalf("%s: list badge (%v,%v) != single badge (%v,%v)", id, lv, lp, sv, sp)
		}
	}
}

func TestUnknownProduct404BothStates(t *testing.T) {
	for _, tc := range []struct {
		name  string
		flags string
	}{
		{"off", badgeOffFlags},
		{"on", badgeOnFlags},
	} {
		t.Run(tc.name, func(t *testing.T) {
			withFlags(t, tc.flags)
			rec := get(t, "/products/nope")
			want := `{"error":"unknown product"}` + "\n"
			if rec.Code != http.StatusNotFound || rec.Body.String() != want {
				t.Fatalf("status=%d body=%q, want 404 %q", rec.Code, rec.Body.String(), want)
			}
		})
	}
}

func TestBadgeDoesNotMutateCatalog(t *testing.T) {
	withFlags(t, badgeOnFlags)
	assertBadge(t, rawGet(t, "/products/widget"), "-20%")
	withFlags(t, badgeOffFlags)
	assertBadge(t, rawGet(t, "/products/widget"), "")
	for _, p := range rawGetList(t, "/products") {
		assertBadge(t, p, "")
	}
}

// flagsJSON builds a flag file with both switches declared, ENABLED,
// with the given default variants.
func flagsJSON(badgeOn, shipOn bool) string {
	variant := func(on bool) string {
		if on {
			return "on"
		}
		return "off"
	}
	return fmt.Sprintf(`{"flags":{`+
		`"discount-badge":{"state":"ENABLED","defaultVariant":%q,"variants":{"on":true,"off":false}},`+
		`"free-shipping-hint":{"state":"ENABLED","defaultVariant":%q,"variants":{"on":true,"off":false}}}}`,
		variant(badgeOn), variant(shipOn))
}

// assertFreeShipping checks the free_shipping key: want=false means the key
// must be ABSENT (not false); want=true means the value must be JSON true.
func assertFreeShipping(t *testing.T, m map[string]any, want bool) {
	t.Helper()
	v, present := m["free_shipping"]
	if !want {
		if present {
			t.Fatalf("%v: free_shipping present (%v), want absent", m["id"], v)
		}
		return
	}
	if v != true {
		t.Fatalf("%v: free_shipping = %v (present=%v), want true", m["id"], v, present)
	}
}

func TestDeclaredFreeShippingSwitchDefaultsOff(t *testing.T) {
	t.Setenv("FLAGS_FILE", realFlags)
	if SwitchOn("free-shipping-hint") {
		t.Fatal("free-shipping-hint must default off")
	}
	data, err := os.ReadFile(realFlags)
	if err != nil {
		t.Fatal(err)
	}
	var ff flagFile
	if err := json.Unmarshal(data, &ff); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"free-shipping-hint", "discount-badge"} {
		flag, ok := ff.Flags[name]
		if !ok {
			t.Fatalf("%s not declared", name)
		}
		if flag.State != "ENABLED" || flag.DefaultVariant != "off" {
			t.Fatalf("%s = %+v, want state ENABLED and defaultVariant off", name, flag)
		}
		if len(flag.Variants) != 2 || flag.Variants["on"] != true || flag.Variants["off"] != false {
			t.Fatalf("%s variants = %v, want {on:true, off:false}", name, flag.Variants)
		}
	}
}

func TestFreeShippingOff_NoFieldAnywhere(t *testing.T) {
	t.Setenv("FLAGS_FILE", realFlags)
	assertFreeShipping(t, rawGet(t, "/products/widget"), false)
	assertFreeShipping(t, rawGet(t, "/products/doohick"), false)
	for _, p := range rawGetList(t, "/products") {
		assertFreeShipping(t, p, false)
	}
}

func TestFreeShippingOn_GetDoohick(t *testing.T) {
	withFlags(t, flagsJSON(false, true))
	assertFreeShipping(t, rawGet(t, "/products/doohick"), true)
}

func TestFreeShippingOn_GetBelowThresholdOmitted(t *testing.T) {
	withFlags(t, flagsJSON(false, true))
	for _, id := range []string{"widget", "gizmo", "gadget"} {
		assertFreeShipping(t, rawGet(t, "/products/"+id), false)
	}
}

func TestFreeShippingThreshold(t *testing.T) {
	for _, tc := range []struct {
		on    bool
		price int
		want  bool
	}{
		{true, 4999, false},
		{true, 5000, true},
		{true, 5001, true},
		{false, 5000, false},
		{false, 12345, false},
	} {
		got := withFreeShipping(Product{PriceCents: tc.price}, tc.on).FreeShipping
		if got != tc.want {
			t.Errorf("withFreeShipping(price=%d, on=%v).FreeShipping = %v, want %v", tc.price, tc.on, got, tc.want)
		}
	}
}

func TestFreeShippingOn_List(t *testing.T) {
	withFlags(t, flagsJSON(false, true))
	want := map[string]bool{"doohick": true, "gadget": false, "gizmo": false, "widget": false}
	list := rawGetList(t, "/products")
	if len(list) != len(want) {
		t.Fatalf("len(list) = %d, want %d", len(list), len(want))
	}
	for _, p := range list {
		id, _ := p["id"].(string)
		w, ok := want[id]
		if !ok {
			t.Fatalf("unexpected product %q", id)
		}
		assertFreeShipping(t, p, w)
		single := rawGet(t, "/products/"+id)
		sv, sp := single["free_shipping"]
		lv, lp := p["free_shipping"]
		if sp != lp || sv != lv {
			t.Fatalf("%s: list free_shipping (%v,%v) != single free_shipping (%v,%v)", id, lv, lp, sv, sp)
		}
	}
}

func TestSwitchCombos_ByteExact(t *testing.T) {
	const (
		widgetPlain  = `{"id":"widget","name":"Widget","price_cents":1999,"discount_percent":20}`
		widgetBadge  = `{"id":"widget","name":"Widget","price_cents":1999,"discount_percent":20,"discount_badge":"-20%"}`
		doohickPlain = `{"id":"doohick","name":"Doohickey","price_cents":12345,"discount_percent":0}`
		doohickShip  = `{"id":"doohick","name":"Doohickey","price_cents":12345,"discount_percent":0,"free_shipping":true}`
		gadget       = `{"id":"gadget","name":"Gadget","price_cents":4999,"discount_percent":0}`
		gizmoPlain   = `{"id":"gizmo","name":"Gizmo","price_cents":999,"discount_percent":50}`
		gizmoBadge   = `{"id":"gizmo","name":"Gizmo","price_cents":999,"discount_percent":50,"discount_badge":"-50%"}`
	)
	list := func(items ...string) string {
		s := "["
		for i, it := range items {
			if i > 0 {
				s += ","
			}
			s += it
		}
		return s + "]"
	}
	for _, tc := range []struct {
		name            string
		badgeOn, shipOn bool
		widget, doohick string
		list            string
	}{
		{"A_off_off", false, false, widgetPlain, doohickPlain, list(doohickPlain, gadget, gizmoPlain, widgetPlain)},
		{"B_on_off", true, false, widgetBadge, doohickPlain, list(doohickPlain, gadget, gizmoBadge, widgetBadge)},
		{"C_off_on", false, true, widgetPlain, doohickShip, list(doohickShip, gadget, gizmoPlain, widgetPlain)},
		{"D_on_on", true, true, widgetBadge, doohickShip, list(doohickShip, gadget, gizmoBadge, widgetBadge)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			withFlags(t, flagsJSON(tc.badgeOn, tc.shipOn))
			for path, want := range map[string]string{
				"/products/widget":  tc.widget,
				"/products/doohick": tc.doohick,
				"/products":         tc.list,
			} {
				rec := get(t, path)
				if rec.Code != http.StatusOK || rec.Body.String() != want+"\n" {
					t.Fatalf("GET %s: status=%d body=%q, want 200 %q", path, rec.Code, rec.Body.String(), want+"\n")
				}
			}
		})
	}
}

func TestUnknownProduct404AllCombos(t *testing.T) {
	for _, badgeOn := range []bool{false, true} {
		for _, shipOn := range []bool{false, true} {
			t.Run(fmt.Sprintf("badge=%v/ship=%v", badgeOn, shipOn), func(t *testing.T) {
				withFlags(t, flagsJSON(badgeOn, shipOn))
				rec := get(t, "/products/nope")
				want := `{"error":"unknown product"}` + "\n"
				if rec.Code != http.StatusNotFound || rec.Body.String() != want {
					t.Fatalf("status=%d body=%q, want 404 %q", rec.Code, rec.Body.String(), want)
				}
			})
		}
	}
}

func TestResponseKeyOrder(t *testing.T) {
	b, err := json.Marshal(decorate(Product{ID: "x", Name: "X", PriceCents: 6000, DiscountPercent: 10}, true, true, false))
	if err != nil {
		t.Fatal(err)
	}
	want := `{"id":"x","name":"X","price_cents":6000,"discount_percent":10,"discount_badge":"-10%","free_shipping":true}`
	if string(b) != want {
		t.Fatalf("got %s, want %s", b, want)
	}
}

func TestFreeShippingDoesNotMutateCatalog(t *testing.T) {
	withFlags(t, flagsJSON(false, true))
	assertFreeShipping(t, rawGet(t, "/products/doohick"), true)
	withFlags(t, flagsJSON(false, false))
	assertFreeShipping(t, rawGet(t, "/products/doohick"), false)
	for _, p := range rawGetList(t, "/products") {
		assertFreeShipping(t, p, false)
	}
	if products["doohick"].FreeShipping {
		t.Fatal(`products["doohick"].FreeShipping = true, want false`)
	}
}

// flagsJSON3 builds a flag file with all three switches declared, ENABLED,
// with the given default variants.
func flagsJSON3(badgeOn, shipOn, wrapOn bool) string {
	variant := func(on bool) string {
		if on {
			return "on"
		}
		return "off"
	}
	return fmt.Sprintf(`{"flags":{`+
		`"discount-badge":{"state":"ENABLED","defaultVariant":%q,"variants":{"on":true,"off":false}},`+
		`"free-shipping-hint":{"state":"ENABLED","defaultVariant":%q,"variants":{"on":true,"off":false}},`+
		`"gift-wrap-option":{"state":"ENABLED","defaultVariant":%q,"variants":{"on":true,"off":false}}}}`,
		variant(badgeOn), variant(shipOn), variant(wrapOn))
}

// assertGiftWrap checks the gift_wrap_cents key: want=false means the key
// must be ABSENT (not 0 or null); want=true means the value must be 499.
func assertGiftWrap(t *testing.T, m map[string]any, want bool) {
	t.Helper()
	v, present := m["gift_wrap_cents"]
	if !want {
		if present {
			t.Fatalf("%v: gift_wrap_cents present (%v), want absent", m["id"], v)
		}
		return
	}
	if v != float64(499) {
		t.Fatalf("%v: gift_wrap_cents = %v (present=%v), want 499", m["id"], v, present)
	}
}

func TestDeclaredGiftWrapSwitchDefaultsOff(t *testing.T) {
	t.Setenv("FLAGS_FILE", realFlags)
	if SwitchOn("gift-wrap-option") {
		t.Fatal("gift-wrap-option must default off")
	}
	data, err := os.ReadFile(realFlags)
	if err != nil {
		t.Fatal(err)
	}
	var ff flagFile
	if err := json.Unmarshal(data, &ff); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"gift-wrap-option", "free-shipping-hint", "discount-badge"} {
		flag, ok := ff.Flags[name]
		if !ok {
			t.Fatalf("%s not declared", name)
		}
		if flag.State != "ENABLED" || flag.DefaultVariant != "off" {
			t.Fatalf("%s = %+v, want state ENABLED and defaultVariant off", name, flag)
		}
		if len(flag.Variants) != 2 || flag.Variants["on"] != true || flag.Variants["off"] != false {
			t.Fatalf("%s variants = %v, want {on:true, off:false}", name, flag.Variants)
		}
	}
}

func TestGiftWrapOff_NoFieldAnywhere(t *testing.T) {
	t.Setenv("FLAGS_FILE", realFlags)
	assertGiftWrap(t, rawGet(t, "/products/widget"), false)
	for _, p := range rawGetList(t, "/products") {
		assertGiftWrap(t, p, false)
	}
}

func TestGiftWrapOn_GetWidget(t *testing.T) {
	withFlags(t, flagsJSON3(false, false, true))
	assertGiftWrap(t, rawGet(t, "/products/widget"), true)
}

func TestGiftWrapOn_List(t *testing.T) {
	withFlags(t, flagsJSON3(false, false, true))
	list := rawGetList(t, "/products")
	if len(list) != 4 {
		t.Fatalf("len(list) = %d, want 4", len(list))
	}
	for _, p := range list {
		id, _ := p["id"].(string)
		assertGiftWrap(t, p, true)
		single := rawGet(t, "/products/"+id)
		sv, sp := single["gift_wrap_cents"]
		lv, lp := p["gift_wrap_cents"]
		if sp != lp || sv != lv {
			t.Fatalf("%s: list gift_wrap_cents (%v,%v) != single gift_wrap_cents (%v,%v)", id, lv, lp, sv, sp)
		}
	}
}

func TestWithGiftWrap(t *testing.T) {
	for _, tc := range []struct {
		on   bool
		want int
	}{
		{true, 499},
		{false, 0},
	} {
		in := Product{ID: "x", PriceCents: 1000}
		got := withGiftWrap(in, tc.on).GiftWrapCents
		if got != tc.want {
			t.Errorf("withGiftWrap(on=%v).GiftWrapCents = %d, want %d", tc.on, got, tc.want)
		}
		if in.GiftWrapCents != 0 {
			t.Errorf("withGiftWrap(on=%v) mutated input: GiftWrapCents = %d", tc.on, in.GiftWrapCents)
		}
	}
}

func TestSwitchCombos3_ByteExact(t *testing.T) {
	const (
		widgetPlain  = `{"id":"widget","name":"Widget","price_cents":1999,"discount_percent":20}`
		widgetBadge  = `{"id":"widget","name":"Widget","price_cents":1999,"discount_percent":20,"discount_badge":"-20%"}`
		doohickPlain = `{"id":"doohick","name":"Doohickey","price_cents":12345,"discount_percent":0}`
		doohickShip  = `{"id":"doohick","name":"Doohickey","price_cents":12345,"discount_percent":0,"free_shipping":true}`
		gadget       = `{"id":"gadget","name":"Gadget","price_cents":4999,"discount_percent":0}`
		gizmoPlain   = `{"id":"gizmo","name":"Gizmo","price_cents":999,"discount_percent":50}`
		gizmoBadge   = `{"id":"gizmo","name":"Gizmo","price_cents":999,"discount_percent":50,"discount_badge":"-50%"}`
	)
	// wrap appends the gift_wrap_cents key before the closing brace when on.
	wrap := func(obj string, on bool) string {
		if !on {
			return obj
		}
		return obj[:len(obj)-1] + `,"gift_wrap_cents":499}`
	}
	pick := func(on bool, yes, no string) string {
		if on {
			return yes
		}
		return no
	}
	for _, badgeOn := range []bool{false, true} {
		for _, shipOn := range []bool{false, true} {
			for _, wrapOn := range []bool{false, true} {
				widget := wrap(pick(badgeOn, widgetBadge, widgetPlain), wrapOn)
				doohick := wrap(pick(shipOn, doohickShip, doohickPlain), wrapOn)
				gad := wrap(gadget, wrapOn)
				giz := wrap(pick(badgeOn, gizmoBadge, gizmoPlain), wrapOn)
				list := "[" + doohick + "," + gad + "," + giz + "," + widget + "]"
				t.Run(fmt.Sprintf("badge=%v/ship=%v/wrap=%v", badgeOn, shipOn, wrapOn), func(t *testing.T) {
					withFlags(t, flagsJSON3(badgeOn, shipOn, wrapOn))
					for path, want := range map[string]string{
						"/products/widget":  widget,
						"/products/doohick": doohick,
						"/products":         list,
					} {
						rec := get(t, path)
						if rec.Code != http.StatusOK || rec.Body.String() != want+"\n" {
							t.Fatalf("GET %s: status=%d body=%q, want 200 %q", path, rec.Code, rec.Body.String(), want+"\n")
						}
					}
				})
			}
		}
	}
}

func TestUnknownProduct404AllCombos3(t *testing.T) {
	for _, badgeOn := range []bool{false, true} {
		for _, shipOn := range []bool{false, true} {
			for _, wrapOn := range []bool{false, true} {
				t.Run(fmt.Sprintf("badge=%v/ship=%v/wrap=%v", badgeOn, shipOn, wrapOn), func(t *testing.T) {
					withFlags(t, flagsJSON3(badgeOn, shipOn, wrapOn))
					rec := get(t, "/products/nope")
					want := `{"error":"unknown product"}` + "\n"
					if rec.Code != http.StatusNotFound || rec.Body.String() != want {
						t.Fatalf("status=%d body=%q, want 404 %q", rec.Code, rec.Body.String(), want)
					}
				})
			}
		}
	}
}

func TestResponseKeyOrderAllSwitches(t *testing.T) {
	b, err := json.Marshal(decorate(Product{ID: "x", Name: "X", PriceCents: 6000, DiscountPercent: 10}, true, true, true))
	if err != nil {
		t.Fatal(err)
	}
	want := `{"id":"x","name":"X","price_cents":6000,"discount_percent":10,"discount_badge":"-10%","free_shipping":true,"gift_wrap_cents":499}`
	if string(b) != want {
		t.Fatalf("got %s, want %s", b, want)
	}
}

func TestGiftWrapDoesNotMutateCatalog(t *testing.T) {
	withFlags(t, flagsJSON3(false, false, true))
	assertGiftWrap(t, rawGet(t, "/products/widget"), true)
	withFlags(t, flagsJSON3(false, false, false))
	assertGiftWrap(t, rawGet(t, "/products/widget"), false)
	for _, p := range rawGetList(t, "/products") {
		assertGiftWrap(t, p, false)
	}
	if products["widget"].GiftWrapCents != 0 {
		t.Fatalf(`products["widget"].GiftWrapCents = %d, want 0`, products["widget"].GiftWrapCents)
	}
}
