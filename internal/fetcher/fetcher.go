package fetcher

import "context"

// Fetcher defines the Phase 3 web content extraction contract.
// Planned chain: Jina Reader (primary) -> go-trafilatura + html-to-markdown (fallback).
type Fetcher interface {
	FetchMarkdown(ctx context.Context, rawURL string) (title string, markdown string, err error)
}
