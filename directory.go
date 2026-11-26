// Package main: offline index of the research and web-scraping APIs reviewed in the OneGTMLab tool directory.
package main

import (
	"bytes"
	_ "embed"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"strings"
)

//go:embed data/directory.json
var raw []byte

type Tool struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Category    string `json:"category"`
	URL         string `json:"url"`
	Description string `json:"description"`
}

type Comparison struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	URL         string   `json:"url"`
	Description string   `json:"description"`
	Tools       []string `json:"tools"`
}

type Directory struct {
	Snapshot     string       `json:"snapshot"`
	Source       string       `json:"source"`
	CategoryPage string       `json:"category_page"`
	Tools        []Tool       `json:"tools"`
	Comparisons  []Comparison `json:"comparisons"`
}

func Load() (*Directory, error) {
	var d Directory
	if err := json.Unmarshal(raw, &d); err != nil {
		return nil, err
	}
	return &d, nil
}

func (d *Directory) Find(key string) (*Tool, error) {
	k := strings.ToLower(strings.TrimSpace(key))
	for i := range d.Tools {
		if d.Tools[i].ID == k || strings.ToLower(d.Tools[i].Name) == k {
			return &d.Tools[i], nil
		}
	}
	return nil, fmt.Errorf("unknown tool %q", key)
}

// ComparisonsFor returns every comparison page that involves the tool.
func (d *Directory) ComparisonsFor(key string) ([]Comparison, error) {
	t, err := d.Find(key)
	if err != nil {
		return nil, err
	}
	var out []Comparison
	for _, c := range d.Comparisons {
		for _, id := range c.Tools {
			if id == t.ID {
				out = append(out, c)
				break
			}
		}
	}
	return out, nil
}

// CoverageMatrix counts comparison pages per tool, most-compared first.
func (d *Directory) CoverageMatrix() []struct {
	Name  string
	Count int
} {
	type row = struct {
		Name  string
		Count int
	}
	var rows []row
	for _, t := range d.Tools {
		cs, _ := d.ComparisonsFor(t.ID)
		rows = append(rows, row{t.Name, len(cs)})
	}
	sort.SliceStable(rows, func(i, j int) bool { return rows[i].Count > rows[j].Count })
	return rows
}

func (d *Directory) WriteCSV(w io.Writer) error {
	cw := csv.NewWriter(w)
	cw.Write([]string{"id", "name", "api_review_url", "comparison_count"})
	for _, t := range d.Tools {
		cs, _ := d.ComparisonsFor(t.ID)
		cw.Write([]string{t.ID, t.Name, t.URL, fmt.Sprint(len(cs))})
	}
	cw.Flush()
	return cw.Error()
}

func (d *Directory) Markdown() string {
	var b bytes.Buffer
	fmt.Fprintf(&b, "# Research and scraping APIs (%d tools)\n\nSource: %s\n\n| Tool | Page |\n|---|---|\n", len(d.Tools), d.CategoryPage)
	for _, t := range d.Tools {
		fmt.Fprintf(&b, "| %s | [API review](%s) |\n", t.Name, t.URL)
	}
	b.WriteString("\n## Comparisons\n\n")
	for _, c := range d.Comparisons {
		fmt.Fprintf(&b, "- [%s](%s)\n", c.Name, c.URL)
	}
	return b.String()
}
