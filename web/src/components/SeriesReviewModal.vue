<script setup lang="ts">
import { ref, computed, watch } from 'vue'
import { useRouter } from 'vue-router'
import {
  X,
  Layers,
  RotateCcw,
  Shuffle,
  CheckCircle2,
  XCircle,
  AlertTriangle,
  Bookmark,
  ChevronLeft,
  ChevronRight,
  ExternalLink
} from 'lucide-vue-next'
import {
  loadFlashcardProgress,
  saveFlashcardStatus,
  loadQuizProgress,
  saveQuizProgress
} from '@/utils/storage'
import type {
  FlashcardItem,
  FlashcardsPayload,
  FlashcardStatus,
  Note,
  NoteIndexItem,
  QuizPayload,
  QuizQuestion
} from '@/types/note'

export type ReviewMode = 'flashcards' | 'wrong' | 'random'

interface AggregatedCard extends FlashcardItem {
  chapterSlug: string
  chapterTitle: string
  chapterOrder?: number
}

interface AggregatedQuestion {
  chapterSlug: string
  chapterTitle: string
  chapterOrder?: number
  question: QuizQuestion
  allQuestions: QuizQuestion[]
}

const props = defineProps<{
  open: boolean
  seriesTitle: string
  chapters: NoteIndexItem[]
  initialMode: ReviewMode
}>()

const emit = defineEmits<{
  (e: 'close'): void
  (e: 'updated'): void
}>()

const router = useRouter()
const mode = ref<ReviewMode>('random')
const loading = ref(false)
const noteCache = new Map<string, Note>()

// Flashcard state
const allCards = ref<AggregatedCard[]>([])
const fcFilter = ref<'all' | 'review'>('all')
const fcPos = ref(0)
const fcFlipped = ref(false)
const fcStatuses = ref<Record<string, FlashcardStatus>>({})

// Quiz state (shared for 'wrong' and 'random')
const quizItems = ref<AggregatedQuestion[]>([])
const sessionAnswers = ref<Record<string, number>>({})

async function fetchNote(slug: string): Promise<Note | null> {
  if (noteCache.has(slug)) return noteCache.get(slug)!
  try {
    const res = await fetch(`./data/notes/${slug}/note.json`)
    if (!res.ok) return null
    const data = (await res.json()) as Note
    noteCache.set(slug, data)
    return data
  } catch {
    return null
  }
}

function cardKey(c: AggregatedCard) {
  return `${c.chapterSlug}::${c.id}`
}

function qKey(item: AggregatedQuestion) {
  return `${item.chapterSlug}::${item.question.id}`
}

const visibleCards = computed(() => {
  if (fcFilter.value === 'all') return allCards.value
  return allCards.value.filter((c) => fcStatuses.value[cardKey(c)] !== 'mastered')
})

const currentCard = computed(() => {
  if (!visibleCards.value.length) return null
  return visibleCards.value[Math.min(fcPos.value, visibleCards.value.length - 1)] || null
})

async function loadFlashcards() {
  loading.value = true
  fcFlipped.value = false
  fcPos.value = 0
  try {
    const targets = props.chapters.filter((ch) => (ch.flashcard_count || 0) > 0)
    const notes = await Promise.all(targets.map((ch) => fetchNote(ch.slug)))
    const collected: AggregatedCard[] = []
    const statusMap: Record<string, FlashcardStatus> = {}

    notes.forEach((note, idx) => {
      if (!note) return
      const ch = targets[idx]
      const saved = loadFlashcardProgress(note.slug)
      for (const sec of note.sections) {
        if (sec.type !== 'flashcards') continue
        const payload = sec.payload as FlashcardsPayload
        for (const card of payload.cards || []) {
          const agg: AggregatedCard = {
            ...card,
            chapterSlug: note.slug,
            chapterTitle: note.title,
            chapterOrder: ch.order
          }
          collected.push(agg)
          if (saved[card.id]) {
            statusMap[cardKey(agg)] = saved[card.id]
          }
        }
      }
    })
    allCards.value = collected
    fcStatuses.value = statusMap
  } finally {
    loading.value = false
  }
}

