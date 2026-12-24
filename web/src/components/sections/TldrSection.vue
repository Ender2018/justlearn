<script setup lang="ts">
import { Zap, CheckCircle2 } from 'lucide-vue-next'
import type { TldrPayload } from '@/types/note'

defineProps<{
  payload: TldrPayload
  navLabel: string
}>()
</script>

<template>
  <div class="relative overflow-hidden rounded-2xl p-[1px] gradient-bar">
    <div class="rounded-[15px] bg-[var(--surface-solid)] p-5 sm:p-6 space-y-4">
      <div class="flex items-center gap-2 text-xs font-semibold uppercase tracking-wider text-[var(--accent)]">
        <Zap class="w-4 h-4" />
        <span>{{ navLabel }}</span>
      </div>

      <p class="text-base sm:text-lg font-semibold leading-relaxed">
        {{ payload.headline }}
      </p>

      <ul v-if="payload.takeaways?.length" class="grid grid-cols-1 sm:grid-cols-3 gap-3 pt-1">
        <li
          v-for="(item, idx) in payload.takeaways"
          :key="idx"
          class="flex items-start gap-2.5 p-3 rounded-xl bg-[var(--bg-subtle)] border border-[var(--border)] text-xs sm:text-sm leading-relaxed text-[var(--text-muted)]"
        >
          <CheckCircle2 class="w-4 h-4 text-[var(--accent-2)] shrink-0 mt-0.5" />
          <span class="text-[var(--text)]">{{ item }}</span>
        </li>
      </ul>
    </div>
  </div>
</template>
