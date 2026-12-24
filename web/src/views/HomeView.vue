<script setup lang="ts">
import { ref, computed, onMounted, onBeforeUnmount } from 'vue'
import { useRouter } from 'vue-router'
import { Search, Clock, Globe, CheckCircle2, Circle, ArrowRight } from 'lucide-vue-next'
import { loadQuizProgress } from '@/utils/storage'
import type { NoteIndexItem, SeriesSummary } from '@/types/note'

const router = useRouter()
const seriesList = ref<SeriesSummary[]>([])
const items = ref<NoteIndexItem[]>([])
const loading = ref(true)
const error = ref('')

const searchQuery = ref('')
const selectedTag = ref('全部')
const searchInputRef = ref<HTMLInputElement | null>(null)

const allTags = computed(() => {
  const counts = new Map<string, number>()
  seriesList.value.forEach((s) =>
    s.tags?.forEach((t) => counts.set(t, (counts.get(t) || 0) + 1))
  )
  items.value
    .filter((n) => !n.series)
    .forEach((n) => n.tags?.forEach((t) => counts.set(t, (counts.get(t) || 0) + 1)))
  const ranked = Array.from(counts.entries())
    .sort((a, b) => b[1] - a[1] || a[0].localeCompare(b[0]))
    .slice(0, 6)
    .map(([tag]) => tag)
  return ['全部', ...ranked]
})

function getStatus(item: NoteIndexItem) {
  const prog = loadQuizProgress(item.slug)
  const answered = prog ? Object.keys(prog.answered || {}).length : 0
  const total = item.quiz_count || 0
  const done = total > 0 && answered >= total
  return { answered, total, done }
}

function getSeriesProgress(slug: string) {
  const chs = items.value.filter((i) => i.series === slug)
  const done = chs.filter((c) => getStatus(c).done).length
  const pct = chs.length ? Math.round((done / chs.length) * 100) : 0
  return { done, total: chs.length, pct }
}

function getBookCoverStyle(index: number) {
  const palettes = [
    { bg: '#1E293B', spine: '#C84B31', accentText: '#C84B31' },
    { bg: '#253D32', spine: '#D97706', accentText: '#2C6E49' },
    { bg: '#3B2820', spine: '#E07A5F', accentText: '#C84B31' },
    { bg: '#1F2937', spine: '#60A5FA', accentText: '#2563EB' }
  ]
  return palettes[index % palettes.length]
}

const isSearching = computed(() => searchQuery.value.trim().length > 0)

const filteredSeries = computed(() => {
  return seriesList.value.filter((s) => selectedTag.value === '全部' || s.tags?.includes(selectedTag.value))
})

const standaloneItems = computed(() => {
  return items.value.filter(
    (item) => !item.series && (selectedTag.value === '全部' || item.tags?.includes(selectedTag.value))
  )
})

const searchResults = computed(() => {
  const q = searchQuery.value.trim().toLowerCase()
  return items.value.filter((item) => {
    const matchTag = selectedTag.value === '全部' || item.tags?.includes(selectedTag.value)
    const matchQuery =
      item.title.toLowerCase().includes(q) ||
      item.tl_dr.toLowerCase().includes(q) ||
      (item.series_title || '').toLowerCase().includes(q) ||
      item.tags?.some((t) => t.toLowerCase().includes(q))
    return matchTag && matchQuery
  })
})

function handleKeydown(e: KeyboardEvent) {
  if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === 'k') {
    e.preventDefault()
    searchInputRef.value?.focus()
  }
}

onMounted(async () => {
  window.addEventListener('keydown', handleKeydown)
  try {
    const res = await fetch('./data/index.json')
    if (!res.ok) throw new Error(`HTTP ${res.status}`)
    const data = await res.json()
    seriesList.value = data.series || []
    items.value = data.items || []
  } catch (e: any) {
    error.value = `无法加载笔记目录：${e?.message || e}`
  } finally {
    loading.value = false
  }
})

onBeforeUnmount(() => {
  window.removeEventListener('keydown', handleKeydown)
})
</script>

