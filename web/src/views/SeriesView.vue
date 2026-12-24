<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import {
  ArrowLeft,
  ExternalLink,
  Clock,
  CheckCircle2,
  Circle,
  Play,
  Search,
  ArrowRight,
  Layers,
  RotateCcw,
  Shuffle
} from 'lucide-vue-next'
import { loadQuizProgress } from '@/utils/storage'
import SeriesReviewModal, { type ReviewMode } from '@/components/SeriesReviewModal.vue'
import type { NoteIndexItem, SeriesSummary } from '@/types/note'

const props = defineProps<{ slug: string }>()
const router = useRouter()

const series = ref<SeriesSummary | null>(null)
const chapters = ref<NoteIndexItem[]>([])
const loading = ref(true)
const error = ref('')
const query = ref('')
const statusFilter = ref<'all' | 'todo' | 'done'>('all')
const reviewOpen = ref(false)
const reviewMode = ref<ReviewMode>('random')
const progressTick = ref(0)

function getChapterStatus(item: NoteIndexItem) {
  void progressTick.value
  const prog = loadQuizProgress(item.slug)
  const answered = prog ? Object.keys(prog.answered || {}).length : 0
  const total = item.quiz_count || 0
  const done = total > 0 && answered >= total
  return { answered, total, done }
}

const wrongQuestionCount = computed(() => {
  void progressTick.value
  return chapters.value.reduce((acc, ch) => {
    const prog = loadQuizProgress(ch.slug)
    if (!prog) return acc
    if (prog.wrongIds) return acc + prog.wrongIds.length
    const answeredCount = Object.keys(prog.answered || {}).length
    return acc + Math.max(0, answeredCount - (prog.correctCount || 0))
  }, 0)
})

const totalFlashcards = computed(() =>
  chapters.value.reduce((acc, ch) => acc + (ch.flashcard_count || 0), 0)
)

function openReview(mode: ReviewMode) {
  reviewMode.value = mode
  reviewOpen.value = true
}

const completedCount = computed(() => chapters.value.filter((c) => getChapterStatus(c).done).length)
const overallPercent = computed(() =>
  chapters.value.length ? Math.round((completedCount.value / chapters.value.length) * 100) : 0
)

const nextToLearn = computed(() => {
  return chapters.value.find((c) => !getChapterStatus(c).done) || chapters.value[0] || null
})

const filteredChapters = computed(() => {
  const q = query.value.trim().toLowerCase()
  return chapters.value.filter((item) => {
    const matchQuery =
      !q ||
      item.title.toLowerCase().includes(q) ||
      item.tl_dr.toLowerCase().includes(q) ||
      (item.group || '').toLowerCase().includes(q)
    const { done } = getChapterStatus(item)
    const matchStatus =
      statusFilter.value === 'all' ||
      (statusFilter.value === 'done' && done) ||
      (statusFilter.value === 'todo' && !done)
    return matchQuery && matchStatus
  })
})

const groupedChapters = computed(() => {
  const groups: Array<{ name: string; items: NoteIndexItem[] }> = []
  const map = new Map<string, NoteIndexItem[]>()
  for (const ch of filteredChapters.value) {
    const g = ch.group || '全部章节'
    if (!map.has(g)) {
      map.set(g, [])
      groups.push({ name: g, items: map.get(g)! })
    }
    map.get(g)!.push(ch)
  }
  return groups
})

onMounted(async () => {
  try {
    const res = await fetch('./data/index.json')
    if (!res.ok) throw new Error(`HTTP ${res.status}`)
    const data = await res.json()
    series.value = (data.series || []).find((s: SeriesSummary) => s.slug === props.slug) || null
    chapters.value = (data.items || [])
      .filter((i: NoteIndexItem) => i.series === props.slug)
      .sort((a: NoteIndexItem, b: NoteIndexItem) => (a.order || 0) - (b.order || 0))
    if (!series.value && chapters.value.length === 0) {
      error.value = `找不到合集：${props.slug}`
    }
  } catch (e: any) {
    error.value = e?.message || '加载失败'
  } finally {
    loading.value = false
  }
})
</script>

