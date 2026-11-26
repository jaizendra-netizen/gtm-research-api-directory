package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestLoad(t *testing.T) {
	d, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if len(d.Tools) != 7 {
		t.Fatalf("want 7 tools, got %d", len(d.Tools))
	}
	for _, tool := range d.Tools {
		if !strings.HasPrefix(tool.URL, "https://www.onegtmlab.dev/tool-directory/research-and-scraping/") {
			t.Errorf("bad url %s", tool.URL)
		}
	}
}

func TestComparisonsReferenceKnownTools(t *testing.T) {
	d, _ := Load()
	if len(d.Comparisons) != 6 {
		t.Fatalf("want 6 comparisons, got %d", len(d.Comparisons))
	}
	for _, c := range d.Comparisons {
		if len(c.Tools) == 0 {
			t.Errorf("%s has no known tool", c.ID)
		}
		for _, id := range c.Tools {
			if _, err := d.Find(id); err != nil {
				t.Errorf("%s: %v", c.ID, err)
			}
		}
	}
}

func TestFindAndCompare(t *testing.T) {
	d, _ := Load()
	cs, err := d.ComparisonsFor("Tavily")
	if err != nil || len(cs) == 0 {
		t.Fatalf("tavily: %v %d", err, len(cs))
	}
	for _, c := range cs {
		if !strings.Contains(c.ID, "tavily") {
			t.Errorf("%s does not involve tavily", c.ID)
		}
	}
	if _, err := d.ComparisonsFor("nope"); err == nil {
		t.Error("expected error for unknown tool")
	}
}

func TestExports(t *testing.T) {
	d, _ := Load()
	var b bytes.Buffer
	if err := d.WriteCSV(&b); err != nil {
		t.Fatal(err)
	}
	if n := len(strings.Split(strings.TrimSpace(b.String()), "\n")); n != 8 {
		t.Errorf("csv lines %d", n)
	}
	if !strings.Contains(d.Markdown(), "# Research and scraping APIs (7 tools)") {
		t.Error("markdown heading")
	}
}

func TestCoverageSorted(t *testing.T) {
	d, _ := Load()
	m := d.CoverageMatrix()
	for i := 1; i < len(m); i++ {
		if m[i].Count > m[i-1].Count {
			t.Fatal("not sorted")
		}
	}
}

func TestRunUnknown(t *testing.T) {
	if run([]string{"compare", "zzz"}) != 1 {
		t.Error("want exit 1")
	}
}
