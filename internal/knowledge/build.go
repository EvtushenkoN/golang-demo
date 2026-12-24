package knowledge

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
)

func Build(ctx context.Context, chunks []Chunk, emb Embedder, source string) (Index, error) {
	if len(chunks) == 0 {
		return Index{}, errors.New("build: empty chunks slice")
	}

	texts := make([]string, len(chunks))
	for i, c := range chunks {
		texts[i] = prepareEmbedText(c)
	}

	vectors, err := emb.EmbedDocuments(ctx, texts)
	if err != nil {
		return Index{}, fmt.Errorf("build: embed failed: %w", err)
	}

	if len(vectors) != len(chunks) {
		return Index{}, fmt.Errorf("build: got %d vectors for %d chunks", len(vectors), len(chunks))
	}

	entries := make([]Entry, len(chunks))
	for i, c := range chunks {
		entries[i] = Entry{Chunk: c, Embedding: vectors[i]}
	}

	return Index{
		Model:     emb.Model(),
		Dims:      emb.Dims(),
		Source:    source,
		CreatedAt: time.Now().UTC(),
		Entries:   entries,
	}, nil
}

func prepareEmbedText(c Chunk) string {
	return strings.Join(c.Path, " › ") + "\n\n" + c.Text
}
