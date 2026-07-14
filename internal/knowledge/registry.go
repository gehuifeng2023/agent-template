package knowledge

import (
	"agent-template/internal/document"
	"sync"
)

type KnowledgeBase struct {
	ID, Name, Description string
	Chunks                []document.Chunk
}
type Registry struct {
	mu    sync.RWMutex
	bases map[string]*KnowledgeBase
}

func NewRegistry() *Registry                  { return &Registry{bases: map[string]*KnowledgeBase{}} }
func (r *Registry) Register(k *KnowledgeBase) { r.mu.Lock(); defer r.mu.Unlock(); r.bases[k.ID] = k }
func (r *Registry) GetMany(ids []string) []*KnowledgeBase {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]*KnowledgeBase, 0, len(ids))
	for _, id := range ids {
		if k := r.bases[id]; k != nil {
			out = append(out, k)
		}
	}
	return out
}
