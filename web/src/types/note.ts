export interface NoteIndex {
  schema_version: string
  updated_at: string
  series?: SeriesSummary[]
  items: NoteIndexItem[]
}

export interface SeriesSummary {
  slug: string
  title: string
  subtitle?: string
  source_url?: string
  source_domain?: string
  tags: string[]
  chapter_count: number
  total_minutes: number
  total_quizzes: number
  total_flashcards?: number
}

export interface NoteIndexItem {
  slug: string
  title: string
  tl_dr: string
  source_url: string
  source_domain: string
  tags: string[]
  reading_minutes: number
  quiz_count: number
  flashcard_count?: number
  accent?: string
  created_at: string
  series?: string
  series_title?: string
  group?: string
  order?: number
}

export interface Note {
  schema_version: string
  slug: string
  title: string
  tl_dr: string
  source_url: string
  source_domain: string
  tags: string[]
  reading_minutes: number
  accent?: string
  created_at: string
  series?: string
  series_title?: string
  series_subtitle?: string
  group?: string
  order?: number
  sections: NoteSection[]
}

export interface NoteSection<T = any> {
  id: string
  type: string
  nav_label: string
  payload: T
}

export interface TldrPayload {
  headline: string
  takeaways: string[]
}

export interface DiagramPayload {
  engine: 'mermaid'
  caption?: string
  code: string
}

export interface ConceptTable {
  headers: string[]
  rows: string[][]
}

export interface ConceptLink {
  label: string
  url: string
  note?: string
}

export interface ConceptItem {
  title: string
  summary: string
  points?: string[]
  code?: string
  table?: ConceptTable
  links?: ConceptLink[]
  tip?: string
}

export interface ConceptsPayload {
  items: ConceptItem[]
}

export interface QuizOptionFeedback {
  verdict: 'best' | 'acceptable' | 'suboptimal'
  detail: string
}

export interface QuizQuestion {
  id: string
  kind?: 'concept' | 'scenario'
  title?: string
  context?: string
  constraints?: string[]
  question: string
  options: string[]
  answer_index: number
  explanation: string
  option_feedbacks?: QuizOptionFeedback[]
}

export interface QuizPayload {
  questions: QuizQuestion[]
}

export interface FlashcardItem {
  id: string
  tag?: string
  front: string
  back: string
}

export interface FlashcardsPayload {
  cards: FlashcardItem[]
}

export type FlashcardStatus = 'review' | 'mastered'

export interface CodeWalkthroughStep {
  title: string
  lines: [number, number]
  note: string
}

export interface CodeWalkthroughTab {
  id: string
  label: string
  language?: string
  code: string
  steps: CodeWalkthroughStep[]
}

export interface CodeWalkthroughPayload {
  summary?: string
  tabs: CodeWalkthroughTab[]
}

export interface QuizProgress {
  answered: Record<string, number> // questionId -> selected option index
  correctCount: number
  totalCount: number
  wrongIds?: string[]
}
