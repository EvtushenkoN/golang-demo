package indexfile

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/EvtushenkoN/golang-demo/internal/knowledge"
)

type Store struct {
	idx knowledge.Index
}

func NewStore(idx knowledge.Index) *Store {
	return &Store{idx: idx}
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

/*
func Load(path string) (knowledge.Index, error)

func (s *Store) Search(ctx context.Context, q knowledge.Vector, k int) ([]knowledge.Hit, error)

var _ knowledge.Store = (*Store)(nil)
*/
