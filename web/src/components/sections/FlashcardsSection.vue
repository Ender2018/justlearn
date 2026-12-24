<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { ChevronLeft, ChevronRight, RotateCcw, CheckCircle2, Bookmark, Shuffle } from 'lucide-vue-next'
import { loadFlashcardProgress, saveFlashcardStatus, clearFlashcardProgress } from '@/utils/storage'
import type { FlashcardsPayload, FlashcardStatus } from '@/types/note'

const props = defineProps<{
  payload: FlashcardsPayload
  navLabel: string
  slug: string
}>()

const order = ref<number[]>([])
const currentPos = ref(0)
const flipped = ref(false)
const statuses = ref<Record<string, FlashcardStatus>>({})

const cards = computed(() => props.payload.cards || [])
const totalCount = computed(() => cards.value.length)
const currentCard = computed(() => {
  if (!totalCount.value) return null
  const idx = order.value[currentPos.value] ?? 0
  return cards.value[idx] ?? cards.value[0]
})

const masteredCount = computed(
  () => cards.value.filter((c) => statuses.value[c.id] === 'mastered').length
)
const reviewCount = computed(
  () => cards.value.filter((c) => statuses.value[c.id] === 'review').length
)
const masteryPercent = computed(() =>
  totalCount.value ? Math.round((masteredCount.value / totalCount.value) * 100) : 0
)

function initOrder() {
  order.value = cards.value.map((_, i) => i)
  currentPos.value = 0
  flipped.value = false
}

function flipCard() {
  flipped.value = !flipped.value
}

function prevCard() {
  if (!totalCount.value) return
  flipped.value = false
  currentPos.value = (currentPos.value - 1 + totalCount.value) % totalCount.value
}

function nextCard() {
  if (!totalCount.value) return
  flipped.value = false
  currentPos.value = (currentPos.value + 1) % totalCount.value
}

function shuffleCards() {
  const arr = [...order.value]
  for (let i = arr.length - 1; i > 0; i--) {
    const j = Math.floor(Math.random() * (i + 1))
    ;[arr[i], arr[j]] = [arr[j], arr[i]]
  }
  order.value = arr
  currentPos.value = 0
  flipped.value = false
}

function markStatus(status: FlashcardStatus) {
  if (!currentCard.value) return
  const id = currentCard.value.id
  statuses.value = { ...statuses.value, [id]: status }
  saveFlashcardStatus(props.slug, id, status)
  if (currentPos.value < totalCount.value - 1) {
    setTimeout(() => {
      flipped.value = false
      currentPos.value += 1
    }, 220)
  }
}

function resetProgress() {
  statuses.value = {}
  clearFlashcardProgress(props.slug)
  flipped.value = false
}

onMounted(() => {
  initOrder()
  statuses.value = loadFlashcardProgress(props.slug)
})
</script>

