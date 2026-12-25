<script setup lang="ts">
import { useMemoStore } from '@/stores/useMemoStore'

const store = useMemoStore()
</script>

<template>
  <transition name="fade">
    <div
      v-if="store.toast.visible"
      class="fixed bottom-5 right-5 z-50 flex items-center gap-3 px-4 py-2.5 rounded-xl shadow-lg text-xs font-medium border"
      :class="
        store.toast.tone === 'error'
          ? 'bg-[var(--error)] text-white border-transparent'
          : 'bg-[var(--foreground)] text-[var(--background)] border-[var(--border)]'
      "
    >
      <span>{{ store.toast.message }}</span>
      <button
        v-if="store.toast.undoFn"
        @click="store.runUndo"
        class="underline font-semibold hover:opacity-80 cursor-pointer"
      >
        {{ store.toast.undoLabel || '撤销' }}
      </button>
    </div>
  </transition>
</template>
