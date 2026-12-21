package document

import (
	"time"
)

type Index struct {
	Model     string    `json:"model"`
	Dims      int       `json:"dims"`
	Source    string    `json:"source"`
	CreatedAt time.Time `json:"created_at"`
	Entries   []Entry   `json:"entries"`
}

type Entry struct {
	ID        string   `json:"id"`
	Path      []string `json:"path"`
	Text      string   `json:"text"`
	Embedding Vector   `json:"embedding"`
}
