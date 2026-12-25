package commands

import (
	"context"
	"fmt"
	"strconv"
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
		hits, err := s.Find(ctx, question, 2)
		if err != nil {
			return nil, fmt.Errorf("matrix: %w", err)
		}

		s := "Релевантные статьи:"
		for _, hit := range hits {
			s += hit.Path[len(hit.Path)-1] + "(" + strconv.FormatFloat(float64(hit.Score), 'f', -1, 32) + ")\n"
		}

		return reply(msg, "Релевантные статьи :\n"+s), nil
	}
}
