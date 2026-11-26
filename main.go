package main

import (
	"fmt"
	"os"
)

func run(args []string) int {
	d, err := Load()
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		return 1
	}
	if len(args) == 0 {
		fmt.Println("usage: gtm-research-api-directory list | compare <tool> | coverage | export [md|csv]")
		return 0
	}
	switch args[0] {
	case "list":
		for _, t := range d.Tools {
			fmt.Printf("%-12s %s\n", t.ID, t.URL)
		}
	case "compare":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "compare needs a tool, e.g. tavily")
			return 2
		}
		cs, err := d.ComparisonsFor(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			return 1
		}
		for _, c := range cs {
			fmt.Printf("%-24s %s\n", c.Name, c.URL)
		}
	case "coverage":
		for _, r := range d.CoverageMatrix() {
			fmt.Printf("%-14s %d\n", r.Name, r.Count)
		}
	case "export":
		if len(args) > 1 && args[1] == "csv" {
			if err := d.WriteCSV(os.Stdout); err != nil {
				fmt.Fprintln(os.Stderr, "error:", err)
				return 1
			}
		} else {
			fmt.Print(d.Markdown())
		}
	default:
		fmt.Fprintln(os.Stderr, "unknown command", args[0])
		return 2
	}
	return 0
}

func main() { os.Exit(run(os.Args[1:])) }
