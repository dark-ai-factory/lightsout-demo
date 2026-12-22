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
