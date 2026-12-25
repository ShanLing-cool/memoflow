<script setup lang="ts">
import { onMounted } from 'vue'
import { AlertTriangle } from 'lucide-vue-next'
import { useMemoStore } from '@/stores/useMemoStore'
import AppHeader from '@/components/AppHeader.vue'
import ToastBar from '@/components/ToastBar.vue'
import MemoEditModal from '@/components/MemoEditModal.vue'
import TransitionLogModal from '@/components/TransitionLogModal.vue'
import StreamView from '@/views/StreamView.vue'
import BoardView from '@/views/BoardView.vue'
import TimelineView from '@/views/TimelineView.vue'
import SettingsView from '@/views/SettingsView.vue'

const store = useMemoStore()

onMounted(() => {
  store.init()
})
</script>

<template>
  <div class="min-h-screen bg-[var(--background)] text-[var(--foreground)] flex flex-col">
    <AppHeader />

    <!-- Hotkey Conflict Banner -->
    <div
      v-if="store.hotkeyWarning.value"
      class="bg-[var(--warning)]/15 border-b border-[var(--warning)]/40 px-4 py-2 text-xs flex flex-wrap items-center justify-between gap-2"
    >
      <div class="flex items-center gap-2 text-[var(--foreground)]">
        <AlertTriangle :size="14" class="text-[var(--warning)] shrink-0" />
        <span>{{ store.hotkeyWarning.value }}</span>
      </div>
      <div class="flex items-center gap-3">
        <button
          @click="store.activeView.value = 'settings'"
          class="text-[var(--link)] font-medium hover:underline cursor-pointer"
        >
          去修改快捷键
        </button>
        <button
          @click="store.hotkeyWarning.value = ''"
          class="text-[var(--muted-foreground)] hover:text-[var(--foreground)] cursor-pointer"
        >
          知道了
        </button>
      </div>
    </div>

    <div class="max-w-7xl w-full mx-auto p-4 sm:p-5 flex-1">
      <div v-if="store.loading.value" class="py-20 text-center text-xs text-[var(--muted-foreground)]">
        正在加载本地数据...
      </div>
      <template v-else>
        <StreamView v-if="store.activeView.value === 'stream'" />
        <BoardView v-else-if="store.activeView.value === 'board'" />
        <TimelineView v-else-if="store.activeView.value === 'timeline'" />
        <SettingsView v-else />
      </template>
    </div>

    <MemoEditModal />
    <TransitionLogModal />
    <ToastBar />
  </div>
</template>