async function loadWrongQuestions() {
  loading.value = true
  sessionAnswers.value = {}
  try {
    const candidateChapters = props.chapters.filter((ch) => {
      const prog = loadQuizProgress(ch.slug)
      if (!prog) return false
      if (prog.wrongIds && prog.wrongIds.length > 0) return true
      const answeredCount = Object.keys(prog.answered || {}).length
      return answeredCount > prog.correctCount
    })

    const notes = await Promise.all(candidateChapters.map((ch) => fetchNote(ch.slug)))
    const collected: AggregatedQuestion[] = []

    notes.forEach((note, idx) => {
      if (!note) return
      const ch = candidateChapters[idx]
      const prog = loadQuizProgress(note.slug)
      if (!prog?.answered) return

      const chapterQuestions: QuizQuestion[] = []
      for (const sec of note.sections) {
        if (sec.type !== 'quiz') continue
        const p = sec.payload as QuizPayload
        chapterQuestions.push(...(p.questions || []))
      }

      for (const q of chapterQuestions) {
        if (prog.answered[q.id] !== undefined && prog.answered[q.id] !== q.answer_index) {
          collected.push({
            chapterSlug: note.slug,
            chapterTitle: note.title,
            chapterOrder: ch.order,
            question: q,
            allQuestions: chapterQuestions
          })
        }
      }
    })
    quizItems.value = collected
  } finally {
    loading.value = false
  }
}

async function loadRandomQuiz() {
  loading.value = true
  sessionAnswers.value = {}
  try {
    const eligible = props.chapters.filter((ch) => (ch.quiz_count || 0) > 0)
    const shuffled = [...eligible].sort(() => Math.random() - 0.5).slice(0, 5)
    const notes = await Promise.all(shuffled.map((ch) => fetchNote(ch.slug)))
    const collected: AggregatedQuestion[] = []

    notes.forEach((note, idx) => {
      if (!note) return
      const ch = shuffled[idx]
      const chapterQuestions: QuizQuestion[] = []
      for (const sec of note.sections) {
        if (sec.type !== 'quiz') continue
        const p = sec.payload as QuizPayload
        chapterQuestions.push(...(p.questions || []))
      }
      if (!chapterQuestions.length) return
      const picked = chapterQuestions[Math.floor(Math.random() * chapterQuestions.length)]
      collected.push({
        chapterSlug: note.slug,
        chapterTitle: note.title,
        chapterOrder: ch.order,
        question: picked,
        allQuestions: chapterQuestions
      })
    })
    quizItems.value = collected
  } finally {
    loading.value = false
  }
}

function switchMode(next: ReviewMode) {
  mode.value = next
  if (next === 'flashcards') loadFlashcards()
  else if (next === 'wrong') loadWrongQuestions()
  else loadRandomQuiz()
}

function shuffleFlashcards() {
  allCards.value = [...allCards.value].sort(() => Math.random() - 0.5)
  fcPos.value = 0
  fcFlipped.value = false
}

function markCard(status: FlashcardStatus) {
  if (!currentCard.value) return
  const c = currentCard.value
  saveFlashcardStatus(c.chapterSlug, c.id, status)
  fcStatuses.value = { ...fcStatuses.value, [cardKey(c)]: status }
  emit('updated')
  if (fcPos.value < visibleCards.value.length - 1) {
    setTimeout(() => {
      fcFlipped.value = false
      fcPos.value += 1
    }, 200)
  } else {
    fcFlipped.value = false
  }
}

