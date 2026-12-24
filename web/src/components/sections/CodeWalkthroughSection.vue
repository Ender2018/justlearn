<script setup lang="ts">
import { ref, computed } from 'vue'
import { Copy, Check, Eye, EyeOff, ChevronLeft, ChevronRight } from 'lucide-vue-next'
import type { CodeWalkthroughPayload } from '@/types/note'

const props = defineProps<{
  payload: CodeWalkthroughPayload
  navLabel: string
}>()

const activeTabIdx = ref(0)
const activeStepIdx = ref(0)
const showAllLines = ref(false)
const copied = ref(false)

const tabs = computed(() => props.payload.tabs || [])
const currentTab = computed(() => tabs.value[activeTabIdx.value] || tabs.value[0])
const currentSteps = computed(() => currentTab.value?.steps || [])
const currentStep = computed(() => currentSteps.value[activeStepIdx.value] || currentSteps.value[0])
const codeLines = computed(() => (currentTab.value?.code || '').split('\n'))

function selectTab(idx: number) {
  activeTabIdx.value = idx
  activeStepIdx.value = 0
  showAllLines.value = false
}

function selectStep(idx: number) {
  activeStepIdx.value = idx
  showAllLines.value = false
}

function prevStep() {
  if (!currentSteps.value.length) return
  showAllLines.value = false
  activeStepIdx.value = (activeStepIdx.value - 1 + currentSteps.value.length) % currentSteps.value.length
}

function nextStep() {
  if (!currentSteps.value.length) return
  showAllLines.value = false
  activeStepIdx.value = (activeStepIdx.value + 1) % currentSteps.value.length
}

function isHighlighted(lineNo: number): boolean {
  if (showAllLines.value || !currentStep.value) return false
  const [start, end] = currentStep.value.lines
  return lineNo >= start && lineNo <= end
}

function isDimmed(lineNo: number): boolean {
  if (showAllLines.value || !currentStep.value) return false
  return !isHighlighted(lineNo)
}

async function copyCode() {
  if (!currentTab.value) return
  await navigator.clipboard?.writeText(currentTab.value.code)
  copied.value = true
  setTimeout(() => (copied.value = false), 1600)
}
</script>

<template>
  <div v-if="currentTab" class="space-y-4">
    <div class="flex flex-wrap items-baseline justify-between gap-2 pb-2 border-b border-[var(--text)]/20">
      <h2 class="font-serif-editorial text-xl sm:text-2xl font-bold tracking-tight">{{ navLabel }}</h2>
      <div class="flex items-center gap-2">
        <button
          @click="showAllLines = !showAllLines"
          class="inline-flex items-center gap-1 px-2.5 py-1 rounded-md text-xs border border-[var(--border)] text-[var(--text-muted)] hover:text-[var(--text)] hover:border-[var(--border-strong)] transition cursor-pointer"
        >
          <Eye v-if="showAllLines" class="w-3.5 h-3.5" />
          <EyeOff v-else class="w-3.5 h-3.5" />
          <span>{{ showAllLines ? '恢复步骤高亮' : '显示全部代码' }}</span>
        </button>
        <button
          @click="copyCode"
          class="inline-flex items-center gap-1 px-2.5 py-1 rounded-md text-xs border border-[var(--border)] text-[var(--text-muted)] hover:text-[var(--text)] hover:border-[var(--border-strong)] transition cursor-pointer"
        >
          <Check v-if="copied" class="w-3.5 h-3.5 text-[var(--success)]" />
          <Copy v-else class="w-3.5 h-3.5" />
          <span>{{ copied ? '已复制' : '复制代码' }}</span>
        </button>
      </div>
    </div>

    <p v-if="payload.summary" class="text-sm text-[var(--text-muted)] leading-relaxed">
      {{ payload.summary }}
    </p>

    <div class="editorial-card rounded-xl p-4 sm:p-5 space-y-4">
      <!-- Framework / Language Tabs -->
      <div v-if="tabs.length > 1" class="flex flex-wrap items-center gap-2">
        <button
          v-for="(tab, idx) in tabs"
          :key="tab.id"
          @click="selectTab(idx)"
          class="px-3 py-1.5 rounded-lg text-xs font-semibold border transition cursor-pointer"
          :class="
            activeTabIdx === idx
              ? 'bg-[var(--accent)] border-[var(--accent)] text-white'
              : 'bg-[var(--bg)] border-[var(--border)] text-[var(--text-muted)] hover:text-[var(--text)] hover:border-[var(--border-strong)]'
          "
        >
          {{ tab.label }}
        </button>
      </div>

      <!-- Step Pills -->
      <div class="flex flex-wrap items-center justify-between gap-2">
        <div class="flex flex-wrap items-center gap-1.5">
          <button
            v-for="(step, idx) in currentSteps"
            :key="idx"
            @click="selectStep(idx)"
            class="px-2.5 py-1 rounded-md text-xs border transition cursor-pointer"
            :class="
              !showAllLines && activeStepIdx === idx
                ? 'border-[var(--success)] bg-[var(--success-soft)] text-[var(--success)] font-semibold'
                : 'border-[var(--border)] bg-[var(--surface-solid)] text-[var(--text-muted)] hover:text-[var(--text)]'
            "
          >
            {{ step.title }}
          </button>
        </div>

        <div v-if="currentSteps.length > 1" class="flex items-center gap-1 shrink-0">
          <button
            @click="prevStep"
            class="p-1 rounded border border-[var(--border)] text-[var(--text-muted)] hover:text-[var(--text)] hover:border-[var(--border-strong)] cursor-pointer"
            title="上一步"
          >
            <ChevronLeft class="w-3.5 h-3.5" />
          </button>
          <button
            @click="nextStep"
            class="p-1 rounded border border-[var(--border)] text-[var(--text-muted)] hover:text-[var(--text)] hover:border-[var(--border-strong)] cursor-pointer"
            title="下一步"
          >
            <ChevronRight class="w-3.5 h-3.5" />
          </button>
        </div>
      </div>

      <!-- Active Step Annotation -->
      <div
        v-if="currentStep && !showAllLines"
        class="px-3.5 py-2.5 rounded-r-lg border-l-3 border-[var(--success)] bg-[var(--success-soft)] text-xs sm:text-sm leading-relaxed"
      >
        <span class="font-semibold text-[var(--success)] mr-1">{{ currentStep.title }}：</span>
        <span class="text-[var(--text)]">{{ currentStep.note }}</span>
      </div>

      <!-- Line-Numbered Highlightable Code -->
      <div class="rounded-lg overflow-hidden border border-[#2e2c28] bg-[var(--code-bg)] text-[var(--code-text)]">
        <div class="px-3.5 py-1.5 bg-[var(--code-header)] border-b border-[#2e2c28] flex items-center justify-between text-[11px] font-mono text-[#a8a29e]">
          <span>{{ currentTab.label }}</span>
          <span v-if="currentTab.language">{{ currentTab.language }}</span>
        </div>
        <div class="py-2.5 overflow-x-auto font-mono text-xs leading-relaxed">
          <div
            v-for="(line, idx) in codeLines"
            :key="idx"
            class="flex px-3 transition-opacity duration-150"
            :class="[
              isHighlighted(idx + 1) ? 'bg-[var(--accent)]/20 border-l-2 border-[var(--accent)] pl-2.5' : '',
              isDimmed(idx + 1) ? 'opacity-35' : 'opacity-100'
            ]"
          >
            <span class="w-7 shrink-0 text-right pr-3 select-none text-[#78716c]">{{ idx + 1 }}</span>
            <span class="whitespace-pre">{{ line || ' ' }}</span>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>
