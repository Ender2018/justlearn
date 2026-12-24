<script setup lang="ts">
import { ref, computed, watch } from 'vue'
import { useRouter } from 'vue-router'
import { ArrowLeft, Copy, Check, ExternalLink, Sparkles, ChevronLeft, ChevronRight } from 'lucide-vue-next'
import { resolveSectionComponent } from '@/components/sections/registry'
import { exportNoteToMarkdown } from '@/utils/markdown'
import type { Note, NoteIndexItem, QuizProgress } from '@/types/note'

const props = defineProps<{ slug: string }>()
const router = useRouter()

const note = ref<Note | null>(null)
const allItems = ref<NoteIndexItem[]>([])
const loading = ref(true)
const error = ref('')
const activeSectionId = ref('')
const copiedMd = ref(false)
const quizProgress = ref<QuizProgress>({ answered: {}, correctCount: 0, totalCount: 0 })

const progressPercent = computed(() => {
  if (!quizProgress.value.totalCount) return 0
  const answered = Object.keys(quizProgress.value.answered).length
  return Math.round((answered / quizProgress.value.totalCount) * 100)
})

const peerItems = computed(() => {
  if (!note.value) return []
  if (note.value.series) {
    return allItems.value
      .filter((i) => i.series === note.value!.series)
      .sort((a, b) => (a.order || 0) - (b.order || 0))
  }
  return allItems.value.filter((i) => !i.series)
})
const currentIdx = computed(() => peerItems.value.findIndex((i) => i.slug === props.slug))
const prevNote = computed(() => (currentIdx.value > 0 ? peerItems.value[currentIdx.value - 1] : null))
const nextNote = computed(() =>
  currentIdx.value >= 0 && currentIdx.value < peerItems.value.length - 1 ? peerItems.value[currentIdx.value + 1] : null
)

async function loadData() {
  loading.value = true
  error.value = ''
  try {
    const [noteRes, idxRes] = await Promise.all([
      fetch(`./data/notes/${props.slug}/note.json`),
      fetch('./data/index.json')
    ])
    if (!noteRes.ok) throw new Error(`找不到笔记 ${props.slug}`)
    note.value = (await noteRes.json()) as Note
    activeSectionId.value = note.value.sections[0]?.id || ''
    if (idxRes.ok) {
      const idxData = await idxRes.json()
      allItems.value = idxData.items || []
    }
  } catch (e: any) {
    error.value = e?.message || '加载失败'
  } finally {
    loading.value = false
  }
}

function scrollToSection(id: string) {
  activeSectionId.value = id
  document.getElementById(id)?.scrollIntoView({ behavior: 'smooth', block: 'start' })
}

async function copyMarkdown() {
  if (!note.value) return
  await navigator.clipboard?.writeText(exportNoteToMarkdown(note.value))
  copiedMd.value = true
  setTimeout(() => (copiedMd.value = false), 1800)
}

watch(() => props.slug, loadData, { immediate: true })
</script>

