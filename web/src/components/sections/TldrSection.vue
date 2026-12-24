<script setup lang="ts">
import type { TldrPayload } from '@/types/note'

defineProps<{
  payload: TldrPayload
  navLabel: string
}>()
</script>

<template>
  <div class="pl-5 sm:pl-6 border-l-2 border-[var(--accent)] space-y-4">
    <div class="font-mono text-[11px] font-semibold uppercase tracking-[0.16em] text-[var(--accent)]">
      {{ navLabel }}
    </div>

    <p class="font-serif-editorial text-lg sm:text-xl font-bold leading-relaxed text-[var(--text)]">
      {{ payload.headline }}
    </p>

    <ul v-if="payload.takeaways?.length" class="space-y-2.5 pt-1">
      <li
        v-for="(item, idx) in payload.takeaways"
        :key="idx"
        class="flex items-start gap-3 text-sm leading-relaxed text-[var(--text)]"
      >
        <span class="font-mono text-xs font-semibold text-[var(--accent)] pt-0.5 shrink-0">
          0{{ idx + 1 }}
        </span>
        <span>{{ item }}</span>
      </li>
    </ul>
  </div>
</template>
