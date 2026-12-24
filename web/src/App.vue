<script setup lang="ts">
import { Sun, Moon, Sparkles, BookOpen } from 'lucide-vue-next'
import { isDark, toggleTheme } from './utils/storage'
import { useRouter } from 'vue-router'

const router = useRouter()
</script>

<template>
  <div class="min-h-screen flex flex-col">
    <!-- Top Global Header -->
    <header class="sticky top-0 z-40 border-b border-[var(--border)] bg-[var(--surface)] backdrop-blur-xl">
      <div class="max-w-6xl mx-auto px-4 sm:px-6 h-14 flex items-center justify-between gap-4">
        <button
          @click="router.push('/')"
          class="flex items-center gap-2.5 cursor-pointer group text-left"
        >
          <div class="w-8 h-8 rounded-lg gradient-bar flex items-center justify-center text-white shadow-sm group-hover:scale-105 transition">
            <BookOpen class="w-4 h-4" />
          </div>
          <div>
            <span class="font-bold tracking-tight text-sm sm:text-base">JustLearn</span>
            <span class="hidden sm:inline-block ml-2 text-xs text-[var(--text-muted)]">交互式 AI 学习笔记</span>
          </div>
        </button>

        <div class="flex items-center gap-2">
          <!-- Phase 3 reserved entry -->
          <span
            title="Phase 3（VPS 动态版）将开放网页端直接粘贴 URL 实时生成"
            class="hidden md:inline-flex items-center gap-1.5 px-3 py-1.5 rounded-lg text-xs font-medium border border-dashed border-[var(--border)] text-[var(--text-muted)] select-none"
          >
            <Sparkles class="w-3.5 h-3.5 text-[var(--accent)]" />
            在线解析 · Phase 3
          </span>

          <button
            @click="toggleTheme"
            class="p-2 rounded-lg border border-[var(--border)] hover:border-[var(--border-strong)] transition cursor-pointer"
            :title="isDark ? '切换浅色模式' : '切换暗黑模式'"
          >
            <Sun v-if="isDark" class="w-4 h-4 text-amber-400" />
            <Moon v-else class="w-4 h-4 text-indigo-600" />
          </button>
        </div>
      </div>
    </header>

    <!-- Main Route Outlet -->
    <main class="flex-1">
      <router-view />
    </main>

    <!-- Footer -->
    <footer class="border-t border-[var(--border)] py-5 text-center text-xs text-[var(--text-muted)]">
      JustLearn · Go + Vue 3 模块化交互学习站
    </footer>
  </div>
</template>
