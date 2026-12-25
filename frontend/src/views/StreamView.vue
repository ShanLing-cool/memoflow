<script setup lang="ts">
import { computed, nextTick, onMounted, ref, watch } from 'vue'
import {
  Inbox,
  CheckCircle2,
  FileText,
  Archive,
  Trash2,
  RotateCcw,
  Pencil,
  Search,
  Plus,
  X,
  Calendar,
  AlertCircle,
  History,
  ListPlus
} from 'lucide-vue-next'
import { useMemoStore } from '@/stores/useMemoStore'
import IconSvg from '@/components/IconSvg.vue'
import {
  buildHeatmap28,
  colorVar,
  extractTagStats,
  filterActiveMemos,
  isMemoOverdue,
  isStatusTerminal
} from '@/utils/memoHelpers'
import type { Memo } from '@/types/memo'
import { openExternalURL } from '@/api/bridge'

const store = useMemoStore()

type QuickFilter = 'all' | 'todo-only' | 'note-only' | 'archived' | 'trash'
const selectedFilter = ref<string>('all')
const selectedTag = ref<string>('')
const selectedDate = ref<string>('')
const searchQuery = ref('')
const confirmDeleteId = ref<string | null>(null)
const confirmEmptyTrash = ref(false)
const openStatusMenuId = ref<string | null>(null)

// Quick composer state
const composerRef = ref<HTMLTextAreaElement | null>(null)
const composerContent = ref('')
const composerCatId = ref('')
const composerTodo = ref(true)
const composerDue = ref('')
const showSubtaskInput = ref(false)
const composerSubtasks = ref<string[]>([])
const draftSubtask = ref('')
const submitting = ref(false)

watch(
  () => store.data.categories,
  (cats) => {
    if (cats.length && !cats.some((c) => c.category_id === composerCatId.value)) {
      composerCatId.value = cats[0].category_id
      composerTodo.value = cats[0].default_todo_flag
    }
  },
  { immediate: true, deep: true }
)

watch(composerCatId, (newId) => {
  const cat = store.data.categories.find((c) => c.category_id === newId)
  if (cat) {
    composerTodo.value = cat.default_todo_flag
  }
})

async function focusComposerIfPending() {
  if (!store.consumeComposerFocus()) return
  selectedFilter.value = 'all'
  selectedTag.value = ''
  selectedDate.value = ''
  await nextTick()
  composerRef.value?.focus()
}

onMounted(() => {
  void focusComposerIfPending()
})

watch(
  () => store.pendingComposerFocus.value,
  (pending) => {
    if (pending) void focusComposerIfPending()
  }
)

const todayStr = computed(() => store.todayStr.value)
const liveMemos = computed(() => filterActiveMemos(store.data.memos))
const archivedMemos = computed(() => store.data.memos.filter((m) => m.archived_flag && m.deleted === 0))
const trashMemos = computed(() => store.data.memos.filter((m) => m.deleted === 1))

const openTodos = computed(() =>
  liveMemos.value.filter((m) => m.todo_flag && !isStatusTerminal(m.status_id, store.data.statuses))
)
const noteOnlyMemos = computed(() => liveMemos.value.filter((m) => !m.todo_flag))
const overdueCount = computed(
  () => liveMemos.value.filter((m) => isMemoOverdue(m, store.data.statuses, todayStr.value)).length
)
const doingCount = computed(() => {
  const doingStatus = store.data.statuses.find((s) => s.status_label.includes('进行'))
  if (!doingStatus) return 0
  return liveMemos.value.filter((m) => m.todo_flag && m.status_id === doingStatus.status_id).length
})
const tagStats = computed(() => extractTagStats(store.data.memos))
const heatmap = computed(() => buildHeatmap28(store.data.memos, todayStr.value))

