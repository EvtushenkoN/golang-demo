package commands

import (
	"context"
	"strings"

	"github.com/EvtushenkoN/golang-demo/internal/knowledge"
	"github.com/EvtushenkoN/golang-demo/internal/message"
)

type Command struct {
	Name string   // "roll"
	Args []string // ["4d6dl1"]
}

type Searcher interface {
	Find(ctx context.Context, question string, k int) ([]knowledge.Hit, error)
}

type HandlerFunc func(ctx context.Context, msg message.Incoming, args []string) ([]message.Outgoing, error)

type Dispatcher struct {
	handlers map[string]HandlerFunc
}

func NewDispatcher(s Searcher) *Dispatcher {
	return &Dispatcher{
		handlers: map[string]HandlerFunc{
			"roll":   rollHandler,
			"matrix": matrixHandler(s),
		},
	}
}

func ParseCommand(text string) (Command, bool) {
	words := strings.Fields(text)
	if len(words) == 0 {
		return Command{}, false
	}

	name, ok := strings.CutPrefix(words[0], "/")
	if !ok {
		return Command{}, false
	}
	name, _, _ = strings.Cut(name, "@")
	if name == "" {
		return Command{}, false
	}

	return Command{
		Name: strings.ToLower(name),
		Args: words[1:],
	}, true
}

func (d *Dispatcher) Handle(ctx context.Context, msg message.Incoming) ([]message.Outgoing, error) {
	cmd, ok := ParseCommand(msg.Text)
	if !ok {
		return nil, nil
	}
	h, ok := d.handlers[cmd.Name]
	if !ok {
		return nil, nil
	}
	return h(ctx, msg, cmd.Args)
}
