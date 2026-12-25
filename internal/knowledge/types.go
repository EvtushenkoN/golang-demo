package knowledge

import "time"

// Vector is an embedding: the position of a text in meaning space.
type Vector []float32

// Document is a source document split into sections by headings.
type Document struct {
	Title    string
	Sections []Section
}

// Section is a heading with the text under it.
// Level 0 is text before the first heading.
type Section struct {
	Level  int
	Header string
	Body   string
}

// Chunk is a piece of text ready to be embedded.
type Chunk struct {
	ID   string   `json:"id"`
	Path []string `json:"path"` // headings from the top level down to this chunk
	Text string   `json:"text"`
}

// Entry is a chunk together with its embedding: one record of the index.
type Entry struct {
	Chunk
	Embedding Vector `json:"embedding"`
}

type Hit struct {
	Entry
	Score float32
}

// Index is the searchable knowledge base, stored as index.json.
type Index struct {
	Model     string    `json:"model"` // embedding model the vectors were built with
	Dims      int       `json:"dims"`
	Source    string    `json:"source"`
	CreatedAt time.Time `json:"created_at"`
	Entries   []Entry   `json:"entries"`
}