const filteredMemos = computed(() => {
  let base: Memo[]
  if (selectedFilter.value === 'all') {
    base = liveMemos.value
  } else if (selectedFilter.value === 'todo-only') {
    base = openTodos.value
  } else if (selectedFilter.value === 'note-only') {
    base = noteOnlyMemos.value
  } else if (selectedFilter.value === 'archived') {
    base = archivedMemos.value
  } else if (selectedFilter.value === 'trash') {
    base = trashMemos.value
  } else {
    base = liveMemos.value.filter((m) => m.category_id === selectedFilter.value)
  }

  if (selectedTag.value) {
    base = base.filter((m) => (m.tags || []).includes(selectedTag.value))
  }
  if (selectedDate.value) {
    base = base.filter((m) => (m.create_time || '').startsWith(selectedDate.value))
  }
  const q = searchQuery.value.trim().toLowerCase()
  if (q) {
    base = base.filter(
      (m) =>
        m.memo_content.toLowerCase().includes(q) ||
        (m.tags || []).some((t) => t.toLowerCase().includes(q)) ||
        (m.subtasks || []).some((s) => s.subtask_text.toLowerCase().includes(q))
    )
  }
  return base
})

const streamHeading = computed(() => {
  const map: Record<QuickFilter, string> = {
    all: '全部记录',
    'todo-only': '未完成待办',
    'note-only': '纯灵感 / 备忘',
    archived: '已归档记录',
    trash: '回收站'
  }
  if (selectedFilter.value in map) return map[selectedFilter.value as QuickFilter]
  return store.getCategory(selectedFilter.value)?.category_name || '全部记录'
})

function selectFilter(id: string) {
  selectedFilter.value = id
  confirmDeleteId.value = null
  confirmEmptyTrash.value = false
  openStatusMenuId.value = null
}

function toggleTag(tag: string) {
  selectedTag.value = selectedTag.value === tag ? '' : tag
}

function toggleDateFilter(date: string) {
  selectedDate.value = selectedDate.value === date ? '' : date
}

function addDraftSubtask() {
  const txt = draftSubtask.value.trim()
  if (!txt) return
  composerSubtasks.value.push(txt)
  draftSubtask.value = ''
}

function removeDraftSubtask(idx: number) {
  composerSubtasks.value.splice(idx, 1)
}

async function submitComposer() {
  if (!composerContent.value.trim() && composerSubtasks.value.length === 0) {
    store.showToast('请先输入内容', { tone: 'error' })
    return
  }
  submitting.value = true
  try {
    await store.createMemo({
      memo_content: composerContent.value,
      category_id: composerCatId.value || store.data.categories[0]?.category_id || '',
      todo_flag: composerTodo.value,
      due_date: composerTodo.value ? composerDue.value : '',
      subtasks: [...composerSubtasks.value]
    })
    composerContent.value = ''
    composerSubtasks.value = []
    draftSubtask.value = ''
    showSubtaskInput.value = false
  } finally {
    submitting.value = false
  }
}

function categoryCount(catId: string): number {
  return liveMemos.value.filter((m) => m.category_id === catId).length
}

function isTerminal(memo: Memo): boolean {
  return memo.todo_flag && isStatusTerminal(memo.status_id, store.data.statuses)
}

function isOverdue(memo: Memo): boolean {
  return isMemoOverdue(memo, store.data.statuses, todayStr.value)
}

interface TextSegment {
  type: 'text' | 'tag' | 'url' | 'code' | 'bold'
  value: string
}

