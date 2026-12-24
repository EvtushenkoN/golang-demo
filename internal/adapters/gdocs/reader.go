package gdocs

import (
	"context"
	"fmt"
	"strings"

	"github.com/EvtushenkoN/golang-demo/internal/knowledge"
	"google.golang.org/api/docs/v1"
	"google.golang.org/api/option"
)

type Reader struct {
	service *docs.Service
}

var headingLevels = map[string]int{
	"TITLE":     1,
	"SUBTITLE":  2,
	"HEADING_1": 3,
	"HEADING_2": 4,
	"HEADING_3": 5,
	"HEADING_4": 6,
	"HEADING_5": 7,
	"HEADING_6": 8,
}

func NewReader(ctx context.Context) (*Reader, error) {
	svc, err := docs.NewService(ctx, option.WithScopes(docs.DocumentsReadonlyScope))
	if err != nil {
		return nil, fmt.Errorf("create docs service: %w", err)
	}

	return &Reader{service: svc}, nil
}

func (r *Reader) Read(ctx context.Context, docID string) (knowledge.Document, error) {
	gdoc, err := r.service.Documents.Get(docID).Context(ctx).Do()
	if err != nil {
		return knowledge.Document{}, fmt.Errorf("doc reading failed: %w", err)
	}
	if gdoc.Body == nil {
		return knowledge.Document{}, fmt.Errorf("document %q has no body", docID)
	}

	doc := knowledge.Document{Title: gdoc.Title}

	section := knowledge.Section{Body: ""}

	var body strings.Builder

	flush := func() {
		section.Body = strings.TrimSpace(body.String())
		if section.Header != "" || section.Body != "" {
			doc.Sections = append(doc.Sections, section)
		}
		body.Reset()
	}

	for _, elem := range gdoc.Body.Content {
		if elem.Paragraph == nil {
			continue
		}

		text := paragraphText(elem.Paragraph)
		if text == "" {
			continue
		}

		headingLevel, isHeading := headingLevel(elem.Paragraph)
		if isHeading {
			flush()
			section = knowledge.Section{Level: headingLevel, Header: text}
			continue
		}

		body.WriteString(text)
		body.WriteString("\n")
	}

	flush()

	return doc, nil
}

func paragraphText(p *docs.Paragraph) string {
	var sb strings.Builder
	for _, elem := range p.Elements {
		if elem.TextRun != nil {
			sb.WriteString(elem.TextRun.Content)
		}
	}
	return strings.TrimSpace(sb.String())
}

func headingLevel(p *docs.Paragraph) (int, bool) {
	if p.ParagraphStyle == nil {
		return 0, false
	}

	level, ok := headingLevels[p.ParagraphStyle.NamedStyleType]

	return level, ok
}
