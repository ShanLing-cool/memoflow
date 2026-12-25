<script setup lang="ts">
import { Sun, Moon, Monitor, NotebookPen, Kanban, CalendarDays, SlidersHorizontal } from 'lucide-vue-next'
import { useMemoStore } from '@/stores/useMemoStore'
import type { MainView, ThemeMode } from '@/types/memo'

const store = useMemoStore()

const navItems: { id: MainView; label: string; icon: typeof NotebookPen }[] = [
  { id: 'stream', label: '备忘主视图', icon: NotebookPen },
  { id: 'board', label: '待办与流转', icon: Kanban },
  { id: 'timeline', label: '时间视图', icon: CalendarDays },
  { id: 'settings', label: '分类与设置', icon: SlidersHorizontal }
]

function cycleTheme() {
  const order: ThemeMode[] = ['light', 'dark', 'system']
  const cur = (store.settings.theme_mode as ThemeMode) || 'system'
  const next = order[(order.indexOf(cur) + 1) % order.length]
  store.updateTheme(next)
}

const themeTitleMap: Record<string, string> = {
  light: '当前：浅色主题（点击切换）',
  dark: '当前：深色主题（点击切换）',
  system: '当前：跟随系统主题（点击切换）'
}
</script>

<template>
  <header class="bg-[var(--card)] border-b border-[var(--border)] px-4 sm:px-5 py-2.5 flex flex-wrap items-center justify-between gap-3 sticky top-0 z-20">
    <div class="flex items-center gap-4 min-w-0">
      <div class="flex items-center gap-2 shrink-0 select-none">
        <span class="inline-flex items-center justify-center w-7 h-7 rounded-lg bg-[var(--primary)] text-[var(--primary-foreground)] font-bold text-sm">M</span>
        <span class="font-semibold text-sm tracking-tight">轻记 MemoFlow</span>
      </div>

      <nav class="flex items-center gap-1 overflow-x-auto whitespace-nowrap" aria-label="主导航">
        <button
          v-for="item in navItems"
          :key="item.id"
          @click="store.activeView.value = item.id"
          class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-lg text-xs font-medium transition cursor-pointer"
          :class="
            store.activeView.value === item.id
              ? 'bg-[var(--primary)] text-[var(--primary-foreground)]'
              : 'text-[var(--muted-foreground)] hover:bg-[var(--content)] hover:text-[var(--foreground)]'
          "
        >
          <component :is="item.icon" :size="14" />
          <span>{{ item.label }}</span>
        </button>
      </nav>
    </div>

    <div class="flex items-center gap-2 text-xs">
      <span
        v-if="store.settings.hotkey_enabled_flag && store.settings.hotkey"
        class="hidden md:inline-flex items-center gap-1 px-2 py-1 rounded-md bg-[var(--content)] border border-[var(--card-border)] text-[var(--muted-foreground)]"
        title="按全局快捷键可随时呼出或隐藏窗口"
      >
        快捷键 <kbd class="font-mono text-[var(--foreground)]">{{ store.settings.hotkey }}</kbd>
      </span>
      <button
        @click="cycleTheme"
        :title="themeTitleMap[store.settings.theme_mode] || '切换主题'"
        class="inline-flex items-center justify-center w-8 h-8 rounded-lg bg-[var(--content)] border border-[var(--card-border)] text-[var(--muted-foreground)] hover:text-[var(--foreground)] hover:border-[var(--primary)] cursor-pointer"
      >
        <Sun v-if="store.settings.theme_mode === 'light'" :size="15" />
        <Moon v-else-if="store.settings.theme_mode === 'dark'" :size="15" />
        <Monitor v-else :size="15" />
      </button>
    </div>
  </header>
</template>