function selectQuizOption(item: AggregatedQuestion, oIdx: number) {
  const key = qKey(item)
  sessionAnswers.value = { ...sessionAnswers.value, [key]: oIdx }

  // Sync back to chapter localStorage progress
  const existing = loadQuizProgress(item.chapterSlug)
  const answered = { ...(existing?.answered || {}), [item.question.id]: oIdx }
  const correctCount = item.allQuestions.reduce(
    (acc, q) => acc + (answered[q.id] === q.answer_index ? 1 : 0),
    0
  )
  const wrongIds = item.allQuestions
    .filter((q) => answered[q.id] !== undefined && answered[q.id] !== q.answer_index)
    .map((q) => q.id)

  saveQuizProgress(item.chapterSlug, {
    answered,
    correctCount,
    totalCount: item.allQuestions.length,
    wrongIds
  })
  emit('updated')
}

function jumpToChapter(slug: string) {
  emit('close')
  router.push(`/note/${slug}`)
}

function verdictLabel(verdict?: string) {
  if (verdict === 'best') return '最优解'
  if (verdict === 'acceptable') return '次优可行'
  if (verdict === 'suboptimal') return '不推荐'
  return ''
}

watch(
  () => [props.open, props.initialMode] as const,
  ([isOpen, initMode]) => {
    if (isOpen) {
      switchMode(initMode)
    }
  }
)
</script>

