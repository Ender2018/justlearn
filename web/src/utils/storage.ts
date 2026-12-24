import { ref } from 'vue'
import type { FlashcardStatus, QuizProgress } from '@/types/note'

const THEME_KEY = 'justlearn_theme_v2'
const QUIZ_PREFIX = 'justlearn_quiz_'
const FLASHCARD_PREFIX = 'justlearn_fc_'

// Editorial Paper (light) is the default flagship reading theme
export const isDark = ref<boolean>(false)

export function initTheme() {
  const saved = localStorage.getItem(THEME_KEY)
  isDark.value = saved ? saved === 'dark' : false
  applyTheme()
}

export function toggleTheme() {
  isDark.value = !isDark.value
  localStorage.setItem(THEME_KEY, isDark.value ? 'dark' : 'light')
  applyTheme()
}

function applyTheme() {
  document.documentElement.classList.toggle('dark', isDark.value)
}

export function loadQuizProgress(slug: string): QuizProgress | null {
  try {
    const raw = localStorage.getItem(QUIZ_PREFIX + slug)
    return raw ? (JSON.parse(raw) as QuizProgress) : null
  } catch {
    return null
  }
}

export function saveQuizProgress(slug: string, progress: QuizProgress) {
  localStorage.setItem(QUIZ_PREFIX + slug, JSON.stringify(progress))
}

export function clearQuizProgress(slug: string) {
  localStorage.removeItem(QUIZ_PREFIX + slug)
}

export function loadFlashcardProgress(slug: string): Record<string, FlashcardStatus> {
  try {
    const raw = localStorage.getItem(FLASHCARD_PREFIX + slug)
    return raw ? (JSON.parse(raw) as Record<string, FlashcardStatus>) : {}
  } catch {
    return {}
  }
}

export function saveFlashcardStatus(slug: string, cardId: string, status: FlashcardStatus) {
  const current = loadFlashcardProgress(slug)
  current[cardId] = status
  localStorage.setItem(FLASHCARD_PREFIX + slug, JSON.stringify(current))
}

export function clearFlashcardProgress(slug: string) {
  localStorage.removeItem(FLASHCARD_PREFIX + slug)
}
