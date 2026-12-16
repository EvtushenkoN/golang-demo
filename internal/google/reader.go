package gdocs

import (
	"context"
	"fmt"

	"github.com/EvtushenkoN/golang-demo/internal/document"
	"google.golang.org/api/docs/v1"
	"google.golang.org/api/option"
)

type Reader struct {
	service *docs.Service
}

var headingLevels = map[string]int{
	"HEADING_1":   1,
	"HEADING_2":   2,
	"HEADING_3":   3,
	"HEADING_4":   4,
	"HEADING_5":   5,
	"HEADING_6":   6,
	"SUBTITLE":    7,
	"TITLE":       8,
	"NORMAL_TEXT": 9,
}

func NewReader(ctx context.Context) (*Reader, error) {
	svc, err := docs.NewService(ctx, option.WithScopes(docs.DocumentsReadonlyScope))
	if err != nil {
		return nil, fmt.Errorf("create docs service: %w", err)
	}

	return &Reader{svc}, nil
}

func (r *Reader) Read(ctx context.Context, docID string) (document.Document, error) {
	gdoc, err := r.service.Documents.Get(docID).Context(ctx).Do()
	if err != nil {
		return document.Document{}, fmt.Errorf("doc reading failed: %w", err)
	}
	doc := document.Document{Title: gdoc.Title, Sections: []document.Section{}}

	section := document.Section{Body: ""}

	for _, elem := range gdoc.Body.Content {
		if p := elem.Paragraph; p == nil {
			continue
		}

		text := paragraphText(elem.Paragraph)
		headingLevel, isHeading := headingLevel(elem.Paragraph)
		if isHeading {
			if section.Body != "" {
				doc.Sections = append(doc.Sections, section)
			}
			section = document.Section{Level: headingLevel, Header: text}
		} else {
			section.Body += text + "\n"
		}
	}

	doc.Sections = append(doc.Sections, section)

	return doc, nil
}

func paragraphText(p *docs.Paragraph) string {
	var text string
	for _, elem := range p.Elements {
		if elem.TextRun != nil {
			text += elem.TextRun.Content
		}
	}
	return text
}

func headingLevel(p *docs.Paragraph) (int, bool) {
	if p.ParagraphStyle == nil {
		return 0, false
	}

	level, ok := headingLevels[p.ParagraphStyle.NamedStyleType]
	ok = ok && level < 8
	return level, ok
}
