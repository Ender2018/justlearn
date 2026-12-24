package llm

import (
	"context"

	"justlearn/internal/schema"
)

// Generator defines the Phase 3 GPT generation & section-level refinement contract.
type Generator interface {
	GenerateNote(ctx context.Context, rawURL, markdown string) (*schema.Note, error)
	RefineSection(ctx context.Context, note *schema.Note, sectionID, instruction string) (*schema.Section, error)
}
