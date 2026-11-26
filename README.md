# gtm-research-api-directory

A small Go command line (single static binary, no dependencies) that indexes the **7 research and web-scraping APIs**
reviewed in the OneGTMLab tool directory and the comparison pages that involve them. The category overview, with cost per call,
plans, rate limits and MCP notes for each tool, is at
[onegtmlab.dev/tool-directory/research-and-scraping](https://www.onegtmlab.dev/tool-directory/research-and-scraping).

```bash
go run . list
go run . compare tavily      # every comparison page that involves Tavily
go run . coverage            # tools ranked by number of comparison pages
go run . export csv          # or md
go build -o gtm-research-api-directory .
```

The data in `data/directory.json` is embedded in the binary (`go:embed`). It is a snapshot (27 Nov 2026) of the free, key-less
[GTM Tool Finder API](https://gtm-tool-finder-api.jaizendra.workers.dev) and holds ids, names, URLs and the short descriptions it returns.

## The 7 tools

| Tool | Page |
|---|---|
| Apify | [API review](https://www.onegtmlab.dev/tool-directory/research-and-scraping/apify) |
| Bright Data | [API review](https://www.onegtmlab.dev/tool-directory/research-and-scraping/brightdata) |
| DataForSEO | [API review](https://www.onegtmlab.dev/tool-directory/research-and-scraping/dataforseo) |
| Exa | [API review](https://www.onegtmlab.dev/tool-directory/research-and-scraping/exa) |
| Firecrawl | [API review](https://www.onegtmlab.dev/tool-directory/research-and-scraping/firecrawl) |
| Parallel AI | [API review](https://www.onegtmlab.dev/tool-directory/research-and-scraping/parallel-ai) |
| Tavily | [API review](https://www.onegtmlab.dev/tool-directory/research-and-scraping/tavily) |

## The comparison pages

- [Apify vs Bright Data](https://www.onegtmlab.dev/tool-directory/compare/apify-vs-brightdata)
- [Apify vs Firecrawl](https://www.onegtmlab.dev/tool-directory/compare/apify-vs-firecrawl)
- [Exa vs Parallel](https://www.onegtmlab.dev/tool-directory/compare/exa-vs-parallel-ai)
- [Exa vs Tavily](https://www.onegtmlab.dev/tool-directory/compare/exa-vs-tavily)
- [Exa vs TheirStack](https://www.onegtmlab.dev/tool-directory/compare/exa-vs-theirstack)
- [Parallel vs Tavily](https://www.onegtmlab.dev/tool-directory/compare/parallel-ai-vs-tavily)

## Test

```bash
go vet ./... && go test ./...
```

## Licence

MIT. Made by [OneGTMLab](https://www.onegtmlab.dev), GTM engineering for B2B teams.
