<script setup lang="ts">
import { ref, onMounted, watch } from 'vue'
import mermaid from 'mermaid'
import { Maximize2, Minimize2, Copy, Check, GitBranch } from 'lucide-vue-next'
import { isDark } from '@/utils/storage'
import type { DiagramPayload } from '@/types/note'

const props = defineProps<{
  payload: DiagramPayload
  navLabel: string
  sectionId: string
}>()

const svgHtml = ref('')
const renderErr = ref('')
const copied = ref(false)
const fullscreen = ref(false)
let renderSeq = 0

async function renderDiagram() {
  renderErr.value = ''
  try {
    mermaid.initialize({
      startOnLoad: false,
      theme: isDark.value ? 'dark' : 'default',
      securityLevel: 'loose',
      fontFamily: 'inherit'
    })
    const id = `mmd-${props.sectionId}-${++renderSeq}`
    const { svg } = await mermaid.render(id, props.payload.code)
    svgHtml.value = svg
  } catch (e: any) {
    renderErr.value = e?.message || '流程图渲染失败'
  }
}

async function copyCode() {
  await navigator.clipboard?.writeText(props.payload.code)
  copied.value = true
  setTimeout(() => (copied.value = false), 1800)
}

onMounted(renderDiagram)
watch([() => props.payload.code, isDark], renderDiagram)
</script>

<template>
  <div class="glass-card rounded-2xl p-5 sm:p-6 space-y-4">
    <div class="flex flex-wrap items-center justify-between gap-2">
      <div class="flex items-center gap-2">
        <GitBranch class="w-4 h-4 text-[var(--accent)]" />
        <h2 class="text-base sm:text-lg font-semibold">{{ navLabel }}</h2>
        <span v-if="payload.caption" class="text-xs text-[var(--text-muted)] hidden sm:inline">
          · {{ payload.caption }}
        </span>
      </div>
      <div class="flex items-center gap-1.5">
        <button
          @click="copyCode"
          class="inline-flex items-center gap-1 px-2.5 py-1.5 rounded-lg text-xs border border-[var(--border)] hover:border-[var(--border-strong)] transition cursor-pointer"
        >
          <Check v-if="copied" class="w-3.5 h-3.5 text-[var(--success)]" />
          <Copy v-else class="w-3.5 h-3.5" />
          <span>{{ copied ? '已复制' : '源码' }}</span>
        </button>
        <button
          @click="fullscreen = true"
          class="inline-flex items-center gap-1 px-2.5 py-1.5 rounded-lg text-xs border border-[var(--border)] hover:border-[var(--border-strong)] transition cursor-pointer"
        >
          <Maximize2 class="w-3.5 h-3.5" />
          <span>放大</span>
        </button>
      </div>
    </div>

    <p v-if="payload.caption" class="text-xs text-[var(--text-muted)] sm:hidden">
      {{ payload.caption }}
    </p>

    <div
      v-if="renderErr"
      class="p-4 rounded-xl bg-[var(--danger-soft)] text-[var(--danger)] text-xs font-mono"
    >
      {{ renderErr }}
    </div>
    <div
      v-else
      class="w-full overflow-x-auto rounded-xl bg-[var(--bg-subtle)] border border-[var(--border)] p-4 flex justify-center [&>svg]:max-w-full [&>svg]:h-auto"
      v-html="svgHtml"
    />

    <!-- Fullscreen Modal -->
    <Teleport to="body">
      <div
        v-if="fullscreen"
        @click.self="fullscreen = false"
        class="fixed inset-0 z-50 bg-black/75 backdrop-blur-sm flex items-center justify-center p-4 sm:p-8"
      >
        <div class="w-full max-w-5xl max-h-[90vh] overflow-auto rounded-2xl bg-[var(--surface-solid)] border border-[var(--border)] p-5 space-y-4">
          <div class="flex items-center justify-between">
            <span class="font-semibold text-sm">{{ payload.caption || navLabel }}</span>
            <button
              @click="fullscreen = false"
              class="inline-flex items-center gap-1 px-3 py-1.5 rounded-lg text-xs border border-[var(--border)] hover:border-[var(--border-strong)] cursor-pointer"
            >
              <Minimize2 class="w-3.5 h-3.5" />
              关闭
            </button>
          </div>
          <div class="flex justify-center overflow-auto p-2 [&>svg]:max-w-none" v-html="svgHtml" />
        </div>
      </div>
    </Teleport>
  </div>
</template>