<template>
  <div v-if="loading" class="max-w-5xl mx-auto px-4 py-16 text-center text-sm text-[var(--text-muted)]">
    正在加载交互笔记...
  </div>

  <div v-else-if="error || !note" class="max-w-3xl mx-auto px-4 py-12 space-y-4">
    <div class="p-4 rounded-xl bg-[var(--danger-soft)] text-[var(--danger)] text-sm">{{ error }}</div>
    <button
      @click="router.push('/')"
      class="inline-flex items-center gap-1.5 text-sm text-[var(--accent)] cursor-pointer"
    >
      <ArrowLeft class="w-4 h-4" /> 返回目录
    </button>
  </div>

  <div v-else class="pb-12">
    <!-- Sticky Note Action Bar -->
    <div class="sticky top-14 z-30 border-b border-[var(--border)] bg-[var(--surface)] backdrop-blur-xl">
      <div class="max-w-6xl mx-auto px-4 sm:px-6 h-12 flex items-center justify-between gap-3">
        <div class="flex items-center gap-2 min-w-0">
          <button
            @click="router.push('/')"
            class="inline-flex items-center gap-1 text-xs font-medium text-[var(--text-muted)] hover:text-[var(--text)] cursor-pointer shrink-0"
          >
            <ArrowLeft class="w-3.5 h-3.5" />
            书架
          </button>
          <template v-if="note.series">
            <span class="text-[var(--border)]">/</span>
            <button
              @click="router.push(`/series/${note.series}`)"
              class="text-xs font-medium text-[var(--accent)] hover:underline cursor-pointer truncate max-w-[140px] sm:max-w-[200px]"
            >
              {{ note.series_title || note.series }}
            </button>
          </template>
          <span class="text-[var(--border)]">/</span>
          <span class="text-xs sm:text-sm font-semibold truncate">{{ note.title }}</span>
        </div>

        <div class="flex items-center gap-2 shrink-0">
          <div v-if="quizProgress.totalCount > 0" class="hidden md:flex items-center gap-2 mr-1">
            <div class="w-20 h-1.5 rounded-full bg-[var(--bg-subtle)] overflow-hidden">
              <div class="h-full gradient-bar transition-all duration-300" :style="{ width: `${progressPercent}%` }" />
            </div>
            <span class="text-[11px] font-mono text-[var(--text-muted)]">{{ progressPercent }}%</span>
          </div>

          <button
            @click="copyMarkdown"
            class="inline-flex items-center gap-1 px-2.5 py-1 rounded-lg text-xs border border-[var(--border)] hover:border-[var(--border-strong)] transition cursor-pointer"
          >
            <Check v-if="copiedMd" class="w-3.5 h-3.5 text-[var(--success)]" />
            <Copy v-else class="w-3.5 h-3.5" />
            <span class="hidden sm:inline">{{ copiedMd ? '已复制 MD' : '复制 MD' }}</span>
          </button>

          <a
            :href="note.source_url"
            target="_blank"
            rel="noopener noreferrer"
            class="inline-flex items-center gap-1 px-2.5 py-1 rounded-lg text-xs border border-[var(--border)] hover:border-[var(--border-strong)] transition"
          >
            <ExternalLink class="w-3.5 h-3.5" />
            <span class="hidden sm:inline">原文</span>
          </a>

          <span
            title="Phase 3 将支持右侧对话抽屉，针对当前模块实时微调内容"
            class="hidden lg:inline-flex items-center gap-1 px-2.5 py-1 rounded-lg text-xs border border-dashed border-[var(--border)] text-[var(--text-muted)] select-none"
          >
            <Sparkles class="w-3.5 h-3.5 text-[var(--accent)]" />
            AI 微调 · P3
          </span>
        </div>
      </div>
    </div>

    <!-- Mobile Horizontal Section Nav -->
    <div class="lg:hidden sticky top-[104px] z-20 border-b border-[var(--border)] bg-[var(--surface)] backdrop-blur-md">
      <div class="flex gap-2 overflow-x-auto whitespace-nowrap px-4 py-2">
        <button
          v-for="(sec, idx) in note.sections"
          :key="sec.id"
          @click="scrollToSection(sec.id)"
          class="px-3 py-1 rounded-full text-xs font-medium border transition cursor-pointer"
          :class="
            activeSectionId === sec.id
              ? 'bg-[var(--accent)] border-[var(--accent)] text-white'
              : 'border-[var(--border)] text-[var(--text-muted)]'
          "
        >
          0{{ idx + 1 }} {{ sec.nav_label }}
        </button>
      </div>
    </div>

    <!-- Main 2-Column Layout -->
    <div class="max-w-6xl mx-auto px-4 sm:px-6 pt-6 sm:pt-8 grid grid-cols-1 lg:grid-cols-[210px_minmax(0,1fr)] gap-6 lg:gap-8">
      <!-- Left Section Directory (Desktop) -->
      <aside class="hidden lg:block">
        <div class="sticky top-32 space-y-4">
          <div class="text-xs font-semibold uppercase tracking-wider text-[var(--text-muted)] px-2">
            模块导航
          </div>
          <nav class="space-y-1">
            <button
              v-for="(sec, idx) in note.sections"
              :key="sec.id"
              @click="scrollToSection(sec.id)"
              class="w-full flex items-center gap-2.5 px-3 py-2 rounded-xl text-xs font-medium text-left transition cursor-pointer"
              :class="
                activeSectionId === sec.id
                  ? 'bg-[var(--accent-soft)] text-[var(--accent)]'
                  : 'text-[var(--text-muted)] hover:text-[var(--text)] hover:bg-[var(--surface)]'
              "
            >
              <span class="font-mono text-[11px] opacity-75">0{{ idx + 1 }}</span>
              <span class="truncate">{{ sec.nav_label }}</span>
            </button>
          </nav>

          <div class="pt-3 border-t border-[var(--border)] px-2 space-y-1.5 text-xs text-[var(--text-muted)]">
            <div class="flex flex-wrap gap-1.5">
              <span
                v-for="tag in note.tags"
                :key="tag"
                class="px-2 py-0.5 rounded bg-[var(--surface)] border border-[var(--border)] text-[11px]"
              >
                #{{ tag }}
              </span>
            </div>
            <div class="pt-1">预计阅读：{{ note.reading_minutes }} 分钟</div>
            <div v-if="quizProgress.totalCount > 0">
              测验进度：{{ Object.keys(quizProgress.answered).length }} / {{ quizProgress.totalCount }}
            </div>
          </div>
        </div>
      </aside>

      <!-- Right Modular Content Area -->
      <div class="space-y-6 min-w-0">
        <!-- Title Header -->
        <div class="space-y-2">
          <h1 class="text-2xl sm:text-3xl font-bold tracking-tight">{{ note.title }}</h1>
          <div class="flex flex-wrap items-center gap-2 text-xs text-[var(--text-muted)]">
            <span>来源：{{ note.source_domain }}</span>
            <span>·</span>
            <span>收录于 {{ note.created_at }}</span>
          </div>
        </div>

        <!-- Dynamic Pluggable Sections -->
        <section
          v-for="sec in note.sections"
          :key="sec.id"
          :id="sec.id"
          class="scroll-mt-32"
        >
          <component
            v-if="resolveSectionComponent(sec.type)"
            :is="resolveSectionComponent(sec.type)"
            :payload="sec.payload"
            :nav-label="sec.nav_label"
            :section-id="sec.id"
            :slug="note.slug"
            @progress="(p: QuizProgress) => (quizProgress = p)"
          />
        </section>

        <!-- Prev / Next Navigation -->
        <div
          v-if="prevNote || nextNote"
          class="pt-4 border-t border-[var(--border)] grid grid-cols-1 sm:grid-cols-2 gap-3"
        >
          <button
            v-if="prevNote"
            @click="router.push(`/note/${prevNote.slug}`)"
            class="glass-card glass-card-hover p-4 rounded-xl text-left flex items-center gap-3 cursor-pointer"
          >
            <ChevronLeft class="w-4 h-4 text-[var(--accent)] shrink-0" />
            <div class="min-w-0">
              <div class="text-[11px] text-[var(--text-muted)]">上一篇</div>
              <div class="text-sm font-medium truncate">{{ prevNote.title }}</div>
            </div>
          </button>
          <div v-else class="hidden sm:block" />

          <button
            v-if="nextNote"
            @click="router.push(`/note/${nextNote.slug}`)"
            class="glass-card glass-card-hover p-4 rounded-xl text-right flex items-center justify-end gap-3 cursor-pointer"
          >
            <div class="min-w-0">
              <div class="text-[11px] text-[var(--text-muted)]">下一篇</div>
              <div class="text-sm font-medium truncate">{{ nextNote.title }}</div>
            </div>
            <ChevronRight class="w-4 h-4 text-[var(--accent)] shrink-0" />
          </button>
        </div>
      </div>
    </div>
  </div>
</template>
