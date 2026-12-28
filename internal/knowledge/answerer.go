package knowledge

import (
	"context"
	"fmt"
	"encoding/xml"
	"strings"
)

const systemPrompt = "Ты терминал Матрицы в сеттинге Шедоуран"
const noData = "В матрице нет информации по интересующему вас вопросу"

type Answer struct {
	Text    string
	Sources []Hit
}

type Answerer struct {
	generator 	Generator
	searcher  	*Searcher

	hitsNumber 	int
	minScore	float32
}

type Query struct {
	XMLName   xml.Name   `xml:"query"`
	Fragments []Fragment `xml:"fragments>fragment"`
	Question  string     `xml:"question"`
}

type Fragment struct {
	ID   string `xml:"id,attr"`
	Path string `xml:"path,attr"`
	Text string `xml:",chardata"`
}


func NewAnswerer(s *Searcher, g Generator, hitsNumber int, minScore float32) *Answerer {
	return &Answerer{
		generator: g,
		searcher: s,
		hitsNumber: hitsNumber,
		minScore: minScore,
	}
}

func (a *Answerer) Ask(ctx context.Context, question string) (Answer, error) {
	hits, err := a.searcher.Find(ctx, question, a.hitsNumber)
	if err != nil {
		return Answer{}, fmt.Errorf("answerer error: %w", err)
	}
	userPrompt, sources := a.parsePrompt(hits, question)
	if userPrompt == "" {
		return Answer{
			Text: noData,
			Sources: sources,
		}, nil
	}
	answerText, err := a.generator.Generate(ctx, systemPrompt, userPrompt)
	
	return Answer{
		Text: answerText,
		Sources: sources,
	}, nil
}

func (a *Answerer) parsePrompt(hits []Hit, question string) (string, []Hit) {
	var relevantHits []Hit
	for _, v := range hits {
		if v.Score >= a.minScore {
			relevantHits = append(relevantHits, v)
		}
	} 

	if len(relevantHits) == 0 {
		return "", relevantHits
	}

	fragments := make([]Fragment, len(relevantHits))
	for i, v := range relevantHits {
		fragments[i] = Fragment{
			ID: v.Chunk.ID,
			Path: strings.Join(v.Chunk.Path, ">"),
			Text: v.Chunk.Text,
		}
	}

	query := Query{
		Fragments: fragments,
		Question: question,
	}

	queryXml, _ := xml.Marshal(query)
	return string(queryXml), relevantHits
}