<template>
  <div class="max-w-5xl mx-auto px-4 sm:px-6 py-10 sm:py-14 space-y-10">
    <!-- Editorial Hero -->
    <section class="space-y-6 pb-8 border-b border-[var(--border)]">
      <div class="space-y-3 max-w-2xl">
        <div class="font-mono text-[11px] uppercase tracking-[0.18em] text-[var(--accent)] font-semibold">
          Personal Technical Reading Room · {{ items.length }} Chapters
        </div>
        <h1 class="font-serif-editorial text-3xl sm:text-5xl font-bold tracking-tight leading-[1.15]">
          把厚重的技术书，读成清晰可查的精装笔记。
        </h1>
        <p class="text-sm sm:text-base text-[var(--text-muted)] leading-relaxed">
          按原书结构无损提炼架构图、核心代码、对比矩阵与随堂自测，远离信息过载，专注真正吃透每一章。
        </p>
      </div>

      <!-- Search + Core Tags -->
      <div class="space-y-4 pt-1">
        <div class="relative max-w-xl">
          <Search class="w-4 h-4 text-[var(--text-muted)] absolute left-3.5 top-1/2 -translate-y-1/2" />
          <input
            ref="searchInputRef"
            v-model="searchQuery"
            type="text"
            placeholder="搜索任意章节、架构概念或标签（如：MCP、Temporal、WASI、Routing...）"
            class="w-full pl-10 pr-14 py-2.5 rounded-lg text-sm bg-[var(--surface-solid)] border border-[var(--border)] focus:border-[var(--border-strong)] focus:outline-none transition"
          />
          <kbd class="hidden sm:inline-block absolute right-3 top-1/2 -translate-y-1/2 px-1.5 py-0.5 text-[10px] font-mono rounded border border-[var(--border)] text-[var(--text-muted)] bg-[var(--bg-subtle)]">
            ⌘K
          </kbd>
        </div>

        <div class="flex flex-wrap items-center gap-2">
          <button
            v-for="tag in allTags"
            :key="tag"
            @click="selectedTag = tag"
            class="px-3 py-1 rounded-full text-xs font-medium border transition cursor-pointer"
            :class="
              selectedTag === tag
                ? 'bg-[var(--text)] border-[var(--text)] text-[var(--bg)]'
                : 'border-[var(--border)] text-[var(--text-muted)] hover:border-[var(--text-muted)] hover:text-[var(--text)]'
            "
          >
            {{ tag === '全部' ? '全部' : tag }}
          </button>
        </div>
      </div>
    </section>

    <div v-if="loading" class="text-sm text-[var(--text-muted)] py-12 text-center">正在整理书架...</div>
    <div v-else-if="error" class="p-4 rounded-lg bg-[var(--danger-soft)] text-[var(--danger)] text-sm">{{ error }}</div>

    <!-- Search Results Mode -->
    <section v-else-if="isSearching" class="space-y-4">
      <div class="text-xs font-mono uppercase tracking-wider text-[var(--text-muted)]">
        Search Results · 共 {{ searchResults.length }} 篇匹配
      </div>
      <div v-if="searchResults.length === 0" class="editorial-card rounded-xl p-10 text-center text-sm text-[var(--text-muted)]">
        未找到匹配内容，试试换个关键词。
      </div>
      <div v-else class="divide-y divide-[var(--border)] border-y border-[var(--border)] bg-[var(--surface-solid)] rounded-xl overflow-hidden">
        <article
          v-for="item in searchResults"
          :key="item.slug"
          @click="router.push(`/note/${item.slug}`)"
          class="p-4 sm:p-5 hover:bg-[var(--bg-subtle)]/70 transition cursor-pointer flex items-start justify-between gap-4"
        >
          <div class="space-y-1 min-w-0">
            <div class="flex items-center gap-2 text-[11px] font-mono text-[var(--text-muted)]">
              <span v-if="item.series_title" class="text-[var(--accent)] font-semibold">
                {{ item.series_title }} · Ch {{ String(item.order || 0).padStart(2, '0') }}
              </span>
              <span v-else>单篇笔记</span>
              <span>·</span>
              <span>{{ item.reading_minutes }} min</span>
            </div>
            <h3 class="font-serif-editorial text-base sm:text-lg font-bold text-[var(--text)]">{{ item.title }}</h3>
            <p class="text-xs sm:text-sm text-[var(--text-muted)] line-clamp-2">{{ item.tl_dr }}</p>
          </div>
          <ArrowRight class="w-4 h-4 text-[var(--accent)] shrink-0 mt-1" />
        </article>
      </div>
    </section>

    <!-- Default Bookshelf Mode -->
    <div v-else class="space-y-12">
      <!-- Books / Series Section -->
      <section v-if="filteredSeries.length > 0" class="space-y-5">
        <div class="flex items-baseline justify-between">
          <h2 class="font-serif-editorial text-xl sm:text-2xl font-bold tracking-tight">精装书架</h2>
          <span class="font-mono text-xs text-[var(--text-muted)]">{{ filteredSeries.length }} VOLUMES</span>
        </div>

        <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
          <article
            v-for="(book, idx) in filteredSeries"
            :key="book.slug"
            @click="router.push(`/series/${book.slug}`)"
            class="editorial-card editorial-card-hover rounded-xl p-6 cursor-pointer flex flex-col justify-between gap-6"
          >
            <div class="flex gap-5">
              <!-- Hardcover Book Spine Visual -->
              <div
                class="w-20 h-28 rounded-r-md rounded-l-xs shrink-0 flex flex-col justify-between p-2.5 text-[#FAF9F6] shadow-md select-none"
                :style="{
                  backgroundColor: getBookCoverStyle(idx).bg,
                  borderLeft: `5px solid ${getBookCoverStyle(idx).spine}`
                }"
              >
                <span class="font-mono text-[9px] tracking-widest opacity-70">VOL.0{{ idx + 1 }}</span>
                <span class="font-serif-editorial text-[11px] font-bold leading-snug line-clamp-3">
                  {{ book.title }}
                </span>
              </div>

              <div class="space-y-2 min-w-0">
                <div class="font-mono text-[11px] tracking-wider font-semibold" :style="{ color: getBookCoverStyle(idx).accentText }">
                  {{ book.chapter_count }} CHAPTERS · {{ book.total_minutes }} MIN
                </div>
                <h3 class="font-serif-editorial text-lg sm:text-xl font-bold leading-snug tracking-tight">
                  {{ book.title }}
                </h3>
                <p v-if="book.subtitle" class="text-xs text-[var(--text-muted)] leading-relaxed line-clamp-2">
                  {{ book.subtitle }}
                </p>
              </div>
            </div>

            <div class="space-y-3">
              <!-- Tags -->
              <div class="flex flex-wrap gap-1.5">
                <span
                  v-for="tag in book.tags"
                  :key="tag"
                  class="px-2 py-0.5 rounded text-[11px] bg-[var(--bg-subtle)] text-[var(--text-muted)]"
                >
                  {{ tag }}
                </span>
              </div>

              <!-- Progress + CTA -->
              <div class="pt-3 border-t border-[var(--border)] space-y-2">
                <div class="h-1 rounded-full bg-[var(--bg-subtle)] overflow-hidden">
                  <div
                    class="h-full transition-all duration-500"
                    :style="{
                      width: `${getSeriesProgress(book.slug).pct}%`,
                      backgroundColor: getBookCoverStyle(idx).spine
                    }"
                  />
                </div>
                <div class="flex items-center justify-between text-xs">
                  <span class="text-[var(--text-muted)] inline-flex items-center gap-2">
                    <span class="inline-flex items-center gap-1"><Globe class="w-3 h-3" /> {{ book.source_domain }}</span>
                    <span>·</span>
                    <span>已掌握 {{ getSeriesProgress(book.slug).done }}/{{ book.chapter_count }}</span>
                  </span>
                  <span class="inline-flex items-center gap-1 font-semibold text-[var(--accent)]">
                    翻开目录 <ArrowRight class="w-3.5 h-3.5" />
                  </span>
                </div>
              </div>
            </div>
          </article>
        </div>
      </section>

      <!-- Standalone Notes Section -->
      <section v-if="standaloneItems.length > 0" class="space-y-4">
        <div class="flex items-baseline justify-between">
          <h2 class="font-serif-editorial text-xl font-bold tracking-tight">单篇精读</h2>
          <span class="font-mono text-xs text-[var(--text-muted)]">{{ standaloneItems.length }} NOTES</span>
        </div>

        <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-5">
          <article
            v-for="item in standaloneItems"
            :key="item.slug"
            @click="router.push(`/note/${item.slug}`)"
            class="editorial-card editorial-card-hover rounded-xl p-5 cursor-pointer flex flex-col justify-between gap-4"
          >
            <div class="space-y-2.5">
              <div class="flex items-center justify-between text-[11px] font-mono text-[var(--text-muted)]">
                <span>{{ item.source_domain }}</span>
                <span :class="getStatus(item).done ? 'text-[var(--success)]' : ''">
                  <CheckCircle2 v-if="getStatus(item).done" class="w-3.5 h-3.5 inline" />
                  <Circle v-else class="w-3.5 h-3.5 inline" />
                  {{ getStatus(item).done ? '已完成' : `${getStatus(item).answered}/${getStatus(item).total}` }}
                </span>
              </div>
              <h3 class="font-serif-editorial text-base font-bold leading-snug line-clamp-2">{{ item.title }}</h3>
              <p class="text-xs text-[var(--text-muted)] line-clamp-3 leading-relaxed">{{ item.tl_dr }}</p>
            </div>
            <div class="pt-3 border-t border-[var(--border)] flex items-center justify-between text-xs text-[var(--text-muted)]">
              <span class="inline-flex items-center gap-1"><Clock class="w-3 h-3" /> {{ item.reading_minutes }} min</span>
              <span class="text-[var(--accent)] font-medium">阅读 →</span>
            </div>
          </article>
        </div>
      </section>
    </div>
  </div>
</template>
