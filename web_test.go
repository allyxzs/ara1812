package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"testing"
)

func TestHealthDemoBuild(t *testing.T) {
	h := handler()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"agente":"ara1812"`) ||
		!strings.Contains(rec.Body.String(), `"porta":18120`) {
		t.Fatalf("health: %d %s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo", nil))
	var demo Result
	if err := json.Unmarshal(rec.Body.Bytes(), &demo); err != nil || demo.Summary.TotalUnits != 44 {
		t.Fatalf("demo: %v %+v", err, demo.Summary)
	}
	rec = httptest.NewRecorder()
	req := httptest.NewRequest("POST", "/api/build",
		strings.NewReader(`{"tripType":"city","days":2,"tempMinC":10,"tempMaxC":18}`))
	h.ServeHTTP(rec, req)
	if rec.Code != 200 {
		t.Fatalf("build: %d %s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("POST", "/api/build", strings.NewReader(`{}`)))
	if rec.Code != 400 {
		t.Fatalf("bad build should be 400, got %d", rec.Code)
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "ARA 1812") {
		t.Fatalf("page: %d", rec.Code)
	}
}

func TestTrilingualPage(t *testing.T) {
	m := regexp.MustCompile(`(?s)<script id="i18n-data" type="application/json">(.*?)</script>`).
		FindStringSubmatch(paginaHTML)
	if m == nil {
		t.Fatal("i18n JSON not embedded")
	}
	var dicts map[string]map[string]string
	if err := json.Unmarshal([]byte(m[1]), &dicts); err != nil {
		t.Fatal(err)
	}
	if len(dicts) != 3 {
		t.Fatalf("want 3 languages, got %d", len(dicts))
	}
	en := dicts["en"]
	for _, lang := range []string{"pt", "es"} {
		if len(dicts[lang]) != len(en) {
			t.Fatalf("%s has %d keys, en has %d", lang, len(dicts[lang]), len(en))
		}
		for k, v := range dicts[lang] {
			if _, ok := en[k]; !ok || strings.TrimSpace(v) == "" {
				t.Fatalf("%s.%s missing or empty", lang, k)
			}
		}
	}
	for _, needle := range []string{`data-lang="en"`, `data-lang="pt"`, `data-lang="es"`,
		`localStorage.getItem("ara1812-lang") || "en"`, `localStorage.setItem("ara1812-lang"`,
		`<html lang="en">`} {
		if !strings.Contains(paginaHTML, needle) {
			t.Errorf("page missing %s", needle)
		}
	}
	if regexp.MustCompile(`https?://`).MatchString(paginaHTML) {
		t.Error("page must not reference external resources")
	}
}

func TestReadmes(t *testing.T) {
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, link := range []string{"README.md", "README.pt-BR.md", "README.es.md",
			"assets/demo.gif", "127.0.0.1:18120"} {
			if !strings.Contains(string(raw), link) {
				t.Errorf("%s missing %s", f, link)
			}
		}
	}
}