function parseInlineSegments(text: string): TextSegment[] {
  const regex = /(https?:\/\/[^\s]+|`[^`]+`|\*\*[^*]+\*\*|#[^\s#]+)/g
  const segments: TextSegment[] = []
  let lastIndex = 0
  let match: RegExpExecArray | null
  while ((match = regex.exec(text)) !== null) {
    if (match.index > lastIndex) {
      segments.push({ type: 'text', value: text.slice(lastIndex, match.index) })
    }
    const token = match[0]
    if (token.startsWith('http://') || token.startsWith('https://')) {
      segments.push({ type: 'url', value: token })
    } else if (token.startsWith('`') && token.endsWith('`')) {
      segments.push({ type: 'code', value: token.slice(1, -1) })
    } else if (token.startsWith('**') && token.endsWith('**')) {
      segments.push({ type: 'bold', value: token.slice(2, -2) })
    } else if (token.startsWith('#')) {
      segments.push({ type: 'tag', value: token })
    }
    lastIndex = regex.lastIndex
  }
  if (lastIndex < text.length) {
    segments.push({ type: 'text', value: text.slice(lastIndex) })
  }
  return segments
}

async function handleEmptyTrash() {
  confirmEmptyTrash.value = false
  await store.emptyTrash()
}
</script>

<template>
  <div class="grid grid-cols-1 lg:grid-cols-12 gap-4 items-start">
    <!-- Left Sidebar -->
    <aside class="lg:col-span-3 bg-[var(--sidebar)] border border-[var(--border)] rounded-xl p-3.5 space-y-4">
      <div>
        <div class="text-xs font-semibold text-[var(--muted-foreground)] mb-2 px-1">快捷视图</div>
        <div class="space-y-1 text-xs">
          <button
            @click="selectFilter('all')"
            class="w-full flex items-center justify-between px-2.5 py-2 rounded-lg transition cursor-pointer"
            :class="selectedFilter === 'all' ? 'bg-[var(--accent)] font-semibold' : 'hover:bg-[var(--accent)]'"
          >
            <span class="flex items-center gap-2"><Inbox :size="14" />全部记录</span>
            <span class="text-[var(--muted-foreground)] tabular-nums">{{ liveMemos.length }}</span>
          </button>
          <button
            @click="selectFilter('todo-only')"
            class="w-full flex items-center justify-between px-2.5 py-2 rounded-lg transition cursor-pointer"
            :class="selectedFilter === 'todo-only' ? 'bg-[var(--accent)] font-semibold' : 'hover:bg-[var(--accent)]'"
          >
            <span class="flex items-center gap-2"><CheckCircle2 :size="14" />未完成待办</span>
            <span class="text-[var(--muted-foreground)] tabular-nums">{{ openTodos.length }}</span>
          </button>
          <button
            @click="selectFilter('note-only')"
            class="w-full flex items-center justify-between px-2.5 py-2 rounded-lg transition cursor-pointer"
            :class="selectedFilter === 'note-only' ? 'bg-[var(--accent)] font-semibold' : 'hover:bg-[var(--accent)]'"
          >
            <span class="flex items-center gap-2"><FileText :size="14" />纯灵感 / 备忘</span>
            <span class="text-[var(--muted-foreground)] tabular-nums">{{ noteOnlyMemos.length }}</span>
          </button>
          <button
            @click="selectFilter('archived')"
            class="w-full flex items-center justify-between px-2.5 py-2 rounded-lg transition cursor-pointer"
            :class="selectedFilter === 'archived' ? 'bg-[var(--accent)] font-semibold' : 'hover:bg-[var(--accent)]'"
          >
            <span class="flex items-center gap-2"><Archive :size="14" />已归档</span>
            <span class="text-[var(--muted-foreground)] tabular-nums">{{ archivedMemos.length }}</span>
          </button>
          <button
            @click="selectFilter('trash')"
            class="w-full flex items-center justify-between px-2.5 py-2 rounded-lg transition cursor-pointer"
            :class="selectedFilter === 'trash' ? 'bg-[var(--accent)] font-semibold' : 'hover:bg-[var(--accent)]'"
          >
            <span class="flex items-center gap-2"><Trash2 :size="14" />回收站</span>
            <span class="text-[var(--muted-foreground)] tabular-nums">{{ trashMemos.length }}</span>
          </button>
        </div>
      </div>

      <!-- Custom Categories -->
      <div class="border-t border-[var(--card-border)] pt-3">
        <div class="flex items-center justify-between mb-2 px-1">
          <span class="text-xs font-semibold text-[var(--muted-foreground)]">自定义分类</span>
          <button
            @click="store.activeView.value = 'settings'"
            class="text-xs text-[var(--link)] hover:underline cursor-pointer"
          >
            + 新增 / 管理
          </button>
        </div>
        <div class="space-y-1 text-xs">
          <button
            v-for="cat in store.data.categories"
            :key="cat.category_id"
            @click="selectFilter(cat.category_id)"
            class="w-full flex items-center justify-between px-2.5 py-2 rounded-lg transition cursor-pointer"
            :class="selectedFilter === cat.category_id ? 'bg-[var(--accent)] font-semibold' : 'hover:bg-[var(--accent)]'"
          >
            <span class="flex items-center gap-2 min-w-0 truncate">
              <span class="w-2 h-2 rounded-full shrink-0" :style="{ backgroundColor: colorVar(cat.category_color) }"></span>
              <IconSvg :name="cat.category_icon" :size="14" />
              <span class="truncate">{{ cat.category_name }}</span>
            </span>
            <span class="text-[var(--muted-foreground)] tabular-nums">{{ categoryCount(cat.category_id) }}</span>
          </button>
        </div>
      </div>

      <!-- Tags -->
      <div class="border-t border-[var(--card-border)] pt-3">
        <div class="flex items-center justify-between mb-2 px-1">
          <span class="text-xs font-semibold text-[var(--muted-foreground)]">常用标签</span>
          <button
            v-if="selectedTag"
            @click="selectedTag = ''"
            class="text-xs text-[var(--link)] hover:underline cursor-pointer"
          >
            清除
          </button>
        </div>
        <div v-if="tagStats.length" class="flex flex-wrap gap-1.5 text-xs">
          <button
            v-for="t in tagStats"
            :key="t.tag"
            @click="toggleTag(t.tag)"
            class="px-2 py-0.5 rounded-md border transition cursor-pointer"
            :class="
              selectedTag === t.tag
                ? 'bg-[var(--primary)] text-[var(--primary-foreground)] border-[var(--primary)]'
                : 'bg-[var(--card)] border-[var(--card-border)] text-[var(--muted-foreground)] hover:border-[var(--primary)]'
            "
          >
            {{ t.tag }} <span class="opacity-70">{{ t.count }}</span>
          </button>
        </div>
        <div v-else class="text-xs text-[var(--muted-foreground)] px-1">在正文输入 #标签 即可自动归类</div>
      </div>
    </aside>

    <!-- Center Stream -->
    <main class="lg:col-span-6 space-y-4 min-w-0">
      <!-- Quick Capture Composer -->
      <div
        v-if="selectedFilter !== 'archived' && selectedFilter !== 'trash'"
        class="bg-[var(--card)] border border-[var(--border)] rounded-xl p-4 space-y-3 shadow-sm"
      >
        <textarea
          ref="composerRef"
          v-model="composerContent"
          @keydown.ctrl.enter.prevent="submitComposer"
          rows="3"
          placeholder="随手记一条想法或待办… 支持 #标签，写 - [ ] 自动转子任务（Ctrl+Enter 快速提交）"
          class="w-full bg-[var(--content)] border border-[var(--card-border)] rounded-lg p-3 text-sm text-[var(--foreground)] placeholder-[var(--placeholder)] focus:outline-none focus:border-[var(--primary)] resize-none"
        ></textarea>

        <!-- Optional Structured Subtask Entry -->
        <div v-if="showSubtaskInput || composerSubtasks.length" class="space-y-1.5 pl-1">
          <div
            v-for="(st, idx) in composerSubtasks"
            :key="idx"
            class="flex items-center justify-between gap-2 px-2.5 py-1 rounded-md bg-[var(--content)] border border-[var(--card-border)] text-xs"
          >
            <span class="truncate">• {{ st }}</span>
            <button @click="removeDraftSubtask(idx)" class="text-[var(--muted-foreground)] hover:text-[var(--error)] cursor-pointer">
              <X :size="13" />
            </button>
          </div>
          <div class="flex items-center gap-2">
            <input
              v-model="draftSubtask"
              @keydown.enter.prevent="addDraftSubtask"
              placeholder="输入子任务步骤后按回车…"
              class="flex-1 bg-[var(--content)] border border-[var(--card-border)] rounded-lg px-2.5 py-1.5 text-xs focus:outline-none focus:border-[var(--primary)]"
            />
            <button
              type="button"
              @click="addDraftSubtask"
              class="inline-flex items-center gap-1 px-2.5 py-1.5 rounded-lg bg-[var(--content)] border border-[var(--card-border)] hover:border-[var(--primary)] text-xs cursor-pointer"
            >
              <Plus :size="13" /> 加一条
            </button>
          </div>
        </div>

        <div class="flex flex-wrap items-center justify-between gap-2 pt-1">
          <div class="flex flex-wrap items-center gap-2 text-xs">
            <select
              v-model="composerCatId"
              class="bg-[var(--content)] border border-[var(--card-border)] rounded-lg px-2.5 py-1.5 text-xs text-[var(--foreground)]"
            >
              <option v-for="c in store.data.categories" :key="c.category_id" :value="c.category_id">
                {{ c.category_name }}
              </option>
            </select>
            <label class="inline-flex items-center gap-1.5 px-2.5 py-1.5 rounded-lg bg-[var(--content)] border border-[var(--card-border)] cursor-pointer select-none">
              <input type="checkbox" v-model="composerTodo" class="accent-[var(--primary)]" />
              <span>设为待办</span>
            </label>
            <input
              v-if="composerTodo"
              type="date"
              v-model="composerDue"
              title="计划 / 截止日期（可选）"
              class="bg-[var(--content)] border border-[var(--card-border)] rounded-lg px-2 py-1.5 text-xs text-[var(--foreground)]"
            />
            <button
              type="button"
              @click="showSubtaskInput = !showSubtaskInput"
              class="inline-flex items-center gap-1 px-2 py-1.5 rounded-lg bg-[var(--content)] border border-[var(--card-border)] text-[var(--muted-foreground)] hover:text-[var(--foreground)] hover:border-[var(--primary)] cursor-pointer"
              title="添加子任务"
            >
              <ListPlus :size="14" />
              <span>子任务</span>
            </button>
          </div>
          <button
            @click="submitComposer"
            :disabled="submitting"
            class="px-4 py-1.5 rounded-lg bg-[var(--primary)] text-[var(--primary-foreground)] text-xs font-medium hover:opacity-90 disabled:opacity-50 cursor-pointer"
          >
            {{ submitting ? '保存中...' : '记录 ↵' }}
          </button>
        </div>
      </div>

      <!-- Search & Filter Bar -->
      <div class="flex flex-wrap items-center justify-between gap-2">
        <div class="flex flex-wrap items-center gap-2 text-xs">
          <span class="font-semibold">{{ streamHeading }}（{{ filteredMemos.length }}）</span>
          <span
            v-if="selectedTag"
            class="inline-flex items-center gap-1 px-2 py-0.5 rounded-full bg-[var(--accent)] text-[var(--primary)]"
          >
            {{ selectedTag }}
            <button @click="selectedTag = ''" class="cursor-pointer"><X :size="12" /></button>
          </span>
          <span
            v-if="selectedDate"
            class="inline-flex items-center gap-1 px-2 py-0.5 rounded-full bg-[var(--accent)] text-[var(--primary)]"
          >
            日期 {{ selectedDate }}
            <button @click="selectedDate = ''" class="cursor-pointer"><X :size="12" /></button>
          </span>
        </div>

        <div class="flex items-center gap-2">
          <div class="relative">
            <Search :size="13" class="absolute left-2.5 top-1/2 -translate-y-1/2 text-[var(--muted-foreground)]" />
            <input
              v-model="searchQuery"
              placeholder="搜索正文、标签或子任务…"
              class="w-48 sm:w-56 bg-[var(--card)] border border-[var(--border)] rounded-lg pl-7 pr-2.5 py-1.5 text-xs focus:outline-none focus:border-[var(--primary)]"
            />
          </div>

          <template v-if="selectedFilter === 'trash' && trashMemos.length">
            <div v-if="confirmEmptyTrash" class="flex items-center gap-1.5 text-xs">
              <button
                @click="handleEmptyTrash"
                class="px-2.5 py-1 rounded-md bg-[var(--error)] text-white cursor-pointer"
              >
                确认清空
              </button>
              <button
                @click="confirmEmptyTrash = false"
                class="px-2 py-1 rounded-md bg-[var(--content)] border border-[var(--card-border)] cursor-pointer"
              >
                取消
              </button>
            </div>
            <button
              v-else
              @click="confirmEmptyTrash = true"
              class="px-2.5 py-1.5 rounded-lg border border-[var(--error)] text-[var(--error)] text-xs hover:opacity-80 cursor-pointer"
            >
              清空回收站
            </button>
          </template>
        </div>
      </div>

      <!-- Memo Cards -->
      <div v-if="filteredMemos.length" class="space-y-3">
        <article
          v-for="memo in filteredMemos"
          :key="memo.memo_id"
          class="bg-[var(--card)] border border-[var(--border)] rounded-xl p-4 space-y-2.5 hover:border-[var(--primary)] transition"
        >
          <!-- Card Header -->
          <div class="flex flex-wrap items-center justify-between gap-2 text-xs">
            <div class="flex flex-wrap items-center gap-2">
              <span
                v-if="store.getCategory(memo.category_id)"
                class="inline-flex items-center gap-1.5 px-2 py-0.5 rounded-md bg-[var(--content)] border border-[var(--card-border)]"
              >
                <span
                  class="w-2 h-2 rounded-full"
                  :style="{ backgroundColor: colorVar(store.getCategory(memo.category_id)!.category_color) }"
                ></span>
                <IconSvg :name="store.getCategory(memo.category_id)!.category_icon" :size="12" />
                <span>{{ store.getCategory(memo.category_id)!.category_name }}</span>
              </span>
              <span class="text-[var(--muted-foreground)]">{{ memo.create_time.slice(0, 16) }}</span>
              <span
                v-if="memo.due_date"
                class="inline-flex items-center gap-1 px-2 py-0.5 rounded-md border"
                :class="
                  isOverdue(memo)
                    ? 'border-[var(--error)] text-[var(--error)] font-medium'
                    : 'bg-[var(--content)] border-transparent text-[var(--muted-foreground)]'
                "
              >
                <AlertCircle v-if="isOverdue(memo)" :size="12" />
                <Calendar v-else :size="12" />
                <span>{{ isOverdue(memo) ? '已逾期 ' : '截止 ' }}{{ memo.due_date.slice(5) }}</span>
              </span>
              <span
                v-if="memo.archived_flag && memo.deleted === 0"
                class="px-2 py-0.5 rounded-md bg-[var(--accent)] text-[var(--muted-foreground)]"
              >
                已归档
              </span>
            </div>

            <!-- Status Pill / Actions -->
            <div class="relative">
              <span
                v-if="memo.deleted === 1"
                class="px-2 py-0.5 rounded-full border border-[var(--card-border)] text-[var(--muted-foreground)]"
              >
                回收站
              </span>
              <template v-else-if="memo.todo_flag">
                <div class="inline-flex items-center gap-1">
                  <button
                    @click="store.transitionStatus(memo.memo_id)"
                    title="点击推进到下一状态"
                    class="px-2.5 py-0.5 rounded-full border text-xs font-medium cursor-pointer hover:opacity-80"
                    :style="{
                      color: colorVar(store.getStatus(memo.status_id)?.status_color || 'blue'),
                      borderColor: colorVar(store.getStatus(memo.status_id)?.status_color || 'blue')
                    }"
                  >
                    {{ store.getStatus(memo.status_id)?.status_label || '待处理' }} ↻
                  </button>
                  <button
                    @click="openStatusMenuId = openStatusMenuId === memo.memo_id ? null : memo.memo_id"
                    title="直接选择目标状态"
                    class="px-1.5 py-0.5 rounded-md bg-[var(--content)] border border-[var(--card-border)] text-[var(--muted-foreground)] hover:text-[var(--foreground)] cursor-pointer"
                  >
                    ▾
                  </button>
                </div>
                <div
                  v-if="openStatusMenuId === memo.memo_id"
                  class="absolute right-0 mt-1 w-32 bg-[var(--card)] border border-[var(--border)] rounded-xl shadow-lg py-1 z-20"
                >
                  <button
                    v-for="st in store.data.statuses"
                    :key="st.status_id"
                    @click="openStatusMenuId = null; store.transitionStatus(memo.memo_id, st.status_id)"
                    class="w-full text-left px-3 py-1.5 text-xs hover:bg-[var(--content)] flex items-center gap-2 cursor-pointer"
                    :class="memo.status_id === st.status_id ? 'font-semibold text-[var(--primary)]' : ''"
                  >
                    <span class="w-2 h-2 rounded-full" :style="{ backgroundColor: colorVar(st.status_color) }"></span>
                    <span>{{ st.status_label }}</span>
                  </button>
                </div>
              </template>
              <button
                v-else
                @click="store.convertToTodo(memo.memo_id, '')"
                class="px-2 py-0.5 rounded-full border border-[var(--card-border)] text-xs text-[var(--muted-foreground)] hover:border-[var(--primary)] hover:text-[var(--foreground)] cursor-pointer"
              >
                + 转为待办
              </button>
            </div>
          </div>

          <!-- Content -->
          <div
            v-if="memo.memo_content"
            class="text-sm leading-relaxed whitespace-pre-wrap break-words"
            :class="isTerminal(memo) ? 'line-through text-[var(--muted-foreground)]' : ''"
          >
            <template v-for="(seg, idx) in parseInlineSegments(memo.memo_content)" :key="idx">
              <button
                v-if="seg.type === 'tag'"
                @click="toggleTag(seg.value)"
                class="text-[var(--link)] hover:underline cursor-pointer"
              >
                {{ seg.value }}
              </button>
              <button
                v-else-if="seg.type === 'url'"
                @click="openExternalURL(seg.value)"
                class="text-[var(--link)] underline break-all cursor-pointer"
              >
                {{ seg.value }}
              </button>
              <code
                v-else-if="seg.type === 'code'"
                class="px-1.5 py-0.5 rounded bg-[var(--content)] font-mono text-xs"
              >
                {{ seg.value }}
              </code>
              <strong v-else-if="seg.type === 'bold'">{{ seg.value }}</strong>
              <span v-else>{{ seg.value }}</span>
            </template>
          </div>

          <!-- Subtasks -->
          <div v-if="memo.subtasks && memo.subtasks.length" class="space-y-1.5 pl-1 pt-0.5">
            <label
              v-for="sub in memo.subtasks"
              :key="sub.subtask_id"
              class="flex items-center gap-2 text-xs cursor-pointer"
              :class="sub.done_flag ? 'line-through text-[var(--muted-foreground)]' : ''"
            >
              <input
                type="checkbox"
                :checked="sub.done_flag"
                :disabled="memo.deleted === 1"
                @change="store.toggleSubtask(memo.memo_id, sub.subtask_id)"
                class="accent-[var(--primary)]"
              />
              <span>{{ sub.subtask_text }}</span>
            </label>
          </div>

          <!-- Footer Actions -->
          <div class="flex flex-wrap items-center justify-between gap-2 pt-2 border-t border-[var(--card-border)] text-xs text-[var(--muted-foreground)]">
            <div class="flex items-center gap-2">
              <button
                v-if="memo.transitions && memo.transitions.length"
                @click="store.historyMemo.value = memo"
                class="inline-flex items-center gap-1 hover:text-[var(--foreground)] cursor-pointer"
              >
                <History :size="12" /> 流转 {{ memo.transitions.length }} 次
              </button>
              <span v-else>纯备忘</span>
            </div>

            <!-- Trash actions -->
            <div v-if="memo.deleted === 1" class="flex items-center gap-2">
              <button
                @click="store.restoreMemo(memo.memo_id)"
                class="inline-flex items-center gap-1 px-2 py-0.5 rounded-md bg-[var(--content)] border border-[var(--card-border)] hover:border-[var(--primary)] text-[var(--foreground)] cursor-pointer"
              >
                <RotateCcw :size="12" /> 恢复
              </button>
              <button
                @click="store.hardDeleteMemo(memo.memo_id)"
                class="inline-flex items-center gap-1 px-2 py-0.5 rounded-md border border-[var(--error)] text-[var(--error)] hover:opacity-80 cursor-pointer"
              >
                <Trash2 :size="12" /> 彻底删除
              </button>
            </div>

            <!-- Inline Delete Confirmation -->
            <div v-else-if="confirmDeleteId === memo.memo_id" class="flex items-center gap-1.5">
              <span class="text-[var(--error)]">移入回收站？</span>
              <button
                @click="confirmDeleteId = null; store.softDeleteMemo(memo.memo_id)"
                class="px-2 py-0.5 rounded bg-[var(--error)] text-white cursor-pointer"
              >
                确认
              </button>
              <button
                @click="confirmDeleteId = null"
                class="px-2 py-0.5 rounded bg-[var(--content)] border border-[var(--card-border)] cursor-pointer"
              >
                取消
              </button>
            </div>

            <!-- Normal Actions -->
            <div v-else class="flex items-center gap-2">
              <button
                @click="store.editingMemo.value = memo"
                class="inline-flex items-center gap-1 px-2 py-0.5 rounded-md hover:bg-[var(--content)] hover:text-[var(--foreground)] cursor-pointer"
              >
                <Pencil :size="12" /> 编辑
              </button>
              <button
                @click="store.toggleArchive(memo.memo_id)"
                class="inline-flex items-center gap-1 px-2 py-0.5 rounded-md hover:bg-[var(--content)] hover:text-[var(--foreground)] cursor-pointer"
              >
                <RotateCcw v-if="memo.archived_flag" :size="12" />
                <Archive v-else :size="12" />
                {{ memo.archived_flag ? '取消归档' : '归档' }}
              </button>
              <button
                @click="confirmDeleteId = memo.memo_id"
                class="inline-flex items-center gap-1 px-2 py-0.5 rounded-md hover:bg-[var(--content)] hover:text-[var(--error)] cursor-pointer"
              >
                <Trash2 :size="12" /> 删除
              </button>
            </div>
          </div>
        </article>
      </div>

      <div
        v-else
        class="bg-[var(--card)] border border-[var(--border)] rounded-xl p-10 text-center text-xs text-[var(--muted-foreground)]"
      >
        当前视图暂无匹配记录。
      </div>
    </main>

    <!-- Right Overview Sidebar -->
    <aside class="lg:col-span-3 space-y-4">
      <div class="bg-[var(--card)] border border-[var(--border)] rounded-xl p-4 space-y-3">
        <div class="flex items-center justify-between">
          <span class="text-xs font-semibold">今日概览 · {{ todayStr.slice(5) }}</span>
          <button
            @click="store.activeView.value = 'timeline'"
            class="text-xs text-[var(--link)] hover:underline cursor-pointer"
          >
            时间视图 →
          </button>
        </div>
        <div class="grid grid-cols-3 gap-2 text-center">
          <div class="bg-[var(--content)] border border-[var(--card-border)] rounded-lg p-2">
            <div class="text-base font-bold tabular-nums">{{ doingCount }}</div>
            <div class="text-xs text-[var(--muted-foreground)]">进行中</div>
          </div>
          <div class="bg-[var(--content)] border border-[var(--card-border)] rounded-lg p-2">
            <div class="text-base font-bold tabular-nums">{{ openTodos.length }}</div>
            <div class="text-xs text-[var(--muted-foreground)]">未完成</div>
          </div>
          <div class="bg-[var(--content)] border border-[var(--card-border)] rounded-lg p-2">
            <div
              class="text-base font-bold tabular-nums"
              :class="overdueCount > 0 ? 'text-[var(--error)]' : ''"
            >
              {{ overdueCount }}
            </div>
            <div class="text-xs text-[var(--muted-foreground)]">已逾期</div>
          </div>
        </div>
      </div>

      <!-- 28-Day Heatmap -->
      <div class="bg-[var(--card)] border border-[var(--border)] rounded-xl p-4 space-y-3">
        <div class="flex items-center justify-between">
          <span class="text-xs font-semibold">记录热力图（近 28 天）</span>
          <button
            v-if="selectedDate"
            @click="selectedDate = ''"
            class="text-xs text-[var(--link)] hover:underline cursor-pointer"
          >
            清除筛选
          </button>
        </div>
        <div class="grid grid-cols-7 gap-1.5">
          <button
            v-for="cell in heatmap"
            :key="cell.date"
            @click="toggleDateFilter(cell.date)"
            :title="`${cell.date}：${cell.count} 条记录`"
            class="aspect-square rounded-sm transition cursor-pointer"
            :class="[
              cell.level === 0
                ? 'bg-[var(--content)] border border-[var(--card-border)]'
                : cell.level === 1
                  ? 'bg-[var(--primary)] opacity-30'
                  : cell.level === 2
                    ? 'bg-[var(--primary)] opacity-65'
                    : 'bg-[var(--primary)]',
              selectedDate === cell.date ? 'ring-2 ring-[var(--foreground)]' : ''
            ]"
          ></button>
        </div>
        <div class="flex items-center justify-between text-xs text-[var(--muted-foreground)]">
          <span>点日期可筛选</span>
          <div class="flex items-center gap-1">
            <span>少</span>
            <span class="w-2.5 h-2.5 rounded-sm bg-[var(--content)] border border-[var(--card-border)]"></span>
            <span class="w-2.5 h-2.5 rounded-sm bg-[var(--primary)] opacity-30"></span>
            <span class="w-2.5 h-2.5 rounded-sm bg-[var(--primary)] opacity-65"></span>
            <span class="w-2.5 h-2.5 rounded-sm bg-[var(--primary)]"></span>
            <span>多</span>
          </div>
        </div>
      </div>
    </aside>
  </div>
</template>
