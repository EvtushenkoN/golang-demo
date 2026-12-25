package knowledge

import (
	"context"
	"fmt"
)

type Searcher struct {
	emb   Embedder
	store Store
}

func NewSearcher(emb Embedder, store Store) *Searcher {
	return &Searcher{emb: emb, store: store}
}

func (s *Searcher) Find(ctx context.Context, question string, k int) ([]Hit, error) {
	q, err := s.emb.EmbedQuery(ctx, question)
	if err != nil {
		return nil, fmt.Errorf("embed question: %w", err)
	}
	return s.store.Search(ctx, q, k)
}
