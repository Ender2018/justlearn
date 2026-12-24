<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { ArrowLeft, BookOpen, ExternalLink, Clock, CheckCircle2, Circle, Play, Search } from 'lucide-vue-next'
import { loadQuizProgress } from '@/utils/storage'
import type { NoteIndexItem, SeriesSummary } from '@/types/note'

const props = defineProps<{ slug: string }>()
const router = useRouter()

const series = ref<SeriesSummary | null>(null)
const chapters = ref<NoteIndexItem[]>([])
const loading = ref(true)
const error = ref('')
const query = ref('')
const statusFilter = ref<'all' | 'todo' | 'done'>('all')

function getChapterStatus(item: NoteIndexItem) {
  const prog = loadQuizProgress(item.slug)
  const answered = prog ? Object.keys(prog.answered || {}).length : 0
  const total = item.quiz_count || 0
  const done = total > 0 && answered >= total
  return { answered, total, done }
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
    正在加载书籍目录...
  </div>

  <div v-else-if="error || !series" class="max-w-3xl mx-auto px-4 py-12 space-y-4">
    <div class="p-4 rounded-xl bg-[var(--danger-soft)] text-[var(--danger)] text-sm">{{ error }}</div>
    <button @click="router.push('/')" class="inline-flex items-center gap-1.5 text-sm text-[var(--accent)] cursor-pointer">
      <ArrowLeft class="w-4 h-4" /> 返回首页
    </button>
  </div>

  <div v-else class="max-w-6xl mx-auto px-4 sm:px-6 py-6 sm:py-8 space-y-8">
    <button
      @click="router.push('/')"
      class="inline-flex items-center gap-1.5 text-xs font-medium text-[var(--text-muted)] hover:text-[var(--text)] cursor-pointer"
    >
      <ArrowLeft class="w-3.5 h-3.5" /> 返回首页书架
    </button>

    <!-- Book Hero Card -->
    <section class="relative overflow-hidden rounded-2xl p-[1px] gradient-bar">
      <div class="rounded-[15px] bg-[var(--surface-solid)] p-6 sm:p-8 space-y-5">
        <div class="flex flex-col lg:flex-row lg:items-center justify-between gap-6">
          <div class="space-y-3 max-w-2xl">
            <div class="inline-flex items-center gap-2 text-xs font-semibold text-[var(--accent)]">
              <BookOpen class="w-4 h-4" />
              <span>书籍专题合集 · 共 {{ series.chapter_count }} 章</span>
            </div>
            <h1 class="text-2xl sm:text-3xl font-bold tracking-tight">{{ series.title }}</h1>
            <p v-if="series.subtitle" class="text-sm text-[var(--text-muted)] leading-relaxed">
              {{ series.subtitle }}
            </p>
            <div class="flex flex-wrap items-center gap-2 pt-1">
              <span
                v-for="tag in series.tags"
                :key="tag"
                class="px-2.5 py-0.5 rounded-full text-xs font-medium bg-[var(--accent-soft)] text-[var(--accent)]"
              >
                #{{ tag }}
              </span>
              <span class="text-xs text-[var(--text-muted)] ml-1">
                总计约 {{ series.total_minutes }} 分钟 · {{ series.total_quizzes }} 道自测题
              </span>
            </div>
          </div>

          <div class="flex flex-col sm:flex-row lg:flex-col gap-3 shrink-0 lg:min-w-[230px]">
            <button
              v-if="nextToLearn"
              @click="router.push(`/note/${nextToLearn.slug}`)"
              class="inline-flex items-center justify-center gap-2 px-5 py-3 rounded-xl text-sm font-semibold text-white gradient-bar shadow-md hover:opacity-95 transition cursor-pointer"
            >
              <Play class="w-4 h-4 fill-current" />
              <span>{{ completedCount > 0 ? `继续学习 · 第 ${nextToLearn.order} 章` : '开始第 1 章学习' }}</span>
            </button>
            <a
              v-if="series.source_url"
              :href="series.source_url"
              target="_blank"
              rel="noopener noreferrer"
              class="inline-flex items-center justify-center gap-1.5 px-4 py-2 rounded-xl text-xs font-medium border border-[var(--border)] hover:border-[var(--border-strong)] transition"
            >
              <ExternalLink class="w-3.5 h-3.5" />
              访问原书站点 ({{ series.source_domain }})
            </a>
          </div>
        </div>

        <!-- Overall Progress Bar -->
        <div class="pt-3 border-t border-[var(--border)] space-y-2">
          <div class="flex items-center justify-between text-xs">
            <span class="text-[var(--text-muted)]">整书学习进度</span>
            <span class="font-mono font-semibold text-[var(--accent)]">
              {{ completedCount }} / {{ chapters.length }} 章已完成 ({{ overallPercent }}%)
            </span>
          </div>
          <div class="h-2 rounded-full bg-[var(--bg-subtle)] overflow-hidden">
            <div class="h-full gradient-bar transition-all duration-500" :style="{ width: `${overallPercent}%` }" />
          </div>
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
          placeholder="在本书中筛选章节（例如：RAG、MCP、规划、反思...）"
          class="w-full pl-10 pr-4 py-2.5 rounded-xl text-sm bg-[var(--surface)] border border-[var(--border)] focus:border-[var(--border-strong)] focus:outline-none"
        />
      </div>
      <div class="inline-flex rounded-xl p-1 bg-[var(--surface)] border border-[var(--border)] self-start">
        <button
          v-for="tab in [
            { id: 'all', label: '全部章节' },
            { id: 'todo', label: '待学习' },
            { id: 'done', label: '已完成' }
          ]"
          :key="tab.id"
          @click="statusFilter = tab.id as any"
          class="px-3 py-1.5 rounded-lg text-xs font-medium transition cursor-pointer"
          :class="
            statusFilter === tab.id
              ? 'bg-[var(--accent)] text-white'
              : 'text-[var(--text-muted)] hover:text-[var(--text)]'
          "
        >
          {{ tab.label }}
        </button>
      </div>
    </section>

    <!-- Grouped Chapters -->
    <div v-if="groupedChapters.length === 0" class="glass-card rounded-2xl p-10 text-center text-sm text-[var(--text-muted)]">
      没有找到匹配的章节。
    </div>

    <div v-else class="space-y-8">
      <section v-for="group in groupedChapters" :key="group.name" class="space-y-3.5">
        <div class="flex items-center justify-between border-b border-[var(--border)] pb-2">
          <h2 class="text-sm sm:text-base font-bold tracking-tight flex items-center gap-2">
            <span class="w-1.5 h-4 rounded-full gradient-bar inline-block" />
            {{ group.name }}
          </h2>
          <span class="text-xs text-[var(--text-muted)]">{{ group.items.length }} 章</span>
        </div>

        <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
          <article
            v-for="ch in group.items"
            :key="ch.slug"
            @click="router.push(`/note/${ch.slug}`)"
            class="glass-card glass-card-hover rounded-2xl p-4 sm:p-5 cursor-pointer flex flex-col justify-between gap-3"
          >
            <div class="space-y-2.5">
              <div class="flex items-center justify-between gap-2">
                <span class="text-xs font-mono font-semibold px-2 py-0.5 rounded-md bg-[var(--accent-soft)] text-[var(--accent)]">
                  Ch {{ String(ch.order || 0).padStart(2, '0') }}
                </span>
                <span
                  class="inline-flex items-center gap-1 text-[11px] font-medium"
                  :class="getChapterStatus(ch).done ? 'text-[var(--success)]' : 'text-[var(--text-muted)]'"
                >
                  <CheckCircle2 v-if="getChapterStatus(ch).done" class="w-3.5 h-3.5" />
                  <Circle v-else class="w-3.5 h-3.5" />
                  {{ getChapterStatus(ch).done ? '已完成' : `${getChapterStatus(ch).answered}/${getChapterStatus(ch).total}` }}
                </span>
              </div>
              <h3 class="text-sm sm:text-base font-bold leading-snug">{{ ch.title }}</h3>
              <p class="text-xs text-[var(--text-muted)] leading-relaxed line-clamp-2">{{ ch.tl_dr }}</p>
            </div>

            <div class="pt-2.5 border-t border-[var(--border)] flex items-center justify-between text-[11px] text-[var(--text-muted)]">
              <span class="inline-flex items-center gap-1">
                <Clock class="w-3 h-3" /> {{ ch.reading_minutes }} min
              </span>
              <span class="text-[var(--accent)] font-medium">进入学习 →</span>
            </div>
          </article>
        </div>
      </section>
    </div>
  </div>
</template>
