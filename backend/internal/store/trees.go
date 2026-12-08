package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/reassay/reassay/internal/cas"
	historypkg "github.com/reassay/reassay/internal/history"
)

var ErrTreeLoad = errors.New("store: load file_trees")

func LoadTreeEntries(ctx context.Context, q Querier, h historypkg.Hash) ([]historypkg.Entry, error) {
	var raw string
	err := q.QueryRow(ctx,
		`SELECT entries_json FROM file_trees WHERE tree_sha256 = ?`,
		h[:],
	).Scan(&raw)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("%w: tree %x", ErrTreeLoad, h)
		}
		return nil, fmt.Errorf("%w: query: %w", ErrTreeLoad, err)
	}
	tree, err := cas.ParseEntriesJSON([]byte(raw))
	if err != nil {
		return nil, fmt.Errorf("%w: parse tree %x: %w", ErrTreeLoad, h, err)
	}
	return casEntriesToHistory(tree.Entries), nil
}

func casEntriesToHistory(in []cas.Entry) []historypkg.Entry {
	out := make([]historypkg.Entry, len(in))
	for i, e := range in {
		kind := historypkg.KindFile
		if e.Kind == cas.KindDir {
			kind = historypkg.KindDir
		}
		out[i] = historypkg.Entry{
			Name: e.Name,
			Kind: kind,
			Exec: e.Exec,
			Hash: historypkg.Hash(e.Hash),
		}
	}
	return out
}

type CASLoader struct {
	Q     Querier
	Blobs *cas.BlobStore
}

func (c *CASLoader) LoadTree(h historypkg.Hash) ([]historypkg.Entry, error) {

	return LoadTreeEntries(context.Background(), c.Q, h)
}

func (c *CASLoader) ReadBlob(h historypkg.Hash) ([]byte, error) {
	if c.Blobs == nil {
		return nil, fmt.Errorf("%w: blob store not configured", ErrBlobLoad)
	}
	return c.Blobs.Get(cas.Hash(h))
}
