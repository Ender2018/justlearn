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
	Slug            string   `json:"slug"`
	Title           string   `json:"title"`
	Subtitle        string   `json:"subtitle,omitempty"`
	SourceURL       string   `json:"source_url,omitempty"`
	SourceDomain    string   `json:"source_domain,omitempty"`
	Tags            []string `json:"tags"`
	ChapterCount    int      `json:"chapter_count"`
	TotalMinutes    int      `json:"total_minutes"`
	TotalQuizzes    int      `json:"total_quizzes"`
	TotalFlashcards int      `json:"total_flashcards,omitempty"`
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
	FlashcardCount int      `json:"flashcard_count,omitempty"`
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

type QuizOptionFeedback struct {
	Verdict string `json:"verdict"` // "best" | "acceptable" | "suboptimal"
	Detail  string `json:"detail"`
}

type QuizQuestion struct {
	ID              string               `json:"id"`
	Kind            string               `json:"kind,omitempty"` // "concept" | "scenario"
	Title           string               `json:"title,omitempty"`
	Context         string               `json:"context,omitempty"`
	Constraints     []string             `json:"constraints,omitempty"`
	Question        string               `json:"question"`
	Options         []string             `json:"options"`
	AnswerIndex     int                  `json:"answer_index"`
	Explanation     string               `json:"explanation"`
	OptionFeedbacks []QuizOptionFeedback `json:"option_feedbacks,omitempty"`
}

type QuizPayload struct {
	Questions []QuizQuestion `json:"questions"`
}

type FlashcardItem struct {
	ID    string `json:"id"`
	Tag   string `json:"tag,omitempty"`
	Front string `json:"front"`
	Back  string `json:"back"`
}

type FlashcardsPayload struct {
	Cards []FlashcardItem `json:"cards"`
}

type CodeWalkthroughStep struct {
	Title string `json:"title"`
	Lines [2]int `json:"lines"`
	Note  string `json:"note"`
}

type CodeWalkthroughTab struct {
	ID       string                `json:"id"`
	Label    string                `json:"label"`
	Language string                `json:"language,omitempty"`
	Code     string                `json:"code"`
	Steps    []CodeWalkthroughStep `json:"steps"`
}

type CodeWalkthroughPayload struct {
	Summary string               `json:"summary,omitempty"`
	Tabs    []CodeWalkthroughTab `json:"tabs"`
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
				if len(q.OptionFeedbacks) > 0 && len(q.OptionFeedbacks) != len(q.Options) {
					return fmt.Errorf("section %q (quiz) question[%d]: option_feedbacks length must match options", sec.ID, j)
				}
			}
		case "flashcards":
			var p FlashcardsPayload
			if err := json.Unmarshal(sec.Payload, &p); err != nil {
				return fmt.Errorf("section %q (flashcards): %w", sec.ID, err)
			}
			if len(p.Cards) == 0 {
				return fmt.Errorf("section %q (flashcards): at least one card is required", sec.ID)
			}
			for j, c := range p.Cards {
				if c.ID == "" || c.Front == "" || c.Back == "" {
					return fmt.Errorf("section %q (flashcards) card[%d]: id, front and back are required", sec.ID, j)
				}
			}
		case "code_walkthrough":
			var p CodeWalkthroughPayload
			if err := json.Unmarshal(sec.Payload, &p); err != nil {
				return fmt.Errorf("section %q (code_walkthrough): %w", sec.ID, err)
			}
			if len(p.Tabs) == 0 {
				return fmt.Errorf("section %q (code_walkthrough): at least one tab is required", sec.ID)
			}
			for j, tab := range p.Tabs {
				if tab.ID == "" || tab.Label == "" || tab.Code == "" {
					return fmt.Errorf("section %q (code_walkthrough) tab[%d]: id, label and code are required", sec.ID, j)
				}
				if len(tab.Steps) == 0 {
					return fmt.Errorf("section %q (code_walkthrough) tab[%d]: at least one step is required", sec.ID, j)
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

// FlashcardCount returns the total number of flashcards across all flashcards sections.
func (n *Note) FlashcardCount() int {
	total := 0
	for _, sec := range n.Sections {
		if sec.Type != "flashcards" {
			continue
		}
		var p FlashcardsPayload
		if err := json.Unmarshal(sec.Payload, &p); err == nil {
			total += len(p.Cards)
		}
	}
	return total
}
