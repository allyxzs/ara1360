package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestCurateDemo(t *testing.T) {
	c := curate(demoDishes())
	if c.Total != 8 || len(c.Regions) != 5 || len(c.Exhibition) != 5 {
		t.Fatalf("unexpected curation: %+v", c)
	}
	if len(c.Gaps) != 0 {
		t.Fatalf("expected no gaps, got %v", c.Gaps)
	}
	if c.Diversity <= 80 || c.Diversity > 100 {
		t.Fatalf("diversity out of range: %v", c.Diversity)
	}
	for _, d := range c.Exhibition {
		if d.Region == "North" && d.Name != "Tacacá" {
			t.Fatalf("north pick = %s", d.Name)
		}
		if d.Region == "South" && d.Name != "Barreado" {
			t.Fatalf("south pick = %s", d.Name)
		}
	}
}

func TestGapsAndParse(t *testing.T) {
	dishes, err := parseDishes([]byte(`[{"name":"X","region":"North","rarity":3}]`))
	if err != nil {
		t.Fatal(err)
	}
	c := curate(dishes)
	if len(c.Gaps) != 4 {
		t.Fatalf("gaps = %v", c.Gaps)
	}
	if _, err := parseDishes([]byte(`[]`)); err == nil {
		t.Fatal("empty should fail")
	}
	data, err := os.ReadFile("exemplo/acervo.json")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := parseDishes(data); err != nil {
		t.Fatal(err)
	}
}

func TestDemoAndChartDeterministic(t *testing.T) {
	if demoText() != demoText() || !strings.Contains(demoText(), "Curator") {
		t.Fatal("demo not deterministic")
	}
	if graficoSVG() != graficoSVG() || !strings.Contains(graficoSVG(), "ARA 1360") {
		t.Fatal("chart not deterministic")
	}
}

func keysOf(html, lang string) map[string]bool {
	start := strings.Index(html, lang+":{") + len(lang) + 2
	rest := html[start:]
	end := strings.Index(rest, "\n}")
	keys := map[string]bool{}
	for _, line := range strings.Split(rest[:end], "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "\"") {
			keys[strings.Split(line[1:], "\"")[0]] = true
		}
	}
	return keys
}

func TestPageTrilingual(t *testing.T) {
	for _, marker := range []string{`data-lang="en"`, `data-lang="pt"`, `data-lang="es"`, "localStorage", "ara1360-lang"} {
		if !strings.Contains(paginaHTML, marker) {
			t.Fatalf("missing %s", marker)
		}
	}
	en, pt, es := keysOf(paginaHTML, "en"), keysOf(paginaHTML, "pt"), keysOf(paginaHTML, "es")
	if len(en) < 12 || len(en) != len(pt) || len(en) != len(es) {
		t.Fatalf("key counts en=%d pt=%d es=%d", len(en), len(pt), len(es))
	}
	for k := range en {
		if !pt[k] || !es[k] {
			t.Fatalf("key %s missing in pt/es", k)
		}
	}
}

func TestReadmesLinkEachOther(t *testing.T) {
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		data, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, link := range []string{"README.md", "README.pt-BR.md", "README.es.md", "assets/demo.gif"} {
			if !strings.Contains(string(data), link) {
				t.Fatalf("%s missing %s", f, link)
			}
		}
	}
}

func TestAPI(t *testing.T) {
	srv := httptest.NewServer(handler())
	defer srv.Close()
	resp, err := http.Get(srv.URL + "/api/health")
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("health: %v %v", resp, err)
	}
	resp, err = http.Post(srv.URL+"/api/curate", "application/json", strings.NewReader(`[{"name":"X","region":"South","rarity":2}]`))
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("curate: %v %v", resp, err)
	}
}