<template>
  <div v-if="currentCard" class="space-y-4">
    <div class="flex flex-wrap items-baseline justify-between gap-2 pb-2 border-b border-[var(--text)]/20">
      <div class="flex items-baseline gap-2.5">
        <h2 class="font-serif-editorial text-xl sm:text-2xl font-bold tracking-tight">{{ navLabel }}</h2>
        <span class="font-mono text-xs text-[var(--accent)] font-semibold">
          {{ currentPos + 1 }} / {{ totalCount }}
        </span>
      </div>
      <div class="flex items-center gap-2">
        <span class="font-mono text-xs text-[var(--text-muted)]">
          已掌握 {{ masteredCount }}<template v-if="reviewCount > 0"> · 待巩固 {{ reviewCount }}</template>
        </span>
        <button
          @click="shuffleCards"
          class="inline-flex items-center gap-1 px-2.5 py-1 rounded-md text-xs border border-[var(--border)] text-[var(--text-muted)] hover:text-[var(--text)] hover:border-[var(--border-strong)] transition cursor-pointer"
          title="随机打乱顺序"
        >
          <Shuffle class="w-3.5 h-3.5" />
          <span class="hidden sm:inline">随机</span>
        </button>
        <button
          v-if="masteredCount > 0 || reviewCount > 0"
          @click="resetProgress"
          class="inline-flex items-center gap-1 px-2.5 py-1 rounded-md text-xs border border-[var(--border)] text-[var(--text-muted)] hover:text-[var(--text)] hover:border-[var(--border-strong)] transition cursor-pointer"
        >
          <RotateCcw class="w-3.5 h-3.5" />
          重置
        </button>
      </div>
    </div>

    <!-- Mastery hairline -->
    <div class="h-1 rounded-full bg-[var(--bg-subtle)] overflow-hidden">
      <div
        class="h-full bg-[var(--success)] transition-all duration-300"
        :style="{ width: `${masteryPercent}%` }"
      />
    </div>

    <!-- Flip Card -->
    <div
      @click="flipCard"
      class="editorial-card rounded-xl p-6 sm:p-7 min-h-[210px] flex flex-col justify-between cursor-pointer select-none transition"
      :class="
        flipped
          ? 'border-[var(--success)] bg-[var(--surface-solid)]'
          : 'hover:border-[var(--border-strong)]'
      "
    >
      <div class="space-y-3">
        <div class="flex items-center justify-between gap-2">
          <span
            class="inline-flex items-center px-2 py-0.5 rounded text-[11px] font-semibold"
            :class="
              flipped
                ? 'bg-[var(--success-soft)] text-[var(--success)]'
                : 'bg-[var(--accent-soft)] text-[var(--accent)]'
            "
          >
            {{ flipped ? '参考解析' : currentCard.tag || '核心考点' }}
          </span>
          <span
            v-if="statuses[currentCard.id]"
            class="font-mono text-[11px]"
            :class="statuses[currentCard.id] === 'mastered' ? 'text-[var(--success)]' : 'text-[var(--warn)]'"
          >
            {{ statuses[currentCard.id] === 'mastered' ? '已掌握' : '待巩固' }}
          </span>
        </div>

        <div
          v-if="!flipped"
          class="font-serif-editorial text-base sm:text-lg font-bold leading-relaxed pt-1"
        >
          {{ currentCard.front }}
        </div>
        <div
          v-else
          class="text-sm sm:text-base text-[var(--text)] leading-relaxed pt-1"
        >
          {{ currentCard.back }}
        </div>
      </div>

      <div class="pt-5 flex items-center justify-between text-xs text-[var(--text-muted)]">
        <span class="font-mono text-[11px]">{{ flipped ? '点击翻回问题 ↺' : '先自己回忆，点击翻面核对 ↻' }}</span>
        <span class="font-mono text-[11px]">CARD {{ String(currentPos + 1).padStart(2, '0') }}</span>
      </div>
    </div>

    <!-- Controls -->
    <div class="flex flex-wrap items-center justify-between gap-3">
      <div class="flex items-center gap-2">
        <button
          @click="prevCard"
          class="inline-flex items-center gap-1 px-3 py-1.5 rounded-lg text-xs font-medium border border-[var(--border)] bg-[var(--surface-solid)] text-[var(--text-muted)] hover:text-[var(--text)] hover:border-[var(--border-strong)] transition cursor-pointer"
        >
          <ChevronLeft class="w-3.5 h-3.5" />
          上一张
        </button>
        <button
          @click="nextCard"
          class="inline-flex items-center gap-1 px-3 py-1.5 rounded-lg text-xs font-medium border border-[var(--border)] bg-[var(--surface-solid)] text-[var(--text-muted)] hover:text-[var(--text)] hover:border-[var(--border-strong)] transition cursor-pointer"
        >
          下一张
          <ChevronRight class="w-3.5 h-3.5" />
        </button>
      </div>

      <div class="flex items-center gap-2">
        <button
          @click="markStatus('review')"
          class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-lg text-xs font-medium border transition cursor-pointer"
          :class="
            statuses[currentCard.id] === 'review'
              ? 'border-[var(--warn)] bg-[var(--warn-soft)] text-[var(--warn)]'
              : 'border-[var(--border)] bg-[var(--surface-solid)] text-[var(--text-muted)] hover:border-[var(--warn)] hover:text-[var(--warn)]'
          "
        >
          <Bookmark class="w-3.5 h-3.5" />
          待巩固
        </button>
        <button
          @click="markStatus('mastered')"
          class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-lg text-xs font-medium border transition cursor-pointer"
          :class="
            statuses[currentCard.id] === 'mastered'
              ? 'border-[var(--success)] bg-[var(--success-soft)] text-[var(--success)]'
              : 'border-[var(--border)] bg-[var(--surface-solid)] text-[var(--text-muted)] hover:border-[var(--success)] hover:text-[var(--success)]'
          "
        >
          <CheckCircle2 class="w-3.5 h-3.5" />
          已掌握
        </button>
      </div>
    </div>
  </div>
</template>
