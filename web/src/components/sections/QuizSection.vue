<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { CheckCircle2, XCircle, RotateCcw, Trophy } from 'lucide-vue-next'
import { loadQuizProgress, saveQuizProgress, clearQuizProgress } from '@/utils/storage'
import type { QuizPayload, QuizProgress } from '@/types/note'

const props = defineProps<{
  payload: QuizPayload
  navLabel: string
  slug: string
}>()

const emit = defineEmits<{
  (e: 'progress', value: QuizProgress): void
}>()

const answered = ref<Record<string, number>>({})

const totalCount = computed(() => props.payload.questions.length)
const answeredCount = computed(() => Object.keys(answered.value).length)
const correctCount = computed(() =>
  props.payload.questions.reduce((acc, q) => {
    return acc + (answered.value[q.id] === q.answer_index ? 1 : 0)
  }, 0)
)
const isFinished = computed(() => totalCount.value > 0 && answeredCount.value === totalCount.value)

function emitAndSave() {
  const progress: QuizProgress = {
    answered: { ...answered.value },
    correctCount: correctCount.value,
    totalCount: totalCount.value
  }
  saveQuizProgress(props.slug, progress)
  emit('progress', progress)
}

function selectOption(qId: string, oIdx: number) {
  answered.value = { ...answered.value, [qId]: oIdx }
  emitAndSave()
}

function resetQuiz() {
  answered.value = {}
  clearQuizProgress(props.slug)
  emit('progress', { answered: {}, correctCount: 0, totalCount: totalCount.value })
}

onMounted(() => {
  const saved = loadQuizProgress(props.slug)
  if (saved?.answered) {
    answered.value = saved.answered
  }
  emit('progress', {
    answered: { ...answered.value },
    correctCount: correctCount.value,
    totalCount: totalCount.value
  })
})
</script>

<template>
  <div class="space-y-5">
    <div class="flex flex-wrap items-baseline justify-between gap-2 pb-2 border-b border-[var(--text)]/20">
      <div class="flex items-baseline gap-2.5">
        <h2 class="font-serif-editorial text-xl sm:text-2xl font-bold tracking-tight">{{ navLabel }}</h2>
        <span class="font-mono text-xs text-[var(--accent)] font-semibold">
          {{ answeredCount }} / {{ totalCount }}
        </span>
      </div>
      <button
        v-if="answeredCount > 0"
        @click="resetQuiz"
        class="inline-flex items-center gap-1 px-2.5 py-1 rounded-md text-xs border border-[var(--border)] text-[var(--text-muted)] hover:text-[var(--text)] hover:border-[var(--border-strong)] transition cursor-pointer"
      >
        <RotateCcw class="w-3.5 h-3.5" />
        重置
      </button>
    </div>

    <div class="space-y-5">
      <div
        v-for="(q, qIdx) in payload.questions"
        :key="q.id"
        class="editorial-card rounded-xl p-5 space-y-3.5"
      >
        <div class="font-serif-editorial font-bold text-sm sm:text-base leading-snug">
          <span class="font-mono text-xs text-[var(--accent)] mr-2">Q{{ qIdx + 1 }}</span>
          {{ q.question }}
        </div>

        <div class="space-y-2">
          <button
            v-for="(opt, oIdx) in q.options"
            :key="oIdx"
            @click="selectOption(q.id, oIdx)"
            class="w-full text-left px-3.5 py-2.5 rounded-lg text-xs sm:text-sm border transition flex items-center justify-between gap-2 cursor-pointer"
            :class="[
              answered[q.id] === undefined
                ? 'border-[var(--border)] bg-[var(--bg)] hover:border-[var(--border-strong)]'
                : oIdx === q.answer_index
                  ? 'border-[var(--success)] bg-[var(--success-soft)] font-medium'
                  : answered[q.id] === oIdx
                    ? 'border-[var(--danger)] bg-[var(--danger-soft)]'
                    : 'border-[var(--border)] opacity-55'
            ]"
          >
            <span>{{ opt }}</span>
            <CheckCircle2
              v-if="answered[q.id] !== undefined && oIdx === q.answer_index"
              class="w-4 h-4 text-[var(--success)] shrink-0"
            />
            <XCircle
              v-else-if="answered[q.id] === oIdx && oIdx !== q.answer_index"
              class="w-4 h-4 text-[var(--danger)] shrink-0"
            />
          </button>
        </div>

        <div
          v-if="answered[q.id] !== undefined"
          class="text-xs sm:text-sm px-3.5 py-2.5 rounded-lg bg-[var(--bg-subtle)] leading-relaxed"
        >
          <span
            class="font-semibold mr-1"
            :class="answered[q.id] === q.answer_index ? 'text-[var(--success)]' : 'text-[var(--danger)]'"
          >
            {{ answered[q.id] === q.answer_index ? '回答正确：' : '解析参考：' }}
          </span>
          <span class="text-[var(--text-muted)]">{{ q.explanation }}</span>
        </div>
      </div>
    </div>

    <!-- Completion Banner -->
    <div
      v-if="isFinished"
      class="flex items-center gap-3 p-4 rounded-xl bg-[var(--success-soft)] border border-[var(--success)]/30"
    >
      <Trophy class="w-5 h-5 text-[var(--success)] shrink-0" />
      <div class="text-sm">
        <span class="font-serif-editorial font-bold">本章自测完成</span>
        <span class="text-[var(--text-muted)] ml-2 font-mono text-xs">答对 {{ correctCount }} / {{ totalCount }} 题</span>
      </div>
    </div>
  </div>
</template>
