package commands

import (
	"context"
	"fmt"
	"strings"

	"github.com/EvtushenkoN/golang-demo/internal/message"
)

const matrixUsage = "Пример: /matrix запрос на русском языке"

func matrixHandler(s Knowledge) HandlerFunc {
	return func(ctx context.Context, msg message.Incoming, args []string) ([]message.Outgoing, error) {
		question := strings.TrimSpace(strings.Join(args, " "))
		if question == "" {
			return reply(msg, "Задай вопрос: /matrix кто такие Ржавые клинки"), nil
		}
		answer, err := s.Ask(ctx, question)
		if err != nil {
			return nil, fmt.Errorf("matrix: %w", err)
		}

		return reply(msg, answer.Text), nil
	}
}
