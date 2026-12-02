package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/reassay/reassay/internal/cas"
	"github.com/reassay/reassay/internal/eh"
)

// ErrTreeLoad reports a file_trees read failure.
var ErrTreeLoad = errors.New("store: load file_trees")

// LoadTreeEntries loads file_trees.entries_json for h and maps it to eh.Entry.
func LoadTreeEntries(ctx context.Context, q Querier, h eh.Hash) ([]eh.Entry, error) {
	var raw string
	err := q.QueryRow(ctx,
		`SELECT entries_json FROM file_trees WHERE tree_sha256 = ?`,
		h[:],
	).Scan(&raw)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("%w: tree %x", ErrTreeLoad, h)
		}
		return nil, fmt.Errorf("%w: query: %v", ErrTreeLoad, err)
	}
	tree, err := cas.ParseEntriesJSON([]byte(raw))
	if err != nil {
		return nil, fmt.Errorf("%w: parse tree %x: %v", ErrTreeLoad, h, err)
	}
	return casEntriesToEH(tree.Entries), nil
}

func casEntriesToEH(in []cas.Entry) []eh.Entry {
	out := make([]eh.Entry, len(in))
	for i, e := range in {
		kind := eh.KindFile
		if e.Kind == cas.KindDir {
			kind = eh.KindDir
		}
		out[i] = eh.Entry{
			Name: e.Name,
			Kind: kind,
			Exec: e.Exec,
			Hash: eh.Hash(e.Hash),
		}
	}
	return out
}

// CASLoader implements eh.TreeLoader and eh.BlobReader from SQLite + on-disk CAS.
type CASLoader struct {
	Q     Querier
	Blobs *cas.BlobStore
}

// LoadTree implements eh.TreeLoader.
func (c *CASLoader) LoadTree(h eh.Hash) ([]eh.Entry, error) {
	// Querier has no context in eh.TreeLoader; snapshot walks are short reads.
	return LoadTreeEntries(context.Background(), c.Q, h)
}

// ReadBlob implements eh.BlobReader.
func (c *CASLoader) ReadBlob(h eh.Hash) ([]byte, error) {
	if c.Blobs == nil {
		return nil, fmt.Errorf("%w: blob store not configured", ErrBlobLoad)
	}
	return c.Blobs.Get(cas.Hash(h))
}
