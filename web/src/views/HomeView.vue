<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { Search, Clock, Globe, CheckCircle2, Circle, Sparkles, BookOpen, ArrowRight, FileText } from 'lucide-vue-next'
import { loadQuizProgress } from '@/utils/storage'
import type { NoteIndexItem, SeriesSummary } from '@/types/note'

const router = useRouter()
const seriesList = ref<SeriesSummary[]>([])
const items = ref<NoteIndexItem[]>([])
const loading = ref(true)
const error = ref('')

const searchQuery = ref('')
const selectedTag = ref('全部')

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

onMounted(async () => {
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
</script>

<template>
  <div class="max-w-6xl mx-auto px-4 sm:px-6 py-8 sm:py-10 space-y-9">
    <!-- Hero -->
    <section class="space-y-4">
      <div class="inline-flex items-center gap-1.5 px-3 py-1 rounded-full text-xs font-medium bg-[var(--accent-soft)] text-[var(--accent)]">
        <Sparkles class="w-3.5 h-3.5" />
        <span>书籍专题归类 · 按原书深度结构化精读 · 交互式掌握</span>
      </div>
      <h1 class="text-2xl sm:text-4xl font-bold tracking-tight">
        我的 <span class="gradient-text">交互式学习书架</span>
      </h1>

      <!-- Global Search -->
      <div class="relative max-w-2xl pt-1">
        <Search class="w-4 h-4 text-[var(--text-muted)] absolute left-3.5 top-1/2 -translate-y-1/2" />
        <input
          v-model="searchQuery"
          type="text"
          placeholder="全局搜索任意章节或笔记（如：RAG、MCP、Routing、反思...）"
          class="w-full pl-10 pr-4 py-2.5 rounded-xl text-sm bg-[var(--surface)] border border-[var(--border)] focus:border-[var(--border-strong)] focus:outline-none"
        />
      </div>

      <!-- Tag Pills -->
      <div class="flex flex-wrap gap-2">
        <button
          v-for="tag in allTags"
          :key="tag"
          @click="selectedTag = tag"
          class="px-3 py-1 rounded-full text-xs font-medium border transition cursor-pointer"
          :class="
            selectedTag === tag
              ? 'bg-[var(--accent-soft)] border-[var(--accent)] text-[var(--accent)]'
              : 'border-[var(--border)] text-[var(--text-muted)] hover:border-[var(--border-strong)]'
          "
        >
          {{ tag === '全部' ? '全部' : `#${tag}` }}
        </button>
      </div>
    </section>

    <div v-if="loading" class="text-sm text-[var(--text-muted)] py-12 text-center">正在加载书架...</div>
    <div v-else-if="error" class="p-4 rounded-xl bg-[var(--danger-soft)] text-[var(--danger)] text-sm">{{ error }}</div>

    <!-- Search Results Mode -->
    <section v-else-if="isSearching" class="space-y-4">
      <div class="text-xs text-[var(--text-muted)]">
        共找到 <span class="font-semibold text-[var(--text)]">{{ searchResults.length }}</span> 篇匹配内容
      </div>
      <div v-if="searchResults.length === 0" class="glass-card rounded-2xl p-10 text-center text-sm text-[var(--text-muted)]">
        未找到匹配内容，试试换个关键词。
      </div>
      <div v-else class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
        <article
          v-for="item in searchResults"
          :key="item.slug"
          @click="router.push(`/note/${item.slug}`)"
          class="glass-card glass-card-hover rounded-2xl p-5 cursor-pointer flex flex-col justify-between gap-3"
        >
          <div class="space-y-2">
            <div class="flex items-center justify-between gap-2 text-[11px]">
              <span v-if="item.series_title" class="px-2 py-0.5 rounded bg-[var(--accent-soft)] text-[var(--accent)] font-medium truncate">
                {{ item.series_title }} · Ch {{ item.order }}
              </span>
              <span v-else class="text-[var(--text-muted)]">单篇笔记</span>
              <span :class="getStatus(item).done ? 'text-[var(--success)]' : 'text-[var(--text-muted)]'">
                {{ getStatus(item).done ? '已完成' : `${getStatus(item).answered}/${getStatus(item).total}` }}
              </span>
            </div>
            <h3 class="text-base font-bold leading-snug">{{ item.title }}</h3>
            <p class="text-xs text-[var(--text-muted)] line-clamp-2">{{ item.tl_dr }}</p>
          </div>
          <div class="text-xs text-[var(--accent)] font-medium pt-2 border-t border-[var(--border)]">
            打开章节 →
          </div>
        </article>
      </div>
    </section>

    <!-- Default Bookshelf Mode -->
    <div v-else class="space-y-10">
      <!-- 1. Books / Series Section -->
      <section v-if="filteredSeries.length > 0" class="space-y-4">
        <div class="flex items-center gap-2">
          <BookOpen class="w-4 h-4 text-[var(--accent)]" />
          <h2 class="text-base sm:text-lg font-bold tracking-tight">书籍与专题合集</h2>
          <span class="text-xs text-[var(--text-muted)]">({{ filteredSeries.length }})</span>
        </div>

        <div class="grid grid-cols-1 lg:grid-cols-2 gap-5">
          <article
            v-for="book in filteredSeries"
            :key="book.slug"
            @click="router.push(`/series/${book.slug}`)"
            class="glass-card glass-card-hover rounded-2xl overflow-hidden cursor-pointer flex flex-col"
          >
            <div class="h-2 w-full gradient-bar" />
            <div class="p-6 flex-1 flex flex-col justify-between gap-5">
              <div class="space-y-3">
                <div class="flex items-center justify-between gap-2">
                  <div class="flex flex-wrap gap-1.5">
                    <span
                      v-for="tag in book.tags"
                      :key="tag"
                      class="px-2.5 py-0.5 rounded-md text-[11px] font-medium bg-[var(--accent-soft)] text-[var(--accent)]"
                    >
                      #{{ tag }}
                    </span>
                  </div>
                  <span class="text-xs font-mono font-semibold text-[var(--accent)] shrink-0">
                    共 {{ book.chapter_count }} 章
                  </span>
                </div>

                <h3 class="text-xl font-bold tracking-tight">{{ book.title }}</h3>
                <p v-if="book.subtitle" class="text-xs sm:text-sm text-[var(--text-muted)] leading-relaxed">
                  {{ book.subtitle }}
                </p>
              </div>

              <div class="space-y-3">
                <div class="space-y-1.5">
                  <div class="flex items-center justify-between text-xs">
                    <span class="text-[var(--text-muted)]">学习进度</span>
                    <span class="font-mono text-[var(--text)]">
                      {{ getSeriesProgress(book.slug).done }} / {{ book.chapter_count }} 章 ({{ getSeriesProgress(book.slug).pct }}%)
                    </span>
                  </div>
                  <div class="h-1.5 rounded-full bg-[var(--bg-subtle)] overflow-hidden">
                    <div
                      class="h-full gradient-bar transition-all duration-500"
                      :style="{ width: `${getSeriesProgress(book.slug).pct}%` }"
                    />
                  </div>
                </div>

                <div class="pt-3 border-t border-[var(--border)] flex items-center justify-between text-xs">
                  <span class="text-[var(--text-muted)] inline-flex items-center gap-3">
                    <span class="inline-flex items-center gap-1"><Globe class="w-3.5 h-3.5" /> {{ book.source_domain }}</span>
                    <span class="inline-flex items-center gap-1"><Clock class="w-3.5 h-3.5" /> 约 {{ book.total_minutes }} min</span>
                  </span>
                  <span class="inline-flex items-center gap-1 font-semibold text-[var(--accent)]">
                    进入目录 <ArrowRight class="w-3.5 h-3.5" />
                  </span>
                </div>
              </div>
            </div>
          </article>
        </div>
      </section>

      <!-- 2. Standalone Notes Section -->
      <section v-if="standaloneItems.length > 0" class="space-y-4">
        <div class="flex items-center gap-2">
          <FileText class="w-4 h-4 text-[var(--accent-2)]" />
          <h2 class="text-base sm:text-lg font-bold tracking-tight">单篇技术笔记</h2>
          <span class="text-xs text-[var(--text-muted)]">({{ standaloneItems.length }})</span>
        </div>

        <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-5">
          <article
            v-for="item in standaloneItems"
            :key="item.slug"
            @click="router.push(`/note/${item.slug}`)"
            class="glass-card glass-card-hover rounded-2xl overflow-hidden cursor-pointer flex flex-col"
          >
            <div class="h-1.5 w-full gradient-bar" />
            <div class="p-5 flex-1 flex flex-col justify-between gap-4">
              <div class="space-y-3">
                <div class="flex items-center justify-between gap-2">
                  <div class="flex flex-wrap gap-1.5">
                    <span
                      v-for="tag in item.tags"
                      :key="tag"
                      class="px-2 py-0.5 rounded-md text-[11px] font-medium bg-[var(--accent-soft)] text-[var(--accent)]"
                    >
                      #{{ tag }}
                    </span>
                  </div>
                  <span
                    class="inline-flex items-center gap-1 text-[11px] font-medium shrink-0"
                    :class="getStatus(item).done ? 'text-[var(--success)]' : 'text-[var(--text-muted)]'"
                  >
                    <CheckCircle2 v-if="getStatus(item).done" class="w-3.5 h-3.5" />
                    <Circle v-else class="w-3.5 h-3.5" />
                    {{ getStatus(item).done ? '已完成' : `${getStatus(item).answered}/${getStatus(item).total}` }}
                  </span>
                </div>
                <h3 class="text-base font-bold leading-snug line-clamp-2">{{ item.title }}</h3>
                <p class="text-xs sm:text-sm text-[var(--text-muted)] line-clamp-3">{{ item.tl_dr }}</p>
              </div>
              <div class="pt-3 border-t border-[var(--border)] flex items-center justify-between text-xs text-[var(--text-muted)]">
                <span class="truncate">{{ item.source_domain }}</span>
                <span>{{ item.reading_minutes }} min</span>
              </div>
            </div>
          </article>
        </div>
      </section>
    </div>
  </div>
</template>
