package main

import (
	"encoding/json"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"testing"
)

func TestHealth(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	var v map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &v); err != nil {
		t.Fatal(err)
	}
	if v["ok"] != true || v["agente"] != "ara1712" || v["porta"] != float64(17120) {
		t.Fatalf("health: %v", v)
	}
}

func TestDemoAndAnalyzeAPI(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "Deadlift") {
		t.Fatalf("demo: %d %s", rec.Code, rec.Body.String())
	}
	body := `{"sessions":[{"date":"2026-12-18","exercise":"Squat","sets":[{"weightKg":100,"reps":5,"rpe":8}]}]}`
	rec = httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/analyze", strings.NewReader(body)))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"nextWeightKg":102.5`) {
		t.Fatalf("analyze: %d %s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/plates", strings.NewReader(`{"targetKg":100,"barKg":20}`)))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "25") {
		t.Fatalf("plates: %d %s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/analyze", nil))
	if rec.Code != 405 {
		t.Fatalf("GET analyze should be 405, got %d", rec.Code)
	}
}

// The three i18n dictionaries must expose exactly the same keys.
func TestTrilingualPage(t *testing.T) {
	for _, marker := range []string{`data-lang="en"`, `data-lang="pt"`, `data-lang="es"`, "ara1712-lang", "localStorage"} {
		if !strings.Contains(pageHTML, marker) {
			t.Fatalf("page missing %s", marker)
		}
	}
	starts := map[string]int{}
	for _, lang := range []string{"en", "pt", "es"} {
		starts[lang] = strings.Index(pageHTML, "\n"+lang+":{")
		if starts[lang] < 0 {
			t.Fatalf("dictionary %s not found", lang)
		}
	}
	sections := map[string]string{
		"en": pageHTML[starts["en"]:starts["pt"]],
		"pt": pageHTML[starts["pt"]:starts["es"]],
	}
	esRest := pageHTML[starts["es"]:]
	sections["es"] = esRest[:strings.Index(esRest, "\n};")]
	keys := map[string]map[string]bool{}
	for lang, sec := range sections {
		keys[lang] = map[string]bool{}
		// keys appear inline as key:"..." separated by commas
		for _, m := range regexp.MustCompile(`([a-zA-Z]+):"`).FindAllStringSubmatch(sec, -1) {
			keys[lang][m[1]] = true
		}
	}
	if len(keys["en"]) < 20 {
		t.Fatalf("too few en keys: %d", len(keys["en"]))
	}
	for k := range keys["en"] {
		if !keys["pt"][k] || !keys["es"][k] {
			t.Fatalf("key %s missing in pt/es", k)
		}
	}
	for _, lang := range []string{"pt", "es"} {
		if len(keys[lang]) != len(keys["en"]) {
			t.Fatalf("%s has %d keys, en has %d", lang, len(keys[lang]), len(keys["en"]))
		}
	}
}

func TestReadmesTrilingual(t *testing.T) {
	en, err := os.ReadFile("README.md")
	if err != nil {
		t.Fatal(err)
	}
	for _, link := range []string{"README.pt-BR.md", "README.es.md", "assets/demo.gif", "assets/print.png", "assets/grafico.svg", "assets/logo.svg"} {
		if !strings.Contains(string(en), link) {
			t.Fatalf("README.md missing %s", link)
		}
	}
	for _, f := range []string{"README.pt-BR.md", "README.es.md"} {
		b, err := os.ReadFile(f)
		if err != nil || len(b) < 800 || !strings.Contains(string(b), "README.md") {
			t.Fatalf("%s incomplete", f)
		}
	}
}
