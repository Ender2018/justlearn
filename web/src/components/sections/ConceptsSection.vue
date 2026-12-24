<script setup lang="ts">
import { ref, computed, watch } from 'vue'
import { ChevronDown, Lightbulb, ChevronsUpDown, ExternalLink, Copy, Check } from 'lucide-vue-next'
import type { ConceptsPayload } from '@/types/note'

const props = defineProps<{
  payload: ConceptsPayload
  navLabel: string
}>()

// Expand all concept sections by default; collapse only when needed
const openSet = ref<Set<number>>(new Set(props.payload.items.map((_, i) => i)))
const copiedIdx = ref<number | null>(null)

watch(
  () => props.payload.items,
  (items) => {
    openSet.value = new Set(items.map((_, i) => i))
  }
)

const allOpen = computed(() => openSet.value.size === props.payload.items.length)

function toggle(idx: number) {
  const next = new Set(openSet.value)
  if (next.has(idx)) next.delete(idx)
  else next.add(idx)
  openSet.value = next
}

function toggleAll() {
  if (allOpen.value) {
    openSet.value = new Set()
  } else {
    openSet.value = new Set(props.payload.items.map((_, i) => i))
  }
}

async function copyCode(idx: number, code: string) {
  await navigator.clipboard?.writeText(code)
  copiedIdx.value = idx
  setTimeout(() => {
    if (copiedIdx.value === idx) copiedIdx.value = null
  }, 1600)
}
</script>

