package commands

import (
	"context"
	"fmt"
	"strings"

	"github.com/EvtushenkoN/golang-demo/internal/message"
)

const matrixUsage = "Пример: /matrix запрос на русском языке"

func matrixHandler(s Searcher) HandlerFunc {
	return func(ctx context.Context, msg message.Incoming, args []string) ([]message.Outgoing, error) {
		question := strings.TrimSpace(strings.Join(args, " "))
		if question == "" {
			return reply(msg, "Задай вопрос: /matrix кто такие Ржавые клинки"), nil
		}
		hits, err := s.Find(ctx, question, 1)
		if err != nil {
			return nil, fmt.Errorf("matrix: %w", err)
		}

		return reply(msg, "Путь к релевантному блоку :"+strings.Join(hits[0].Entry.Chunk.Path, ">")), nil
	}
}
