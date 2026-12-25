<script setup lang="ts">
import { ref, watch } from 'vue'
import { X, Plus, Trash2 } from 'lucide-vue-next'
import { useMemoStore } from '@/stores/useMemoStore'
import type { Subtask } from '@/types/memo'

const store = useMemoStore()

const content = ref('')
const categoryId = ref('')
const todoFlag = ref(false)
const statusId = ref('')
const dueDate = ref('')
const subtasks = ref<Subtask[]>([])
const newSubtaskText = ref('')
const saving = ref(false)

watch(
  () => store.editingMemo.value,
  (memo) => {
    if (!memo) return
    content.value = memo.memo_content
    categoryId.value = memo.category_id
    todoFlag.value = memo.todo_flag
    statusId.value = memo.status_id || store.data.statuses[0]?.status_id || ''
    dueDate.value = memo.due_date || ''
    subtasks.value = (memo.subtasks || []).map((s) => ({ ...s }))
    newSubtaskText.value = ''
  },
  { immediate: true }
)

function addSubtask() {
  const txt = newSubtaskText.value.trim()
  if (!txt) return
  subtasks.value.push({
    subtask_id: `sub_${Date.now()}_${Math.random().toString(36).slice(2, 6)}`,
    subtask_text: txt,
    done_flag: false
  })
  newSubtaskText.value = ''
}

function removeSubtask(idx: number) {
  subtasks.value.splice(idx, 1)
}

async function handleSave() {
  const memo = store.editingMemo.value
  if (!memo) return
  if (!content.value.trim() && subtasks.value.length === 0) {
    store.showToast('请输入备忘内容或至少保留一条子任务', { tone: 'error' })
    return
  }
  saving.value = true
  try {
    await store.updateMemo({
      memo_id: memo.memo_id,
      memo_content: content.value,
      category_id: categoryId.value,
      todo_flag: todoFlag.value,
      status_id: todoFlag.value ? statusId.value : '',
      due_date: todoFlag.value ? dueDate.value : '',
      subtasks: subtasks.value.filter((s) => s.subtask_text.trim() !== '')
    })
  } finally {
    saving.value = false
  }
}
</script>

<template>
  <div
    v-if="store.editingMemo.value"
    class="fixed inset-0 z-40 bg-black/45 flex items-center justify-center p-4"
    @click.self="store.editingMemo.value = null"
  >
    <div class="bg-[var(--card)] border border-[var(--border)] rounded-2xl w-full max-w-xl p-5 space-y-4 shadow-2xl max-h-[90vh] overflow-y-auto">
      <div class="flex items-center justify-between">
        <h3 class="text-sm font-semibold">编辑记录</h3>
        <button
          @click="store.editingMemo.value = null"
          class="p-1 rounded-lg hover:bg-[var(--content)] text-[var(--muted-foreground)] cursor-pointer"
        >
          <X :size="16" />
        </button>
      </div>

      <textarea
        v-model="content"
        rows="4"
        placeholder="输入备忘或待办内容，支持 #标签"
        class="w-full bg-[var(--content)] border border-[var(--card-border)] rounded-xl p-3 text-sm text-[var(--foreground)] placeholder-[var(--placeholder)] focus:outline-none focus:border-[var(--primary)] resize-y"
      ></textarea>

      <div class="grid grid-cols-1 sm:grid-cols-2 gap-3 text-xs">
        <label class="space-y-1">
          <span class="text-[var(--muted-foreground)]">分类</span>
          <select
            v-model="categoryId"
            class="w-full bg-[var(--content)] border border-[var(--card-border)] rounded-lg px-2.5 py-2 text-xs text-[var(--foreground)]"
          >
            <option v-for="c in store.data.categories" :key="c.category_id" :value="c.category_id">
              {{ c.category_name }}
            </option>
          </select>
        </label>

        <div class="flex items-end">
          <label class="w-full inline-flex items-center gap-2 px-3 py-2 rounded-lg bg-[var(--content)] border border-[var(--card-border)] cursor-pointer select-none">
            <input type="checkbox" v-model="todoFlag" class="accent-[var(--primary)]" />
            <span>作为待办事项（启用状态流转与排期）</span>
          </label>
        </div>

        <label v-if="todoFlag" class="space-y-1">
          <span class="text-[var(--muted-foreground)]">当前状态</span>
          <select
            v-model="statusId"
            class="w-full bg-[var(--content)] border border-[var(--card-border)] rounded-lg px-2.5 py-2 text-xs text-[var(--foreground)]"
          >
            <option v-for="s in store.data.statuses" :key="s.status_id" :value="s.status_id">
              {{ s.status_label }}
            </option>
          </select>
        </label>

        <label v-if="todoFlag" class="space-y-1">
          <span class="text-[var(--muted-foreground)]">计划 / 截止日期</span>
          <input
            type="date"
            v-model="dueDate"
            class="w-full bg-[var(--content)] border border-[var(--card-border)] rounded-lg px-2.5 py-2 text-xs text-[var(--foreground)]"
          />
        </label>
      </div>

      <!-- Structured Subtasks -->
      <div class="space-y-2 border-t border-[var(--card-border)] pt-3">
        <div class="text-xs font-medium text-[var(--muted-foreground)]">子任务列表</div>
        <div v-if="subtasks.length" class="space-y-1.5">
          <div
            v-for="(sub, idx) in subtasks"
            :key="sub.subtask_id"
            class="flex items-center gap-2 bg-[var(--content)] border border-[var(--card-border)] rounded-lg px-2.5 py-1.5"
          >
            <input type="checkbox" v-model="sub.done_flag" class="accent-[var(--primary)]" />
            <input
              v-model="sub.subtask_text"
              class="flex-1 bg-transparent text-xs text-[var(--foreground)] focus:outline-none"
              :class="sub.done_flag ? 'line-through text-[var(--muted-foreground)]' : ''"
            />
            <button @click="removeSubtask(idx)" class="text-[var(--muted-foreground)] hover:text-[var(--error)] cursor-pointer">
              <Trash2 :size="13" />
            </button>
          </div>
        </div>
        <div class="flex items-center gap-2">
          <input
            v-model="newSubtaskText"
            @keydown.enter.prevent="addSubtask"
            placeholder="输入子步骤后回车添加…"
            class="flex-1 bg-[var(--content)] border border-[var(--card-border)] rounded-lg px-2.5 py-1.5 text-xs focus:outline-none focus:border-[var(--primary)]"
          />
          <button
            @click="addSubtask"
            type="button"
            class="inline-flex items-center gap-1 px-2.5 py-1.5 rounded-lg bg-[var(--content)] border border-[var(--card-border)] hover:border-[var(--primary)] text-xs cursor-pointer"
          >
            <Plus :size="13" /> 添加
          </button>
        </div>
      </div>

      <div class="flex items-center justify-end gap-2 pt-2 border-t border-[var(--card-border)]">
        <button
          @click="store.editingMemo.value = null"
          class="px-3.5 py-1.5 rounded-lg bg-[var(--content)] border border-[var(--card-border)] text-xs cursor-pointer"
        >
          取消
        </button>
        <button
          @click="handleSave"
          :disabled="saving"
          class="px-4 py-1.5 rounded-lg bg-[var(--primary)] text-[var(--primary-foreground)] text-xs font-medium hover:opacity-90 disabled:opacity-50 cursor-pointer"
        >
          {{ saving ? '保存中...' : '保存修改' }}
        </button>
      </div>
    </div>
  </div>
</template>
