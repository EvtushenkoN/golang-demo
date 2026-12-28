package knowledge

import "context"

type Embedder interface {
	EmbedDocuments(ctx context.Context, texts []string) ([]Vector, error)
	EmbedQuery(ctx context.Context, text string) (Vector, error)

	Model() string
	Dims() int
}

type Store interface {
	Search(ctx context.Context, query Vector, k int) ([]Hit, error)
}

type Generator interface {
	Generate(ctx context.Context, systemPrompt, userPrompt string) (string, error)
}
