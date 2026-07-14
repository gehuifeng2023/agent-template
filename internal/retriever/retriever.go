package retriever

import (
	"agent-template/internal/document"
	"context"
	"sort"
	"strings"
)

type Retriever interface {
	Retrieve(context.Context, string, int) ([]document.Chunk, error)
}

type KeywordRetriever struct{ chunks []document.Chunk }

func NewKeywordRetriever(chunks []document.Chunk) *KeywordRetriever {
	return &KeywordRetriever{chunks: chunks}
}
func (r *KeywordRetriever) Retrieve(_ context.Context, query string, topK int) ([]document.Chunk, error) {
	terms := strings.Fields(strings.ToLower(query))
	type score struct {
		c document.Chunk
		n int
	}
	matches := []score{}
	for _, c := range r.chunks {
		n := 0
		body := strings.ToLower(c.Content)
		for _, term := range terms {
			if strings.Contains(body, term) {
				n++
			}
		}
		if n > 0 {
			matches = append(matches, score{c, n})
		}
	}
	sort.SliceStable(matches, func(i, j int) bool { return matches[i].n > matches[j].n })
	if topK > 0 && len(matches) > topK {
		matches = matches[:topK]
	}
	out := make([]document.Chunk, len(matches))
	for i, m := range matches {
		out[i] = m.c
	}
	return out, nil
}
