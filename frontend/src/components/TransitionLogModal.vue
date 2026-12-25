<script setup lang="ts">
import { X, History } from 'lucide-vue-next'
import { useMemoStore } from '@/stores/useMemoStore'

const store = useMemoStore()
</script>

<template>
  <div
    v-if="store.historyMemo.value"
    class="fixed inset-0 z-40 bg-black/45 flex items-center justify-center p-4"
    @click.self="store.historyMemo.value = null"
  >
    <div class="bg-[var(--card)] border border-[var(--border)] rounded-2xl w-full max-w-lg p-5 space-y-4 shadow-2xl max-h-[85vh] overflow-y-auto">
      <div class="flex items-center justify-between">
        <div class="flex items-center gap-2">
          <History :size="16" class="text-[var(--primary)]" />
          <h3 class="text-sm font-semibold">状态流转日志</h3>
        </div>
        <button
          @click="store.historyMemo.value = null"
          class="p-1 rounded-lg hover:bg-[var(--content)] text-[var(--muted-foreground)] cursor-pointer"
        >
          <X :size="16" />
        </button>
      </div>

      <div class="p-3 rounded-xl bg-[var(--content)] border border-[var(--card-border)] text-xs leading-relaxed">
        {{ store.historyMemo.value.memo_content || '（仅包含子任务）' }}
      </div>

      <div v-if="(store.historyMemo.value.transitions || []).length" class="relative border-l-2 border-[var(--border)] pl-4 space-y-3">
        <div
          v-for="(log, idx) in (store.historyMemo.value.transitions || [])"
          :key="idx"
          class="relative text-xs"
        >
          <span class="absolute -left-[22px] top-1 w-2.5 h-2.5 rounded-full bg-[var(--primary)] border-2 border-[var(--card)]"></span>
          <div class="text-[var(--muted-foreground)] font-mono">{{ log.transition_time }}</div>
          <div class="mt-0.5">
            <span>{{ log.from_label }}</span>
            <span class="mx-1.5 text-[var(--muted-foreground)]">→</span>
            <strong class="text-[var(--foreground)]">{{ log.to_label }}</strong>
          </div>
        </div>
      </div>
      <div v-else class="text-xs text-[var(--muted-foreground)] py-4 text-center">暂无流转记录</div>
    </div>
  </div>
</template>