<template>
  <Teleport to="body">
    <div
      v-if="open"
      class="fixed inset-0 z-50 bg-black/50 backdrop-blur-xs flex items-center justify-center p-4"
      @click.self="emit('close')"
    >
      <div class="editorial-card w-full max-w-3xl max-h-[88vh] rounded-2xl flex flex-col overflow-hidden shadow-2xl">
        <!-- Modal Header -->
        <div class="px-5 py-4 border-b border-[var(--border)] bg-[var(--bg-subtle)] flex items-center justify-between gap-3">
          <div class="min-w-0">
            <div class="font-mono text-[10px] uppercase tracking-[0.16em] text-[var(--accent)] font-semibold">
              SERIES REVIEW WORKBENCH
            </div>
            <h3 class="font-serif-editorial text-base sm:text-lg font-bold truncate">
              {{ seriesTitle }} · 整书复习工作台
            </h3>
          </div>
          <button
            @click="emit('close')"
            class="p-1.5 rounded-lg border border-[var(--border)] bg-[var(--surface-solid)] text-[var(--text-muted)] hover:text-[var(--text)] cursor-pointer"
          >
            <X class="w-4 h-4" />
          </button>
        </div>

        <!-- Mode Tabs -->
        <div class="px-5 py-3 border-b border-[var(--border)] flex flex-wrap items-center justify-between gap-2 bg-[var(--surface-solid)]">
          <div class="inline-flex rounded-lg p-1 bg-[var(--bg-subtle)] border border-[var(--border)]">
            <button
              v-for="tab in [
                { id: 'flashcards', label: '本书闪卡' },
                { id: 'wrong', label: '错题重练' },
                { id: 'random', label: '随机抽测 5 题' }
              ]"
              :key="tab.id"
              @click="switchMode(tab.id as ReviewMode)"
              class="px-3 py-1 rounded-md text-xs font-medium transition cursor-pointer"
              :class="
                mode === tab.id
                  ? 'bg-[var(--surface-solid)] text-[var(--text)] shadow-xs font-semibold'
                  : 'text-[var(--text-muted)] hover:text-[var(--text)]'
              "
            >
              {{ tab.label }}
            </button>
          </div>

          <div v-if="mode === 'flashcards' && allCards.length > 0" class="flex items-center gap-2">
            <button
              @click="fcFilter = fcFilter === 'all' ? 'review' : 'all'; fcPos = 0; fcFlipped = false"
              class="px-2.5 py-1 rounded-md text-xs border border-[var(--border)] text-[var(--text-muted)] hover:text-[var(--text)] cursor-pointer"
            >
              {{ fcFilter === 'all' ? '只看待巩固' : '显示全部闪卡' }}
            </button>
            <button
              @click="shuffleFlashcards"
              class="inline-flex items-center gap-1 px-2.5 py-1 rounded-md text-xs border border-[var(--border)] text-[var(--text-muted)] hover:text-[var(--text)] cursor-pointer"
            >
              <Shuffle class="w-3.5 h-3.5" /> 随机
            </button>
          </div>

          <button
            v-if="mode === 'random'"
            @click="loadRandomQuiz"
            class="inline-flex items-center gap-1 px-2.5 py-1 rounded-md text-xs border border-[var(--border)] text-[var(--text-muted)] hover:text-[var(--text)] cursor-pointer"
          >
            <RotateCcw class="w-3.5 h-3.5" /> 换一组 5 题
          </button>
        </div>

        <!-- Body -->
        <div class="p-5 overflow-y-auto flex-1 space-y-4">
          <div v-if="loading" class="py-12 text-center text-sm text-[var(--text-muted)]">
            正在汇总本书复习内容...
          </div>

          <!-- FLASHCARDS MODE -->
          <template v-else-if="mode === 'flashcards'">
            <div v-if="allCards.length === 0" class="py-10 text-center space-y-2">
              <Layers class="w-8 h-8 text-[var(--text-muted)] mx-auto opacity-50" />
              <div class="font-serif-editorial font-bold text-sm">本书暂无已生成的闪卡</div>
              <p class="text-xs text-[var(--text-muted)]">为章节添加 <code>flashcards</code> 模块后，这里会自动聚合整本书的闪卡。</p>
            </div>

            <div v-else-if="!currentCard" class="py-10 text-center space-y-3">
              <CheckCircle2 class="w-8 h-8 text-[var(--success)] mx-auto" />
              <div class="font-serif-editorial font-bold text-sm">所有闪卡均已标记为「已掌握」</div>
              <button
                @click="fcFilter = 'all'; fcPos = 0"
                class="px-3 py-1.5 rounded-lg text-xs border border-[var(--border)] hover:border-[var(--border-strong)] cursor-pointer"
              >
                切回查看全部闪卡
              </button>
            </div>

            <div v-else class="space-y-4">
              <div class="flex items-center justify-between text-xs text-[var(--text-muted)]">
                <button
                  @click="jumpToChapter(currentCard.chapterSlug)"
                  class="inline-flex items-center gap-1 text-[var(--accent)] hover:underline cursor-pointer truncate max-w-[70%]"
                >
                  <span>出自：{{ currentCard.chapterTitle }}</span>
                  <ExternalLink class="w-3 h-3 shrink-0" />
                </button>
                <span class="font-mono">{{ fcPos + 1 }} / {{ visibleCards.length }}</span>
              </div>

              <div
                @click="fcFlipped = !fcFlipped"
                class="editorial-card rounded-xl p-6 min-h-[210px] flex flex-col justify-between cursor-pointer select-none"
                :class="fcFlipped ? 'border-[var(--success)]' : 'hover:border-[var(--border-strong)]'"
              >
                <div class="space-y-3">
                  <div class="flex items-center justify-between">
                    <span
                      class="px-2 py-0.5 rounded text-[11px] font-semibold"
                      :class="fcFlipped ? 'bg-[var(--success-soft)] text-[var(--success)]' : 'bg-[var(--accent-soft)] text-[var(--accent)]'"
                    >
                      {{ fcFlipped ? '参考解析' : currentCard.tag || '核心考点' }}
                    </span>
                    <span
                      v-if="fcStatuses[cardKey(currentCard)]"
                      class="font-mono text-[11px]"
                      :class="fcStatuses[cardKey(currentCard)] === 'mastered' ? 'text-[var(--success)]' : 'text-[var(--warn)]'"
                    >
                      {{ fcStatuses[cardKey(currentCard)] === 'mastered' ? '已掌握' : '待巩固' }}
                    </span>
                  </div>
                  <div v-if="!fcFlipped" class="font-serif-editorial text-base sm:text-lg font-bold leading-relaxed">
                    {{ currentCard.front }}
                  </div>
                  <div v-else class="text-sm sm:text-base leading-relaxed">
                    {{ currentCard.back }}
                  </div>
                </div>
                <div class="pt-4 text-right font-mono text-[11px] text-[var(--text-muted)]">
                  {{ fcFlipped ? '点击翻回问题 ↺' : '点击翻面核对 ↻' }}
                </div>
              </div>

              <div class="flex flex-wrap items-center justify-between gap-2">
                <div class="flex gap-2">
                  <button
                    @click="fcFlipped = false; fcPos = (fcPos - 1 + visibleCards.length) % visibleCards.length"
                    class="inline-flex items-center gap-1 px-3 py-1.5 rounded-lg text-xs border border-[var(--border)] cursor-pointer"
                  >
                    <ChevronLeft class="w-3.5 h-3.5" /> 上一张
                  </button>
                  <button
                    @click="fcFlipped = false; fcPos = (fcPos + 1) % visibleCards.length"
                    class="inline-flex items-center gap-1 px-3 py-1.5 rounded-lg text-xs border border-[var(--border)] cursor-pointer"
                  >
                    下一张 <ChevronRight class="w-3.5 h-3.5" />
                  </button>
                </div>
                <div class="flex gap-2">
                  <button
                    @click="markCard('review')"
                    class="inline-flex items-center gap-1 px-3 py-1.5 rounded-lg text-xs border border-[var(--border)] hover:border-[var(--warn)] hover:text-[var(--warn)] cursor-pointer"
                  >
                    <Bookmark class="w-3.5 h-3.5" /> 待巩固
                  </button>
                  <button
                    @click="markCard('mastered')"
                    class="inline-flex items-center gap-1 px-3 py-1.5 rounded-lg text-xs border border-[var(--border)] hover:border-[var(--success)] hover:text-[var(--success)] cursor-pointer"
                  >
                    <CheckCircle2 class="w-3.5 h-3.5" /> 已掌握
                  </button>
                </div>
              </div>
            </div>
          </template>

          <!-- WRONG / RANDOM QUIZ MODE -->
          <template v-else>
            <div v-if="quizItems.length === 0" class="py-10 text-center space-y-2">
              <CheckCircle2 class="w-8 h-8 text-[var(--success)] mx-auto" />
              <div class="font-serif-editorial font-bold text-sm">
                {{ mode === 'wrong' ? '目前没有答错的题目' : '暂无可抽取的测验题' }}
              </div>
              <p class="text-xs text-[var(--text-muted)]">
                {{ mode === 'wrong' ? '你在各章随堂测验中做错的题会自动归集到这里，也可以先试试「随机抽测 5 题」。' : '' }}
              </p>
            </div>

            <div v-else class="space-y-4">
              <div
                v-for="(item, idx) in quizItems"
                :key="qKey(item)"
                class="editorial-card rounded-xl p-4 sm:p-5 space-y-3"
              >
                <div class="flex flex-wrap items-center justify-between gap-2 text-xs">
                  <button
                    @click="jumpToChapter(item.chapterSlug)"
                    class="inline-flex items-center gap-1 text-[var(--accent)] hover:underline cursor-pointer"
                  >
                    <span class="font-mono font-semibold">#{{ idx + 1 }}</span>
                    <span>{{ item.chapterTitle }}</span>
                    <ExternalLink class="w-3 h-3" />
                  </button>
                  <span
                    class="px-2 py-0.5 rounded text-[11px] font-semibold"
                    :class="item.question.kind === 'scenario' ? 'bg-[var(--accent-soft)] text-[var(--accent)]' : 'bg-[var(--bg-subtle)] text-[var(--text-muted)]'"
                  >
                    {{ item.question.kind === 'scenario' ? '实战决策' : '概念辨析' }}
                  </span>
                </div>

                <div
                  v-if="item.question.kind === 'scenario' && (item.question.title || item.question.context)"
                  class="p-3 rounded-lg bg-[var(--bg-subtle)] border border-[var(--border)] space-y-1.5 text-xs"
                >
                  <div v-if="item.question.title" class="font-bold text-[var(--text)]">{{ item.question.title }}</div>
                  <p v-if="item.question.context" class="text-[var(--text-muted)]">{{ item.question.context }}</p>
                  <div v-if="item.question.constraints?.length" class="flex flex-wrap gap-1 pt-0.5">
                    <span
                      v-for="c in item.question.constraints"
                      :key="c"
                      class="px-1.5 py-0.5 rounded font-mono text-[10px] bg-[var(--surface-solid)] border border-[var(--border)] text-[var(--accent)]"
                    >
                      {{ c }}
                    </span>
                  </div>
                </div>

                <div class="font-serif-editorial font-bold text-sm leading-snug">
                  {{ item.question.question }}
                </div>

                <div class="space-y-1.5">
                  <button
                    v-for="(opt, oIdx) in item.question.options"
                    :key="oIdx"
                    @click="selectQuizOption(item, oIdx)"
                    class="w-full text-left px-3 py-2 rounded-lg text-xs sm:text-sm border transition flex items-center justify-between gap-2 cursor-pointer"
                    :class="[
                      sessionAnswers[qKey(item)] === undefined
                        ? 'border-[var(--border)] bg-[var(--bg)] hover:border-[var(--border-strong)]'
                        : oIdx === item.question.answer_index
                          ? 'border-[var(--success)] bg-[var(--success-soft)] font-medium'
                          : sessionAnswers[qKey(item)] === oIdx && item.question.option_feedbacks?.[oIdx]?.verdict === 'acceptable'
                            ? 'border-[var(--warn)] bg-[var(--warn-soft)]'
                            : sessionAnswers[qKey(item)] === oIdx
                              ? 'border-[var(--danger)] bg-[var(--danger-soft)]'
                              : 'border-[var(--border)] opacity-55'
                    ]"
                  >
                    <span>{{ opt }}</span>
                    <CheckCircle2
                      v-if="sessionAnswers[qKey(item)] !== undefined && oIdx === item.question.answer_index"
                      class="w-4 h-4 text-[var(--success)] shrink-0"
                    />
                    <AlertTriangle
                      v-else-if="sessionAnswers[qKey(item)] === oIdx && item.question.option_feedbacks?.[oIdx]?.verdict === 'acceptable'"
                      class="w-4 h-4 text-[var(--warn)] shrink-0"
                    />
                    <XCircle
                      v-else-if="sessionAnswers[qKey(item)] === oIdx && oIdx !== item.question.answer_index"
                      class="w-4 h-4 text-[var(--danger)] shrink-0"
                    />
                  </button>
                </div>

                <div
                  v-if="sessionAnswers[qKey(item)] !== undefined"
                  class="text-xs px-3 py-2.5 rounded-lg bg-[var(--bg-subtle)] space-y-2 leading-relaxed"
                >
                  <div>
                    <span
                      class="font-semibold mr-1"
                      :class="sessionAnswers[qKey(item)] === item.question.answer_index ? 'text-[var(--success)]' : 'text-[var(--danger)]'"
                    >
                      {{ sessionAnswers[qKey(item)] === item.question.answer_index ? '回答正确：' : '解析参考：' }}
                    </span>
                    <span class="text-[var(--text-muted)]">{{ item.question.explanation }}</span>
                  </div>
                  <div v-if="item.question.option_feedbacks?.length" class="space-y-1">
                    <div
                      v-for="(fb, fIdx) in item.question.option_feedbacks"
                      :key="fIdx"
                      class="p-2 rounded bg-[var(--surface-solid)] border border-[var(--border)]"
                    >
                      <span class="font-semibold">{{ item.question.options[fIdx] }}</span>
                      <span class="ml-1.5 text-[10px] font-bold text-[var(--accent)]">[{{ verdictLabel(fb.verdict) }}]</span>
                      <div class="text-[var(--text-muted)] mt-0.5">{{ fb.detail }}</div>
                    </div>
                  </div>
                </div>
              </div>
            </div>
          </template>
        </div>
      </div>
    </div>
  </Teleport>
</template>