<template>
  <div class="space-y-6">
    <div class="flex items-baseline justify-between gap-2 pb-2 border-b border-[var(--text)]/20">
      <div class="flex items-baseline gap-2.5">
        <h2 class="font-serif-editorial text-xl sm:text-2xl font-bold tracking-tight">{{ navLabel }}</h2>
        <span class="font-mono text-xs text-[var(--text-muted)]">{{ payload.items.length }} SECTIONS</span>
      </div>
      <button
        @click="toggleAll"
        class="inline-flex items-center gap-1 px-2.5 py-1 rounded-md text-xs border border-[var(--border)] text-[var(--text-muted)] hover:text-[var(--text)] hover:border-[var(--border-strong)] transition cursor-pointer"
      >
        <ChevronsUpDown class="w-3.5 h-3.5" />
        <span>{{ allOpen ? '全部收起' : '全部展开' }}</span>
      </button>
    </div>

    <div class="divide-y divide-[var(--border)]">
      <div
        v-for="(item, idx) in payload.items"
        :key="idx"
        class="py-6 first:pt-2 space-y-4"
      >
        <button
          @click="toggle(idx)"
          class="w-full flex items-start justify-between gap-3 text-left cursor-pointer group"
        >
          <div class="min-w-0 space-y-1">
            <div class="flex items-baseline gap-2.5">
              <span class="font-mono text-xs font-semibold text-[var(--accent)] shrink-0">
                0{{ idx + 1 }}
              </span>
              <h3 class="font-serif-editorial text-lg sm:text-xl font-bold tracking-tight group-hover:text-[var(--accent)] transition">
                {{ item.title }}
              </h3>
            </div>
            <p v-if="!openSet.has(idx)" class="text-xs text-[var(--text-muted)] pl-7 line-clamp-1">
              {{ item.summary }}
            </p>
          </div>
          <ChevronDown
            class="w-4 h-4 text-[var(--text-muted)] shrink-0 mt-1.5 transition-transform duration-200"
            :class="{ 'rotate-180 text-[var(--accent)]': openSet.has(idx) }"
          />
        </button>

        <div v-if="openSet.has(idx)" class="pl-0 sm:pl-7 space-y-4 text-sm sm:text-[15px] leading-[1.75]">
          <p class="text-[var(--text)]">{{ item.summary }}</p>

          <ul v-if="item.points?.length" class="space-y-2 pl-5 list-disc marker:text-[var(--accent)]">
            <li v-for="(pt, pIdx) in item.points" :key="pIdx" class="text-[var(--text)] leading-relaxed">
              {{ pt }}
            </li>
          </ul>

          <!-- Editorial Dark-Ink Code Block -->
          <div
            v-if="item.code"
            class="rounded-lg overflow-hidden border border-[var(--border)]"
          >
            <div
              class="px-3.5 py-2 flex items-center justify-between text-[11px] font-mono"
              style="background-color: var(--code-header); color: #a8a29e"
            >
              <span>code snippet</span>
              <button
                @click="copyCode(idx, item.code!)"
                class="inline-flex items-center gap-1 hover:text-white transition cursor-pointer"
              >
                <Check v-if="copiedIdx === idx" class="w-3 h-3 text-emerald-400" />
                <Copy v-else class="w-3 h-3" />
                <span>{{ copiedIdx === idx ? '已复制' : '复制' }}</span>
              </button>
            </div>
            <pre
              class="overflow-x-auto p-4 text-xs font-mono leading-relaxed whitespace-pre m-0"
              style="background-color: var(--code-bg); color: var(--code-text)"
            ><code>{{ item.code }}</code></pre>
          </div>

          <!-- Clean Editorial Table -->
          <div
            v-if="item.table && item.table.headers?.length"
            class="overflow-x-auto rounded-lg border border-[var(--border)] bg-[var(--surface-solid)]"
          >
            <table class="w-full text-left text-xs sm:text-sm border-collapse">
              <thead>
                <tr class="border-b border-[var(--border)] bg-[var(--bg-subtle)]">
                  <th
                    v-for="(h, hIdx) in item.table.headers"
                    :key="hIdx"
                    class="py-2.5 px-3.5 font-semibold text-[var(--text)]"
                  >
                    {{ h }}
                  </th>
                </tr>
              </thead>
              <tbody class="divide-y divide-[var(--border)]">
                <tr v-for="(row, rIdx) in item.table.rows" :key="rIdx">
                  <td
                    v-for="(cell, cIdx) in row"
                    :key="cIdx"
                    class="py-2.5 px-3.5 align-top leading-relaxed"
                    :class="cIdx === 0 ? 'font-semibold text-[var(--text)]' : 'text-[var(--text-muted)]'"
                  >
                    {{ cell }}
                  </td>
                </tr>
              </tbody>
            </table>
          </div>

          <!-- Reference / Source Links -->
          <div v-if="item.links?.length" class="space-y-2 pt-1">
            <div class="font-mono text-[10px] uppercase tracking-[0.14em] text-[var(--text-muted)]">
              参考资料与源码
            </div>
            <div class="divide-y divide-[var(--border)] rounded-lg border border-[var(--border)] bg-[var(--surface-solid)] overflow-hidden">
              <a
                v-for="(lk, lIdx) in item.links"
                :key="lIdx"
                :href="lk.url"
                target="_blank"
                rel="noopener noreferrer"
                class="flex items-start justify-between gap-3 px-3.5 py-2.5 hover:bg-[var(--bg-subtle)]/70 transition text-xs"
              >
                <div class="min-w-0 space-y-0.5">
                  <div class="font-medium text-[var(--accent)] truncate">{{ lk.label }}</div>
                  <div v-if="lk.note" class="text-[var(--text-muted)] leading-relaxed">{{ lk.note }}</div>
                </div>
                <ExternalLink class="w-3.5 h-3.5 text-[var(--text-muted)] shrink-0 mt-0.5" />
              </a>
            </div>
          </div>

          <!-- Editorial Margin Tip -->
          <div
            v-if="item.tip"
            class="flex items-start gap-2.5 px-4 py-3 rounded-lg bg-[var(--accent-soft)] border-l-2 border-[var(--accent)] text-xs sm:text-sm leading-relaxed text-[var(--text)]"
          >
            <Lightbulb class="w-4 h-4 text-[var(--accent)] shrink-0 mt-0.5" />
            <span>{{ item.tip }}</span>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>
