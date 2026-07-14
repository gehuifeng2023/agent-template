package retriever

import (
	"agent-template/internal/document"
	"agent-template/internal/embedding"
	"context"
	"fmt"
	"math"
	"sort"
)

func Cosine(a, b []float64) float64 {
	var dot, na, nb float64
	for i := 0; i < len(a) && i < len(b); i++ {
		dot += a[i] * b[i]
		na += a[i] * a[i]
		nb += b[i] * b[i]
	}
	if na == 0 || nb == 0 {
		return 0
	}
	return dot / (math.Sqrt(na) * math.Sqrt(nb))
}

type VectorRetriever struct {
	embedder embedding.Client
	chunks   []document.Chunk
	vectors  [][]float64
}

func NewVectorRetriever(embedder embedding.Client, chunks []document.Chunk, vectors [][]float64) (*VectorRetriever, error) {
	if len(chunks) != len(vectors) {
		return nil, fmt.Errorf("chunks=%d vectors=%d", len(chunks), len(vectors))
	}
	return &VectorRetriever{embedder, chunks, vectors}, nil
}
func (r *VectorRetriever) Retrieve(ctx context.Context, q string, topK int) ([]document.Chunk, error) {
	v, e := r.embedder.Embed(ctx, []string{q})
	if e != nil {
		return nil, e
	}
	if len(v) != 1 {
		return nil, fmt.Errorf("query embedding count=%d", len(v))
	}
	type scored struct {
		i int
		s float64
	}
	scores := make([]scored, len(r.vectors))
	for i, x := range r.vectors {
		scores[i] = scored{i, Cosine(v[0], x)}
	}
	sort.SliceStable(scores, func(i, j int) bool { return scores[i].s > scores[j].s })
	if topK > 0 && len(scores) > topK {
		scores = scores[:topK]
	}
	out := make([]document.Chunk, len(scores))
	for i, s := range scores {
		out[i] = r.chunks[s.i]
	}
	return out, nil
}
