package indexfile

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"

	"github.com/EvtushenkoN/golang-demo/internal/knowledge"
)

type Store struct {
	idx knowledge.Index
}

func Save(path string, idx knowledge.Index) (err error) {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("indexfile: create dir %q: %w", dir, err)
	}

	tmp, err := os.CreateTemp(dir, "index-*.json")
	if err != nil {
		return fmt.Errorf("indexfile: create temp file: %w", err)
	}
	// On any error below, close and remove the temp file.
	defer func() {
		if err != nil {
			tmp.Close()
			os.Remove(tmp.Name())
		}
	}()

	if err = json.NewEncoder(tmp).Encode(idx); err != nil {
		return fmt.Errorf("indexfile: encode: %w", err)
	}
	if err = tmp.Close(); err != nil {
		return fmt.Errorf("indexfile: close temp file: %w", err)
	}
	if err = os.Rename(tmp.Name(), path); err != nil {
		return fmt.Errorf("indexfile: rename to %q: %w", path, err)
	}
	return nil
}

func Open(path string) (*Store, error) {
	idx, err := load(path)
	if err != nil {
		return nil, err
	}
	return &Store{idx: idx}, nil
}

func load(path string) (knowledge.Index, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return knowledge.Index{}, fmt.Errorf("indexfile: %w", err) // путь уже в ошибке
	}

	var idx knowledge.Index
	if err := json.Unmarshal(data, &idx); err != nil {
		return knowledge.Index{}, fmt.Errorf("indexfile: parse %s: %w", path, err)
	}

	if idx.Model == "" || idx.Dims <= 0 {
		return knowledge.Index{}, fmt.Errorf("indexfile: %s: missing model or dims", path)
	}
	if len(idx.Entries) == 0 {
		return knowledge.Index{}, fmt.Errorf("indexfile: %s: no entries", path)
	}
	for i, e := range idx.Entries {
		if len(e.Embedding) != idx.Dims {
			return knowledge.Index{}, fmt.Errorf("indexfile: %s: entry %d (%s): vector has %d dims, want %d",
				path, i, e.ID, len(e.Embedding), idx.Dims)
		}
	}
	return idx, nil
}

func (s *Store) Search(ctx context.Context, query knowledge.Vector, k int) ([]knowledge.Hit, error) {
	if k <= 0 {
		return nil, fmt.Errorf("indexfile: k must be positive, got %d", k)
	}
	if len(query) != s.idx.Dims {
		return nil, fmt.Errorf("indexfile: query has %d dims, index has %d", len(query), s.idx.Dims)
	}

	hits := make([]knowledge.Hit, 0, len(s.idx.Entries))
	for _, e := range s.idx.Entries {
		hits = append(hits, knowledge.Hit{Entry: e, Score: knowledge.Cosine(query, e.Embedding)})
	}

	slices.SortFunc(hits, func(a, b knowledge.Hit) int {
		return cmp.Compare(b.Score, a.Score)
	})
	return hits[:min(k, len(hits))], nil
}

func (c *Store) Model() string { return c.idx.Model }

func (c *Store) Dims() int { return c.idx.Dims }

func (c *Store) Len() int { return len(c.idx.Entries) }