package catalog

import (
	"encoding/json"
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
