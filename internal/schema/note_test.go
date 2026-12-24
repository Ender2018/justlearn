package schema

import (
	"encoding/json"
	"testing"
)

func TestNoteValidate(t *testing.T) {
	validNote := &Note{
		SchemaVersion: CurrentSchemaVersion,
		Slug:          "test-note",
		Title:         "Test Note",
		Sections: []Section{
			{
				ID:       "sec-tldr",
				Type:     "tldr",
				NavLabel: "速览",
				Payload:  json.RawMessage(`{"headline":"Core takeaway","takeaways":["A","B"]}`),
			},
			{
				ID:       "sec-quiz",
				Type:     "quiz",
				NavLabel: "自测",
				Payload:  json.RawMessage(`{"questions":[{"id":"q1","question":"Q?","options":["A","B"],"answer_index":1,"explanation":"Because B"}]}`),
			},
		},
	}

	if err := validNote.Validate(); err != nil {
		t.Fatalf("expected valid note, got error: %v", err)
	}
	if got := validNote.QuizCount(); got != 1 {
		t.Fatalf("expected quiz count 1, got %d", got)
	}

	// Out-of-range answer_index should fail
	invalidQuiz := &Note{
		SchemaVersion: CurrentSchemaVersion,
		Slug:          "bad-quiz",
		Title:         "Bad Quiz",
		Sections: []Section{
			{
				ID:       "sec-quiz",
				Type:     "quiz",
				NavLabel: "自测",
				Payload:  json.RawMessage(`{"questions":[{"id":"q1","question":"Q?","options":["A","B"],"answer_index":5,"explanation":"Out of bounds"}]}`),
			},
		},
	}
	if err := invalidQuiz.Validate(); err == nil {
		t.Fatal("expected error for out-of-range answer_index, got nil")
	}
}