<template>
  <div v-if="loading" class="max-w-5xl mx-auto px-4 py-16 text-center text-sm text-[var(--text-muted)]">
    正在翻开书籍目录...
  </div>

  <div v-else-if="error || !series" class="max-w-3xl mx-auto px-4 py-12 space-y-4">
    <div class="p-4 rounded-lg bg-[var(--danger-soft)] text-[var(--danger)] text-sm">{{ error }}</div>
    <button @click="router.push('/')" class="inline-flex items-center gap-1.5 text-sm text-[var(--accent)] cursor-pointer">
      <ArrowLeft class="w-4 h-4" /> 返回书架
    </button>
  </div>

  <div v-else class="max-w-5xl mx-auto px-4 sm:px-6 py-8 sm:py-10 space-y-9">
    <button
      @click="router.push('/')"
      class="inline-flex items-center gap-1.5 text-xs font-medium text-[var(--text-muted)] hover:text-[var(--text)] cursor-pointer"
    >
      <ArrowLeft class="w-3.5 h-3.5" /> 返回书架
    </button>

    <!-- Editorial Book Header -->
    <section class="editorial-card rounded-xl p-6 sm:p-8 space-y-6">
      <div class="flex flex-col lg:flex-row lg:items-start justify-between gap-6">
        <div class="space-y-3 max-w-2xl">
          <div class="font-mono text-[11px] uppercase tracking-[0.16em] text-[var(--accent)] font-semibold">
            BOOK EDITION · {{ series.chapter_count }} CHAPTERS · {{ series.total_minutes }} MIN · {{ series.total_quizzes }} QUIZZES
          </div>
          <h1 class="font-serif-editorial text-2xl sm:text-4xl font-bold tracking-tight leading-tight">
            {{ series.title }}
          </h1>
          <p v-if="series.subtitle" class="text-sm text-[var(--text-muted)] leading-relaxed">
            {{ series.subtitle }}
          </p>
          <div class="flex flex-wrap items-center gap-1.5 pt-1">
            <span
              v-for="tag in series.tags"
              :key="tag"
              class="px-2.5 py-0.5 rounded text-xs bg-[var(--bg-subtle)] text-[var(--text-muted)]"
            >
              {{ tag }}
            </span>
          </div>
        </div>

        <div class="flex flex-col sm:flex-row lg:flex-col gap-2.5 shrink-0 lg:min-w-[210px]">
          <button
            v-if="nextToLearn"
            @click="router.push(`/note/${nextToLearn.slug}`)"
            class="inline-flex items-center justify-center gap-2 px-5 py-2.5 rounded-lg text-sm font-semibold text-white bg-[var(--accent)] hover:opacity-90 transition cursor-pointer"
          >
            <Play class="w-3.5 h-3.5 fill-current" />
            <span>{{ completedCount > 0 ? `继续 · 第 ${nextToLearn.order} 章` : '开始第 1 章精读' }}</span>
          </button>
          <a
            v-if="series.source_url"
            :href="series.source_url"
            target="_blank"
            rel="noopener noreferrer"
            class="inline-flex items-center justify-center gap-1.5 px-4 py-2 rounded-lg text-xs font-medium border border-[var(--border)] text-[var(--text-muted)] hover:text-[var(--text)] hover:border-[var(--border-strong)] transition"
          >
            <ExternalLink class="w-3.5 h-3.5" />
            原书站点 ({{ series.source_domain }})
          </a>
        </div>
      </div>

      <!-- Progress Hairline -->
      <div class="pt-4 border-t border-[var(--border)] space-y-2">
        <div class="flex items-center justify-between text-xs">
          <span class="text-[var(--text-muted)]">全书阅读与自测进度</span>
          <span class="font-mono font-semibold text-[var(--accent)]">
            {{ completedCount }} / {{ chapters.length }} 章 ({{ overallPercent }}%)
          </span>
        </div>
        <div class="h-1.5 rounded-full bg-[var(--bg-subtle)] overflow-hidden">
          <div class="h-full accent-bar transition-all duration-500" :style="{ width: `${overallPercent}%` }" />
        </div>
      </div>

      <!-- Series-level Review Workbench Bar -->
      <div class="pt-4 border-t border-[var(--border)] flex flex-wrap items-center justify-between gap-3">
        <span class="text-xs font-medium text-[var(--text-muted)]">整书脱离章节回顾</span>
        <div class="flex flex-wrap items-center gap-2">
          <button
            @click="openReview('flashcards')"
            class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-lg text-xs font-medium border border-[var(--border)] bg-[var(--bg)] text-[var(--text)] hover:border-[var(--border-strong)] transition cursor-pointer"
          >
            <Layers class="w-3.5 h-3.5 text-[var(--accent)]" />
            <span>本书闪卡速刷</span>
            <span v-if="totalFlashcards > 0" class="font-mono text-[11px] text-[var(--accent)]">({{ totalFlashcards }})</span>
          </button>
          <button
            @click="openReview('wrong')"
            class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-lg text-xs font-medium border border-[var(--border)] bg-[var(--bg)] text-[var(--text)] hover:border-[var(--border-strong)] transition cursor-pointer"
          >
            <RotateCcw class="w-3.5 h-3.5 text-[var(--danger)]" />
            <span>错题重练</span>
            <span v-if="wrongQuestionCount > 0" class="px-1.5 py-0.2 rounded-full font-mono text-[10px] bg-[var(--danger-soft)] text-[var(--danger)]">
              {{ wrongQuestionCount }}
            </span>
          </button>
          <button
            @click="openReview('random')"
            class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-lg text-xs font-medium border border-[var(--border)] bg-[var(--bg)] text-[var(--text)] hover:border-[var(--border-strong)] transition cursor-pointer"
          >
            <Shuffle class="w-3.5 h-3.5 text-[var(--success)]" />
            <span>随机抽测 5 题</span>
          </button>
        </div>
      </div>
    </section>

    <!-- Chapter Filter Bar -->
    <section class="flex flex-col sm:flex-row gap-3">
      <div class="relative flex-1">
        <Search class="w-4 h-4 text-[var(--text-muted)] absolute left-3.5 top-1/2 -translate-y-1/2" />
        <input
          v-model="query"
          type="text"
          placeholder="在目录中筛选章节（例如：RAG、MCP、Temporal、Handoff...）"
          class="w-full pl-10 pr-4 py-2 rounded-lg text-sm bg-[var(--surface-solid)] border border-[var(--border)] focus:border-[var(--border-strong)] focus:outline-none"
        />
      </div>
      <div class="inline-flex rounded-lg p-1 bg-[var(--bg-subtle)] border border-[var(--border)] self-start">
        <button
          v-for="tab in [
            { id: 'all', label: '全部' },
            { id: 'todo', label: '待读' },
            { id: 'done', label: '已完成' }
          ]"
          :key="tab.id"
          @click="statusFilter = tab.id as any"
          class="px-3 py-1 rounded-md text-xs font-medium transition cursor-pointer"
          :class="
            statusFilter === tab.id
              ? 'bg-[var(--surface-solid)] text-[var(--text)] shadow-xs'
              : 'text-[var(--text-muted)] hover:text-[var(--text)]'
          "
        >
          {{ tab.label }}
        </button>
      </div>
    </section>

    <!-- Editorial Table of Contents -->
    <div v-if="groupedChapters.length === 0" class="editorial-card rounded-xl p-10 text-center text-sm text-[var(--text-muted)]">
      没有找到匹配的章节。
    </div>

    <div v-else class="space-y-9">
      <section v-for="group in groupedChapters" :key="group.name" class="space-y-3">
        <div class="flex items-baseline justify-between pb-2 border-b border-[var(--text)]/20">
          <h2 class="font-serif-editorial text-base sm:text-lg font-bold tracking-tight">
            {{ group.name }}
          </h2>
          <span class="font-mono text-xs text-[var(--text-muted)]">{{ group.items.length }} 篇</span>
        </div>

        <div class="divide-y divide-[var(--border)] border-b border-[var(--border)]">
          <article
            v-for="ch in group.items"
            :key="ch.slug"
            @click="router.push(`/note/${ch.slug}`)"
            class="py-3.5 px-2 sm:px-3 -mx-2 sm:-mx-3 rounded-lg hover:bg-[var(--surface-solid)] transition cursor-pointer flex items-start justify-between gap-4 group"
          >
            <div class="flex items-start gap-3.5 min-w-0">
              <span class="font-mono text-xs font-semibold text-[var(--accent)] pt-0.5 shrink-0 w-10">
                {{ String(ch.order || 0).padStart(2, '0') }}
              </span>
              <div class="space-y-1 min-w-0">
                <h3 class="font-serif-editorial text-sm sm:text-base font-bold leading-snug group-hover:text-[var(--accent)] transition">
                  {{ ch.title }}
                </h3>
                <p class="text-xs text-[var(--text-muted)] leading-relaxed line-clamp-2">
                  {{ ch.tl_dr }}
                </p>
              </div>
            </div>

            <div class="flex items-center gap-3 shrink-0 pt-0.5 text-xs text-[var(--text-muted)]">
              <span class="hidden sm:inline-flex items-center gap-1 font-mono text-[11px]">
                <Clock class="w-3 h-3" /> {{ ch.reading_minutes }}m
              </span>
              <span
                class="inline-flex items-center gap-1 font-mono text-[11px]"
                :class="getChapterStatus(ch).done ? 'text-[var(--success)]' : ''"
              >
                <CheckCircle2 v-if="getChapterStatus(ch).done" class="w-3.5 h-3.5" />
                <Circle v-else class="w-3.5 h-3.5 opacity-50" />
                <span>{{ getChapterStatus(ch).answered }}/{{ getChapterStatus(ch).total }}</span>
              </span>
              <ArrowRight class="w-3.5 h-3.5 opacity-0 group-hover:opacity-100 text-[var(--accent)] transition" />
            </div>
          </article>
        </div>
      </section>
    </div>

    <SeriesReviewModal
      :open="reviewOpen"
      :series-title="series.title"
      :chapters="chapters"
      :initial-mode="reviewMode"
      @close="reviewOpen = false"
      @updated="progressTick++"
    />
  </div>
</template>
