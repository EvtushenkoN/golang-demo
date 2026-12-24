package knowledge

import "context"

type Embedder interface {
	EmbedDocuments(ctx context.Context, texts []string) ([]Vector, error)
	EmbedQuery(ctx context.Context, text string) (Vector, error)

	Model() string
	Dims() int
}
