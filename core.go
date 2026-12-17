package main

import (
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strings"
)

const porta = 13600
const versao = "1.0.0"

type Dish struct {
	Name         string   `json:"name"`
	Region       string   `json:"region"`
	Decade       int      `json:"decade"`
	Source       string   `json:"source"`
	Ingredients  []string `json:"ingredients"`
	Preservation string   `json:"preservation"`
	Rarity       int      `json:"rarity"` // 1..5
}

type RegionSummary struct {
	Region string `json:"region"`
	Count  int    `json:"count"`
	Rarest string `json:"rarest"`
}

type Curation struct {
	Total       int             `json:"total"`
	Regions     []RegionSummary `json:"regions"`
	Exhibition  []Dish          `json:"exhibition"`
	Diversity   float64         `json:"diversity"`
	Gaps        []string        `json:"gaps"`
	Ingredients []IngredientUse `json:"ingredients"`
}

type IngredientUse struct {
	Ingredient string `json:"ingredient"`
	Uses       int    `json:"uses"`
}

var expectedRegions = []string{"North", "Northeast", "Central-West", "Southeast", "South"}

func curate(dishes []Dish) Curation {
	byRegion := map[string][]Dish{}
	ing := map[string]int{}
	for _, d := range dishes {
		byRegion[d.Region] = append(byRegion[d.Region], d)
		for _, i := range d.Ingredients {
			ing[i]++
		}
	}
	names := make([]string, 0, len(byRegion))
	for r := range byRegion {
		names = append(names, r)
	}
	sort.Strings(names)
	c := Curation{Total: len(dishes)}
	// Shannon diversity over regions, normalized 0..100.
	if len(dishes) > 0 && len(names) > 1 {
		h := 0.0
		for _, r := range names {
			p := float64(len(byRegion[r])) / float64(len(dishes))
			h -= p * math.Log(p)
		}
		c.Diversity = math.Round(h/math.Log(float64(len(names)))*1000) / 10
	}
	for _, r := range names {
		items := append([]Dish(nil), byRegion[r]...)
		sort.Slice(items, func(i, j int) bool {
			if items[i].Rarity != items[j].Rarity {
				return items[i].Rarity > items[j].Rarity
			}
			return items[i].Name < items[j].Name
		})
		c.Regions = append(c.Regions, RegionSummary{Region: r, Count: len(items), Rarest: items[0].Name})
		c.Exhibition = append(c.Exhibition, items[0])
	}
	for _, r := range expectedRegions {
		if _, ok := byRegion[r]; !ok {
			c.Gaps = append(c.Gaps, r)
		}
	}
	if c.Gaps == nil {
		c.Gaps = []string{}
	}
	for k, v := range ing {
		c.Ingredients = append(c.Ingredients, IngredientUse{k, v})
	}
	sort.Slice(c.Ingredients, func(i, j int) bool {
		if c.Ingredients[i].Uses != c.Ingredients[j].Uses {
			return c.Ingredients[i].Uses > c.Ingredients[j].Uses
		}
		return c.Ingredients[i].Ingredient < c.Ingredients[j].Ingredient
	})
	if len(c.Ingredients) > 8 {
		c.Ingredients = c.Ingredients[:8]
	}
	return c
}

func contextLine(d Dish) string {
	return fmt.Sprintf("%s (%s, %ds) — from %s; preserved as %s; rarity %d/5", d.Name, d.Region, d.Decade, d.Source, d.Preservation, d.Rarity)
}

func demoDishes() []Dish {
	return []Dish{
		{"Tacacá", "North", 1970, "Belém market notebooks", []string{"tucupi", "jambu", "shrimp"}, "oral recipe", 5},
		{"Acarajé", "Northeast", 1960, "Salvador street vendors", []string{"black-eyed peas", "dendê oil", "shrimp"}, "ritual practice", 4},
		{"Baião de dois", "Northeast", 1950, "Ceará farm ledgers", []string{"rice", "beans", "queijo coalho"}, "family notebook", 3},
		{"Pequi rice", "Central-West", 1980, "Goiás harvest diaries", []string{"pequi", "rice", "chicken"}, "oral recipe", 4},
		{"Feijoada completa", "Southeast", 1940, "Rio boarding-house menus", []string{"black beans", "pork", "orange"}, "printed menu", 3},
		{"Barreado", "South", 1960, "Paraná coast clay-pot notes", []string{"beef", "cassava flour", "banana"}, "clay-pot technique", 5},
		{"Chimarrão circle", "South", 1930, "Gaúcho ranch letters", []string{"erva-mate", "hot water"}, "social ritual", 2},
		{"Moqueca capixaba", "Southeast", 1970, "Vitória fishing families", []string{"fish", "tomato", "coriander"}, "clay-pot technique", 4},
	}
}

func demoText() string {
	c := curate(demoDishes())
	var b strings.Builder
	b.WriteString("ARA 1360 Regional Culinary Curator — demo (fixed fictional data, reference 2026-12-17)\n")
	fmt.Fprintf(&b, "Collection: %d dishes · %d regions · diversity %.1f/100\n", c.Total, len(c.Regions), c.Diversity)
	b.WriteString("Exhibition selection (rarest per region):\n")
	for _, d := range c.Exhibition {
		fmt.Fprintf(&b, "- %s\n", contextLine(d))
	}
	if len(c.Gaps) == 0 {
		b.WriteString("Regional gaps: none\n")
	} else {
		fmt.Fprintf(&b, "Regional gaps: %s\n", strings.Join(c.Gaps, ", "))
	}
	return b.String()
}

func graficoSVG() string {
	c := curate(demoDishes())
	var b strings.Builder
	b.WriteString("<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 800 420\" font-family=\"sans-serif\">\n<rect width=\"800\" height=\"420\" fill=\"#1c0a0a\"/>\n<text x=\"40\" y=\"48\" font-size=\"26\" fill=\"#fff7ed\">ARA 1360 — dishes per region</text>\n")
	max := 1
	for _, r := range c.Regions {
		if r.Count > max {
			max = r.Count
		}
	}
	for i, r := range c.Regions {
		y := 84 + i*62
		w := r.Count * 520 / max
		color := "#ef4444"
		if i%2 == 1 {
			color = "#f59e0b"
		}
		fmt.Fprintf(&b, "<text x=\"40\" y=\"%d\" font-size=\"16\" fill=\"#fed7aa\">%s</text>\n", y+20, r.Region)
		fmt.Fprintf(&b, "<rect x=\"40\" y=\"%d\" width=\"%d\" height=\"22\" rx=\"11\" fill=\"%s\"/>\n", y+28, w, color)
		fmt.Fprintf(&b, "<text x=\"%d\" y=\"%d\" font-size=\"16\" fill=\"#fff7ed\">%d</text>\n", 52+w, y+45, r.Count)
	}
	b.WriteString("</svg>\n")
	return b.String()
}

func parseDishes(data []byte) ([]Dish, error) {
	var dishes []Dish
	if err := json.Unmarshal(data, &dishes); err != nil {
		return nil, err
	}
	if len(dishes) == 0 {
		return nil, fmt.Errorf("no dishes found")
	}
	for _, d := range dishes {
		if d.Name == "" || d.Region == "" {
			return nil, fmt.Errorf("each dish needs name and region")
		}
	}
	return dishes, nil
}
