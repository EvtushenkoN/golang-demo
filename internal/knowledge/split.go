package knowledge

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

type heading struct {
	level  int
	header string
}

func Split(doc Document, maxRunes int) ([]Chunk, error) {
	stack := []heading{{level: 0, header: doc.Title}}
	var chunks []Chunk

	for _, s := range doc.Sections {
		if s.Level > 0 {
			stack = push(stack, heading{level: s.Level, header: s.Header})
		}
		if strings.TrimSpace(s.Body) == "" {
			continue
		}

		if utf8.RuneCountInString(s.Body) > maxRunes {
			return []Chunk{}, fmt.Errorf("text with heading %s too long", s.Header)
		}

		chunks = append(chunks, Chunk{
			ID:   fmt.Sprintf("s%03d", len(chunks)+1),
			Path: headers(stack),
			Text: s.Body,
		})
	}
	return chunks, nil
}

func push(stack []heading, h heading) []heading {
	for len(stack) > 1 && stack[len(stack)-1].level >= h.level {
		stack = stack[:len(stack)-1]
	}
	return append(stack, h)
}

func headers(stack []heading) []string {
	path := make([]string, 0, len(stack))
	for _, h := range stack {
		path = append(path, h.header)
	}
	return path
}
