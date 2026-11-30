package commands

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/EvtushenkoN/golang-demo/internal/dice"
	"github.com/EvtushenkoN/golang-demo/internal/message"
)

const rollUsage = "Пример: /roll 4d6, /roll 4d6dl1, /roll 6d6x"

// rollHandler handles "/roll <notation>".
func rollHandler(_ context.Context, msg message.Incoming, args []string) ([]message.Outgoing, error) {
	if len(args) == 0 {
		return reply(msg, "Неверная команда. "+rollUsage), nil
	}

	// "/roll 4d6 dl1" and "/roll 4d6dl1" mean the same.
	notation := strings.Join(args, "")

	spec, err := dice.Parse(notation)
	if err != nil {
		// User mistake: explain it, not an error for us.
		return reply(msg, fmt.Sprintf("Неверный формат аргументов %q: %v\n%s", notation, err, rollUsage)), nil
	}

	result, err := dice.Roll(spec)
	if err != nil {
		// Parse already validated the spec, so this is a bug on our side.
		return nil, fmt.Errorf("roll %q: %w", notation, err)
	}

	return reply(msg, formatRoll(notation, result)), nil
}

// formatRoll renders a result as plain text:
//
//	🎲 4d6dl1x: (1), 4, 5, 6!, 1 = 16
//
// "6!" — the die exploded, "(1)" — the die was dropped.
// Plain text for now; platform markup (bold/strike) comes later.
func formatRoll(notation string, r dice.Result) string {
	parts := make([]string, len(r.Rolled))
	for i, v := range r.Rolled {
		s := strconv.Itoa(v)
		if r.IsExploded(i) {
			s += "!"
		}
		if r.IsDropped(i) {
			s = "(" + s + ")"
		}
		parts[i] = s
	}
	return fmt.Sprintf("🎲 %s: %s = %d \n Успехов: %d", strings.ToLower(notation), strings.Join(parts, ", "), r.Total(), r.Successes())
}

// reply builds a single answer to the chat the message came from.
func reply(msg message.Incoming, text string) []message.Outgoing {
	return []message.Outgoing{{Address: msg.Address, Text: text}}
}