package httpapi_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"task226-qcrule/internal/httpapi"
	"task226-qcrule/internal/service"
	"task226-qcrule/internal/store"
)

func TestProjectLookupRouteUsesRealMux(t *testing.T) {
	db, err := store.Open(filepath.Join(t.TempDir(), "http.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	svc := service.New(db)
	if _, err := svc.RegisterProject("GLU", "葡萄糖", "mmol/L"); err != nil {
		t.Fatal(err)
	}
	ts := httptest.NewServer(httpapi.New(svc).Router())
	defer ts.Close()
	resp, err := http.Get(ts.URL + "/api/projects/by-code?code=GLU")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("unexpected status: %d", resp.StatusCode)
	}
	var body struct {
		Code string `json:"code"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if body.Code != "GLU" {
		t.Fatalf("unexpected body: %+v", body)
	}
}

func TestProjectLookupRouteValidatesCode(t *testing.T) {
	db, err := store.Open(filepath.Join(t.TempDir(), "http.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ts := httptest.NewServer(httpapi.New(service.New(db)).Router())
	defer ts.Close()
	resp, err := http.Get(ts.URL + "/api/projects/by-code")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", resp.StatusCode)
	}
}
