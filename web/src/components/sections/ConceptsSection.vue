<script setup lang="ts">
import { ref, computed, watch } from 'vue'
import { Layers, ChevronDown, Lightbulb, ChevronsUpDown, ExternalLink } from 'lucide-vue-next'
import type { ConceptsPayload } from '@/types/note'

const props = defineProps<{
  payload: ConceptsPayload
  navLabel: string
}>()

// Expand all concept cards by default; collapse only when needed
const openSet = ref<Set<number>>(new Set(props.payload.items.map((_, i) => i)))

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
</script>

<template>
  <div class="glass-card rounded-2xl p-5 sm:p-6 space-y-4">
    <div class="flex items-center justify-between gap-2">
      <div class="flex items-center gap-2">
        <Layers class="w-4 h-4 text-[var(--accent)]" />
        <h2 class="text-base sm:text-lg font-semibold">{{ navLabel }}</h2>
        <span class="text-xs text-[var(--text-muted)]">({{ payload.items.length }} 张卡片)</span>
      </div>
      <button
        @click="toggleAll"
        class="inline-flex items-center gap-1 px-2.5 py-1.5 rounded-lg text-xs border border-[var(--border)] hover:border-[var(--border-strong)] transition cursor-pointer"
      >
        <ChevronsUpDown class="w-3.5 h-3.5" />
        <span>{{ allOpen ? '全部收起' : '全部展开' }}</span>
      </button>
    </div>

    <div class="space-y-3">
      <div
        v-for="(item, idx) in payload.items"
        :key="idx"
        class="rounded-xl border border-[var(--border)] bg-[var(--bg-subtle)] overflow-hidden transition-colors"
        :class="{ 'border-[var(--border-strong)]': openSet.has(idx) }"
      >
        <button
          @click="toggle(idx)"
          class="w-full px-4 py-3.5 flex items-center justify-between gap-3 text-left cursor-pointer hover:bg-[var(--accent-soft)]/40 transition"
        >
          <div class="min-w-0">
            <div class="font-semibold text-sm sm:text-base flex items-center gap-2">
              <span class="text-xs font-mono px-1.5 py-0.5 rounded bg-[var(--accent-soft)] text-[var(--accent)]">
                0{{ idx + 1 }}
              </span>
              <span class="truncate">{{ item.title }}</span>
            </div>
            <p v-if="!openSet.has(idx)" class="text-xs text-[var(--text-muted)] mt-1 truncate">
              {{ item.summary }}
            </p>
          </div>
          <ChevronDown
            class="w-4 h-4 text-[var(--text-muted)] shrink-0 transition-transform duration-200"
            :class="{ 'rotate-180 text-[var(--accent)]': openSet.has(idx) }"
          />
        </button>

        <div v-if="openSet.has(idx)" class="px-4 pb-4 pt-1 space-y-3 border-t border-[var(--border)] text-sm">
          <p class="leading-relaxed text-[var(--text)] pt-2">{{ item.summary }}</p>

          <ul v-if="item.points?.length" class="space-y-1.5 pl-4 list-disc text-[var(--text-muted)]">
            <li v-for="(pt, pIdx) in item.points" :key="pIdx" class="leading-relaxed">
              <span class="text-[var(--text)]">{{ pt }}</span>
            </li>
          </ul>

          <pre
            v-if="item.code"
            class="overflow-x-auto p-3.5 rounded-xl bg-[var(--surface-solid)] border border-[var(--border)] text-xs font-mono leading-relaxed text-[var(--text)] whitespace-pre"
          ><code>{{ item.code }}</code></pre>

          <div v-if="item.table && item.table.headers?.length" class="overflow-x-auto pt-1">
            <table class="w-full text-left text-xs sm:text-sm border-collapse rounded-lg overflow-hidden">
              <thead>
                <tr class="border-b border-[var(--border)] bg-[var(--surface-solid)]">
                  <th
                    v-for="(h, hIdx) in item.table.headers"
                    :key="hIdx"
                    class="py-2 px-3 font-semibold text-[var(--text-muted)]"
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
                    class="py-2 px-3"
                    :class="cIdx === 0 ? 'font-medium text-[var(--text)]' : 'text-[var(--text-muted)]'"
                  >
                    {{ cell }}
                  </td>
                </tr>
              </tbody>
            </table>
          </div>

          <div v-if="item.links?.length" class="space-y-1.5 pt-1">
            <a
              v-for="(lk, lIdx) in item.links"
              :key="lIdx"
              :href="lk.url"
              target="_blank"
              rel="noopener noreferrer"
              class="flex items-start justify-between gap-3 p-2.5 rounded-lg bg-[var(--surface-solid)] border border-[var(--border)] hover:border-[var(--border-strong)] transition text-xs"
            >
              <div class="min-w-0 space-y-0.5">
                <div class="font-medium text-[var(--accent)] truncate">{{ lk.label }}</div>
                <div v-if="lk.note" class="text-[var(--text-muted)] leading-relaxed">{{ lk.note }}</div>
              </div>
              <ExternalLink class="w-3.5 h-3.5 text-[var(--text-muted)] shrink-0 mt-0.5" />
            </a>
          </div>

          <div
            v-if="item.tip"
            class="flex items-start gap-2 p-3 rounded-lg bg-[var(--accent-soft)] text-xs leading-relaxed"
          >
            <Lightbulb class="w-4 h-4 text-[var(--accent)] shrink-0 mt-0.5" />
            <span>{{ item.tip }}</span>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>
