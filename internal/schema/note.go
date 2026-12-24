package schema

import (
	"encoding/json"
	"errors"
	"fmt"
)

const CurrentSchemaVersion = "1.1"

// NoteIndex maps to data/index.json
type NoteIndex struct {
	SchemaVersion string          `json:"schema_version"`
	UpdatedAt     string          `json:"updated_at"`
	Series        []SeriesSummary `json:"series,omitempty"`
	Items         []NoteIndexItem `json:"items"`
}

// SeriesSummary aggregates chapters belonging to the same book or series.
type SeriesSummary struct {
	Slug         string   `json:"slug"`
	Title        string   `json:"title"`
	Subtitle     string   `json:"subtitle,omitempty"`
	SourceURL    string   `json:"source_url,omitempty"`
	SourceDomain string   `json:"source_domain,omitempty"`
	Tags         []string `json:"tags"`
	ChapterCount int      `json:"chapter_count"`
	TotalMinutes int      `json:"total_minutes"`
	TotalQuizzes int      `json:"total_quizzes"`
}

type NoteIndexItem struct {
	Slug           string   `json:"slug"`
	Title          string   `json:"title"`
	TLDR           string   `json:"tl_dr"`
	SourceURL      string   `json:"source_url"`
	SourceDomain   string   `json:"source_domain"`
	Tags           []string `json:"tags"`
	ReadingMinutes int      `json:"reading_minutes"`
	QuizCount      int      `json:"quiz_count"`
	Accent         string   `json:"accent,omitempty"`
	CreatedAt      string   `json:"created_at"`
	Series         string   `json:"series,omitempty"`
	SeriesTitle    string   `json:"series_title,omitempty"`
	Group          string   `json:"group,omitempty"`
	Order          int      `json:"order,omitempty"`
}

// Note maps to data/notes/<slug>/note.json
type Note struct {
	SchemaVersion  string    `json:"schema_version"`
	Slug           string    `json:"slug"`
	Title          string    `json:"title"`
	TLDR           string    `json:"tl_dr"`
	SourceURL      string    `json:"source_url"`
	SourceDomain   string    `json:"source_domain"`
	Tags           []string  `json:"tags"`
	ReadingMinutes int       `json:"reading_minutes"`
	Accent         string    `json:"accent,omitempty"`
	CreatedAt      string    `json:"created_at"`
	Series         string    `json:"series,omitempty"`
	SeriesTitle    string    `json:"series_title,omitempty"`
	SeriesSubtitle string    `json:"series_subtitle,omitempty"`
	Group          string    `json:"group,omitempty"`
	Order          int       `json:"order,omitempty"`
	Sections       []Section `json:"sections"`
}

// Section represents a pluggable content block rendered by the frontend registry.
type Section struct {
	ID       string          `json:"id"`
	Type     string          `json:"type"`
	NavLabel string          `json:"nav_label"`
	Payload  json.RawMessage `json:"payload"`
}

type TldrPayload struct {
	Headline  string   `json:"headline"`
	Takeaways []string `json:"takeaways"`
}

type DiagramPayload struct {
	Engine  string `json:"engine"`
	Caption string `json:"caption,omitempty"`
	Code    string `json:"code"`
}

type ConceptTable struct {
	Headers []string   `json:"headers"`
	Rows    [][]string `json:"rows"`
}

type ConceptLink struct {
	Label string `json:"label"`
	URL   string `json:"url"`
	Note  string `json:"note,omitempty"`
}

type ConceptItem struct {
	Title   string        `json:"title"`
	Summary string        `json:"summary"`
	Points  []string      `json:"points,omitempty"`
	Code    string        `json:"code,omitempty"`
	Table   *ConceptTable `json:"table,omitempty"`
	Links   []ConceptLink `json:"links,omitempty"`
	Tip     string        `json:"tip,omitempty"`
}

type ConceptsPayload struct {
	Items []ConceptItem `json:"items"`
}

type QuizQuestion struct {
	ID          string   `json:"id"`
	Question    string   `json:"question"`
	Options     []string `json:"options"`
	AnswerIndex int      `json:"answer_index"`
	Explanation string   `json:"explanation"`
}

type QuizPayload struct {
	Questions []QuizQuestion `json:"questions"`
}

// Validate checks required fields and known section payload schemas.
func (n *Note) Validate() error {
	if n.SchemaVersion == "" {
		return errors.New("schema_version is required")
	}
	if n.Slug == "" {
		return errors.New("slug is required")
	}
	if n.Title == "" {
		return errors.New("title is required")
	}
	if len(n.Sections) == 0 {
		return errors.New("at least one section is required")
	}

	seenIDs := make(map[string]bool, len(n.Sections))
	for i, sec := range n.Sections {
		if sec.ID == "" {
			return fmt.Errorf("section[%d]: id is required", i)
		}
		if seenIDs[sec.ID] {
			return fmt.Errorf("section[%d]: duplicate id %q", i, sec.ID)
		}
		seenIDs[sec.ID] = true
		if sec.Type == "" {
			return fmt.Errorf("section %q: type is required", sec.ID)
		}
		if len(sec.Payload) == 0 {
			return fmt.Errorf("section %q: payload is required", sec.ID)
		}

		switch sec.Type {
		case "tldr":
			var p TldrPayload
			if err := json.Unmarshal(sec.Payload, &p); err != nil {
				return fmt.Errorf("section %q (tldr): %w", sec.ID, err)
			}
			if p.Headline == "" {
				return fmt.Errorf("section %q (tldr): headline is required", sec.ID)
			}
		case "diagram":
			var p DiagramPayload
			if err := json.Unmarshal(sec.Payload, &p); err != nil {
				return fmt.Errorf("section %q (diagram): %w", sec.ID, err)
			}
			if p.Code == "" {
				return fmt.Errorf("section %q (diagram): code is required", sec.ID)
			}
		case "concepts":
			var p ConceptsPayload
			if err := json.Unmarshal(sec.Payload, &p); err != nil {
				return fmt.Errorf("section %q (concepts): %w", sec.ID, err)
			}
			if len(p.Items) == 0 {
				return fmt.Errorf("section %q (concepts): at least one item is required", sec.ID)
			}
		case "quiz":
			var p QuizPayload
			if err := json.Unmarshal(sec.Payload, &p); err != nil {
				return fmt.Errorf("section %q (quiz): %w", sec.ID, err)
			}
			for j, q := range p.Questions {
				if q.Question == "" || len(q.Options) < 2 {
					return fmt.Errorf("section %q (quiz) question[%d]: invalid question/options", sec.ID, j)
				}
				if q.AnswerIndex < 0 || q.AnswerIndex >= len(q.Options) {
					return fmt.Errorf("section %q (quiz) question[%d]: answer_index out of range", sec.ID, j)
				}
			}
		}
	}
	return nil
}

// QuizCount returns the total number of quiz questions across all quiz sections.
func (n *Note) QuizCount() int {
	total := 0
	for _, sec := range n.Sections {
		if sec.Type != "quiz" {
			continue
		}
		var p QuizPayload
		if err := json.Unmarshal(sec.Payload, &p); err == nil {
			total += len(p.Questions)
		}
	}
	return total
}
