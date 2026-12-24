package store

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"time"

	"justlearn/internal/schema"
)

// FileStore persists notes as static JSON and Markdown files under dataDir.
type FileStore struct {
	dataDir string
}

func NewFileStore(dataDir string) *FileStore {
	return &FileStore{dataDir: dataDir}
}

func (s *FileStore) indexPath() string {
	return filepath.Join(s.dataDir, "index.json")
}

func (s *FileStore) notesDir() string {
	return filepath.Join(s.dataDir, "notes")
}

func (s *FileStore) notePath(slug string) string {
	return filepath.Join(s.notesDir(), slug, "note.json")
}

func (s *FileStore) List(_ context.Context) (*schema.NoteIndex, error) {
	raw, err := os.ReadFile(s.indexPath())
	if err != nil {
		return nil, fmt.Errorf("read index.json: %w", err)
	}
	var idx schema.NoteIndex
	if err := json.Unmarshal(raw, &idx); err != nil {
		return nil, fmt.Errorf("parse index.json: %w", err)
	}
	return &idx, nil
}

func (s *FileStore) Get(_ context.Context, slug string) (*schema.Note, error) {
	raw, err := os.ReadFile(s.notePath(slug))
	if err != nil {
		return nil, fmt.Errorf("read note %q: %w", slug, err)
	}
	var note schema.Note
	if err := json.Unmarshal(raw, &note); err != nil {
		return nil, fmt.Errorf("parse note %q: %w", slug, err)
	}
	return &note, nil
}

func (s *FileStore) Save(ctx context.Context, note *schema.Note, sourceMD string) error {
	if err := note.Validate(); err != nil {
		return fmt.Errorf("invalid note: %w", err)
	}
	dir := filepath.Join(s.notesDir(), note.Slug)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("create note dir: %w", err)
	}
	raw, err := json.MarshalIndent(note, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal note: %w", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "note.json"), append(raw, '\n'), 0o644); err != nil {
		return fmt.Errorf("write note.json: %w", err)
	}
	if sourceMD != "" {
		if err := os.WriteFile(filepath.Join(dir, "source.md"), []byte(sourceMD), 0o644); err != nil {
			return fmt.Errorf("write source.md: %w", err)
		}
	}
	return s.RebuildIndex(ctx)
}

func (s *FileStore) RebuildIndex(ctx context.Context) error {
	entries, err := os.ReadDir(s.notesDir())
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("read notes dir: %w", err)
	}

	items := make([]schema.NoteIndexItem, 0, len(entries))
	seriesMap := make(map[string]*schema.SeriesSummary)
	seriesTagCounts := make(map[string]map[string]int)

	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		note, err := s.Get(ctx, entry.Name())
		if err != nil {
			return err
		}
		if err := note.Validate(); err != nil {
			return fmt.Errorf("validate note %q: %w", entry.Name(), err)
		}
		qCount := note.QuizCount()
		fcCount := note.FlashcardCount()
		items = append(items, schema.NoteIndexItem{
			Slug:           note.Slug,
			Title:          note.Title,
			TLDR:           note.TLDR,
			SourceURL:      note.SourceURL,
			SourceDomain:   note.SourceDomain,
			Tags:           note.Tags,
			ReadingMinutes: note.ReadingMinutes,
			QuizCount:      qCount,
			FlashcardCount: fcCount,
			Accent:         note.Accent,
			CreatedAt:      note.CreatedAt,
			Series:         note.Series,
			SeriesTitle:    note.SeriesTitle,
			Group:          note.Group,
			Order:          note.Order,
		})

		if note.Series != "" {
			ss, ok := seriesMap[note.Series]
			if !ok {
				title := note.SeriesTitle
				if title == "" {
					title = note.Series
				}
				ss = &schema.SeriesSummary{
					Slug:         note.Series,
					Title:        title,
					Subtitle:     note.SeriesSubtitle,
					SourceURL:    "https://" + note.SourceDomain + "/",
					SourceDomain: note.SourceDomain,
					Tags:         []string{},
				}
				seriesMap[note.Series] = ss
				seriesTagCounts[note.Series] = make(map[string]int)
			}
			if ss.Subtitle == "" && note.SeriesSubtitle != "" {
				ss.Subtitle = note.SeriesSubtitle
			}
			ss.ChapterCount++
			ss.TotalMinutes += note.ReadingMinutes
			ss.TotalQuizzes += qCount
			ss.TotalFlashcards += fcCount
			for _, t := range note.Tags {
				seriesTagCounts[note.Series][t]++
			}
		}
	}

	const maxSeriesTags = 4
	for slug, ss := range seriesMap {
		counts := seriesTagCounts[slug]
		type tagFreq struct {
			tag   string
			count int
		}
		ranked := make([]tagFreq, 0, len(counts))
		for t, c := range counts {
			if t == ss.Title {
				continue
			}
			ranked = append(ranked, tagFreq{tag: t, count: c})
		}
		sort.Slice(ranked, func(i, j int) bool {
			if ranked[i].count != ranked[j].count {
				return ranked[i].count > ranked[j].count
			}
			return ranked[i].tag < ranked[j].tag
		})
		limit := len(ranked)
		if limit > maxSeriesTags {
			limit = maxSeriesTags
		}
		ss.Tags = make([]string, 0, limit)
		for i := 0; i < limit; i++ {
			ss.Tags = append(ss.Tags, ranked[i].tag)
		}
	}

	sort.Slice(items, func(i, j int) bool {
		if items[i].Series != "" && items[i].Series == items[j].Series && items[i].Order != items[j].Order {
			return items[i].Order < items[j].Order
		}
		if items[i].CreatedAt == items[j].CreatedAt {
			return items[i].Slug < items[j].Slug
		}
		return items[i].CreatedAt > items[j].CreatedAt
	})

	seriesList := make([]schema.SeriesSummary, 0, len(seriesMap))
	for _, ss := range seriesMap {
		seriesList = append(seriesList, *ss)
	}
	sort.Slice(seriesList, func(i, j int) bool {
		return seriesList[i].Slug < seriesList[j].Slug
	})

	idx := schema.NoteIndex{
		SchemaVersion: schema.CurrentSchemaVersion,
		UpdatedAt:     time.Now().Format(time.RFC3339),
		Series:        seriesList,
		Items:         items,
	}
	raw, err := json.MarshalIndent(idx, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal index.json: %w", err)
	}
	return os.WriteFile(s.indexPath(), append(raw, '\n'), 0o644)
}

func (s *FileStore) ValidateAll(ctx context.Context) error {
	entries, err := os.ReadDir(s.notesDir())
	if err != nil {
		return fmt.Errorf("read notes dir: %w", err)
	}
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		note, err := s.Get(ctx, entry.Name())
		if err != nil {
			return err
		}
		if err := note.Validate(); err != nil {
			return fmt.Errorf("note %q failed validation: %w", entry.Name(), err)
		}
	}
	_, err = s.List(ctx)
	return err
}
