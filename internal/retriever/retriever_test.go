package retriever_test

import (
	"agent-template/internal/document"
	"agent-template/internal/retriever"
	"context"
	"testing"
)

func TestKeywordRetrieverReturnsMatchingChunk(t *testing.T) {
	r := retriever.NewKeywordRetriever([]document.Chunk{{ID: "one", Content: "RAG 是检索增强生成"}})
	got, err := r.Retrieve(context.Background(), "RAG", 3)
	if err != nil || len(got) != 1 || got[0].ID != "one" {
		t.Fatalf("got=%+v err=%v", got, err)
	}
}
