<script setup lang="ts">
import { Sun, Moon } from 'lucide-vue-next'
import { isDark, toggleTheme } from './utils/storage'
import { useRouter } from 'vue-router'

const router = useRouter()
</script>

<template>
  <div class="min-h-screen flex flex-col">
    <!-- Editorial Masthead -->
    <header class="sticky top-0 z-40 border-b border-[var(--border)] bg-[var(--surface)] backdrop-blur-md">
      <div class="max-w-5xl mx-auto px-4 sm:px-6 h-14 flex items-center justify-between gap-4">
        <button
          @click="router.push('/')"
          class="flex items-baseline gap-2.5 cursor-pointer group text-left"
        >
          <span class="font-serif-editorial font-bold text-lg sm:text-xl tracking-tight text-[var(--text)]">
            JustLearn<span class="text-[var(--accent)]">.</span>
          </span>
          <span class="hidden sm:inline-block text-xs text-[var(--text-muted)] tracking-wide">
            个人技术精读馆
          </span>
        </button>

        <div class="flex items-center gap-3">
          <button
            @click="router.push('/')"
            class="text-xs font-medium text-[var(--text-muted)] hover:text-[var(--text)] transition cursor-pointer"
          >
            书架
          </button>
          <span class="text-[var(--border)]">|</span>
          <button
            @click="toggleTheme"
            class="inline-flex items-center gap-1.5 px-2.5 py-1.5 rounded-full text-xs border border-[var(--border)] text-[var(--text-muted)] hover:text-[var(--text)] hover:border-[var(--border-strong)] transition cursor-pointer"
            :title="isDark ? '切换纸感浅色' : '切换夜间深色'"
          >
            <Sun v-if="isDark" class="w-3.5 h-3.5 text-amber-400" />
            <Moon v-else class="w-3.5 h-3.5 text-[var(--accent)]" />
            <span class="hidden sm:inline">{{ isDark ? '纸感浅色' : '夜间模式' }}</span>
          </button>
        </div>
      </div>
    </header>

    <!-- Main Route Outlet -->
    <main class="flex-1">
      <router-view />
    </main>

    <!-- Restrained Editorial Footer -->
    <footer class="border-t border-[var(--border)] py-6 text-center text-xs text-[var(--text-muted)]">
      <span class="font-serif-editorial font-semibold text-[var(--text)]">JustLearn.</span>
      <span class="mx-2 opacity-40">·</span>
      <span>Go + Vue 3 精装交互式技术笔记</span>
    </footer>
  </div>
</template>
