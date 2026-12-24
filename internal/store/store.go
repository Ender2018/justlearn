package store

import (
	"context"

	"justlearn/internal/schema"
)

// NoteStore abstracts note persistence so Phase 1~2 (FileStore) can evolve to Phase 3 (SQLiteStore).
type NoteStore interface {
	List(ctx context.Context) (*schema.NoteIndex, error)
	Get(ctx context.Context, slug string) (*schema.Note, error)
	Save(ctx context.Context, note *schema.Note, sourceMD string) error
	RebuildIndex(ctx context.Context) error
	ValidateAll(ctx context.Context) error
}
