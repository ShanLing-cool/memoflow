<script setup lang="ts">
import { computed, ref } from 'vue'
import { Archive, Trash2, Pencil, History, AlertCircle } from 'lucide-vue-next'
import { useMemoStore } from '@/stores/useMemoStore'
import IconSvg from '@/components/IconSvg.vue'
import { colorVar, filterActiveMemos, isMemoOverdue } from '@/utils/memoHelpers'
import type { Memo } from '@/types/memo'

const store = useMemoStore()

const activeCatId = ref('all')
const boardMode = ref<'kanban' | 'list'>('kanban')
const selectedHistoryId = ref<string>('')
const draggingMemoId = ref<string | null>(null)
const dragOverStatusId = ref<string | null>(null)

const todayStr = computed(() => store.todayStr.value)

const todos = computed(() =>
  filterActiveMemos(store.data.memos).filter(
    (m) => m.todo_flag && (activeCatId.value === 'all' || m.category_id === activeCatId.value)
  )
)

const selectedHistoryMemo = computed<Memo | undefined>(() => {
  if (selectedHistoryId.value) {
    const found = todos.value.find((m) => m.memo_id === selectedHistoryId.value)
    if (found) return found
  }
  return todos.value[0]
})

function itemsInStatus(statusId: string): Memo[] {
  return todos.value.filter((m) => m.status_id === statusId)
}

function onDragStart(memoId: string, ev: DragEvent) {
  draggingMemoId.value = memoId
  ev.dataTransfer?.setData('text/plain', memoId)
}

function onDragOver(statusId: string) {
  dragOverStatusId.value = statusId
}

function onDragLeave(statusId: string) {
  if (dragOverStatusId.value === statusId) dragOverStatusId.value = null
}

async function onDrop(targetStatusId: string, ev: DragEvent) {
  const memoId = draggingMemoId.value || ev.dataTransfer?.getData('text/plain')
  draggingMemoId.value = null
  dragOverStatusId.value = null
  if (!memoId) return
  selectedHistoryId.value = memoId
  await store.transitionStatus(memoId, targetStatusId)
}
</script>

<template>
  <div class="space-y-4">
    <!-- Toolbar -->
    <div class="bg-[var(--card)] border border-[var(--border)] rounded-xl p-3.5 flex flex-wrap items-center justify-between gap-3">
      <div class="flex flex-wrap items-center gap-1.5 text-xs">
        <button
          @click="activeCatId = 'all'"
          class="px-2.5 py-1 rounded-full border cursor-pointer transition"
          :class="
            activeCatId === 'all'
              ? 'bg-[var(--primary)] text-[var(--primary-foreground)] border-[var(--primary)]'
              : 'bg-[var(--content)] border-[var(--card-border)]'
          "
        >
          全部分类
        </button>
        <button
          v-for="cat in store.data.categories"
          :key="cat.category_id"
          @click="activeCatId = cat.category_id"
          class="inline-flex items-center gap-1 px-2.5 py-1 rounded-full border cursor-pointer transition"
          :class="
            activeCatId === cat.category_id
              ? 'bg-[var(--primary)] text-[var(--primary-foreground)] border-[var(--primary)]'
              : 'bg-[var(--content)] border-[var(--card-border)]'
          "
        >
          <IconSvg :name="cat.category_icon" :size="12" />
          <span>{{ cat.category_name }}</span>
        </button>
      </div>

      <div class="flex items-center gap-1 bg-[var(--content)] border border-[var(--card-border)] rounded-lg p-1 text-xs">
        <button
          @click="boardMode = 'kanban'"
          class="px-3 py-1 rounded-md cursor-pointer"
          :class="boardMode === 'kanban' ? 'bg-[var(--card)] font-semibold shadow-sm' : 'text-[var(--muted-foreground)]'"
        >
          看板视图
        </button>
        <button
          @click="boardMode = 'list'"
          class="px-3 py-1 rounded-md cursor-pointer"
          :class="boardMode === 'list' ? 'bg-[var(--card)] font-semibold shadow-sm' : 'text-[var(--muted-foreground)]'"
        >
          清单视图
        </button>
      </div>
    </div>

    <!-- Kanban Mode -->
    <div
      v-if="boardMode === 'kanban'"
      class="grid grid-cols-1 md:grid-cols-2 xl:grid-cols-4 gap-4 items-start"
    >
      <div
        v-for="st in store.data.statuses"
        :key="st.status_id"
        @dragover.prevent="onDragOver(st.status_id)"
        @dragleave="onDragLeave(st.status_id)"
        @drop.prevent="onDrop(st.status_id, $event)"
        class="bg-[var(--sidebar)] border rounded-xl p-3 space-y-2.5 transition min-h-[240px]"
        :class="dragOverStatusId === st.status_id ? 'border-[var(--primary)] ring-2 ring-[var(--primary)]/20' : 'border-[var(--border)]'"
      >
        <div class="flex items-center justify-between px-1">
          <span
            class="px-2.5 py-0.5 rounded-full border text-xs font-semibold"
            :style="{ color: colorVar(st.status_color), borderColor: colorVar(st.status_color) }"
          >
            {{ st.status_label }}
          </span>
          <span class="px-2 py-0.5 rounded-full bg-[var(--card)] border border-[var(--card-border)] text-xs text-[var(--muted-foreground)] tabular-nums">
            {{ itemsInStatus(st.status_id).length }}
          </span>
        </div>

        <div v-if="itemsInStatus(st.status_id).length" class="space-y-2.5">
          <div
            v-for="item in itemsInStatus(st.status_id)"
            :key="item.memo_id"
            draggable="true"
            @dragstart="onDragStart(item.memo_id, $event)"
            class="bg-[var(--card)] border border-[var(--card-border)] rounded-lg p-3 space-y-2 hover:border-[var(--primary)] transition cursor-grab active:cursor-grabbing"
          >
            <div class="flex items-center justify-between gap-1 text-xs">
              <span
                v-if="store.getCategory(item.category_id)"
                class="inline-flex items-center gap-1 text-[var(--muted-foreground)] truncate"
              >
                <span
                  class="w-2 h-2 rounded-full shrink-0"
                  :style="{ backgroundColor: colorVar(store.getCategory(item.category_id)!.category_color) }"
                ></span>
                <IconSvg :name="store.getCategory(item.category_id)!.category_icon" :size="12" />
                <span class="truncate">{{ store.getCategory(item.category_id)!.category_name }}</span>
              </span>
              <span
                v-if="item.due_date"
                class="inline-flex items-center gap-0.5 shrink-0"
                :class="
                  isMemoOverdue(item, store.data.statuses, todayStr)
                    ? 'text-[var(--error)] font-medium'
                    : 'text-[var(--muted-foreground)]'
                "
              >
                <AlertCircle v-if="isMemoOverdue(item, store.data.statuses, todayStr)" :size="11" />
                {{ item.due_date.slice(5) }}
              </span>
            </div>

            <p class="text-xs leading-relaxed font-medium whitespace-pre-wrap break-words">
              {{ item.memo_content || '（含子任务）' }}
            </p>

            <div v-if="item.subtasks && item.subtasks.length" class="text-xs text-[var(--muted-foreground)]">
              子任务：{{ item.subtasks.filter((s) => s.done_flag).length }} / {{ item.subtasks.length }}
            </div>

            <div class="flex items-center justify-between gap-2 pt-2 border-t border-[var(--card-border)] text-xs">
              <div class="flex items-center gap-2 text-[var(--muted-foreground)]">
                <button
                  @click="selectedHistoryId = item.memo_id"
                  class="inline-flex items-center gap-0.5 hover:text-[var(--foreground)] cursor-pointer"
                  title="查看状态流转日志"
                >
                  <History :size="12" /> {{ (item.transitions || []).length }}
                </button>
                <button
                  @click="store.editingMemo.value = item"
                  class="hover:text-[var(--foreground)] cursor-pointer"
                  title="编辑"
                >
                  <Pencil :size="12" />
                </button>
                <button
                  @click="store.toggleArchive(item.memo_id)"
                  class="hover:text-[var(--foreground)] cursor-pointer"
                  title="归档"
                >
                  <Archive :size="12" />
                </button>
                <button
                  @click="store.softDeleteMemo(item.memo_id)"
                  class="hover:text-[var(--error)] cursor-pointer"
                  title="移入回收站"
                >
                  <Trash2 :size="12" />
                </button>
              </div>
              <div class="flex items-center gap-1">
                <select
                  :value="item.status_id"
                  title="直选目标状态"
                  @change="selectedHistoryId = item.memo_id; store.transitionStatus(item.memo_id, ($event.target as HTMLSelectElement).value)"
                  class="bg-[var(--content)] border border-[var(--card-border)] rounded-md px-1.5 py-0.5 text-xs text-[var(--foreground)] max-w-[84px]"
                >
                  <option v-for="opt in store.data.statuses" :key="opt.status_id" :value="opt.status_id">
                    {{ opt.status_label }}
                  </option>
                </select>
                <button
                  v-if="store.getNextStatus(item.status_id)"
                  @click="selectedHistoryId = item.memo_id; store.transitionStatus(item.memo_id)"
                  class="px-1.5 py-0.5 rounded-md bg-[var(--content)] border border-[var(--card-border)] hover:border-[var(--primary)] cursor-pointer shrink-0"
                  :title="`推进到「${store.getNextStatus(item.status_id)!.status_label}」`"
                >
                  →
                </button>
              </div>
            </div>
          </div>
        </div>
        <div
          v-else
          class="border border-dashed border-[var(--card-border)] rounded-lg p-6 text-center text-xs text-[var(--muted-foreground)]"
        >
          拖拽卡片到此列可流转状态
        </div>
      </div>
    </div>

    <!-- List Mode -->
    <div v-else class="bg-[var(--card)] border border-[var(--border)] rounded-xl overflow-x-auto">
      <table class="w-full text-left text-xs border-collapse min-w-[700px]">
        <thead>
          <tr class="border-b border-[var(--border)] bg-[var(--content)] text-[var(--muted-foreground)]">
            <th class="p-3 font-medium">待办内容</th>
            <th class="p-3 font-medium">分类</th>
            <th class="p-3 font-medium">状态</th>
            <th class="p-3 font-medium">截止日期</th>
            <th class="p-3 font-medium">操作</th>
          </tr>
        </thead>
        <tbody class="divide-y divide-[var(--card-border)]">
          <tr v-for="item in todos" :key="item.memo_id" class="hover:bg-[var(--content)]">
            <td class="p-3 font-medium max-w-md">{{ item.memo_content || '（含子任务）' }}</td>
            <td class="p-3 whitespace-nowrap">
              <span v-if="store.getCategory(item.category_id)" class="inline-flex items-center gap-1.5">
                <span
                  class="w-2 h-2 rounded-full"
                  :style="{ backgroundColor: colorVar(store.getCategory(item.category_id)!.category_color) }"
                ></span>
                <IconSvg :name="store.getCategory(item.category_id)!.category_icon" :size="12" />
                {{ store.getCategory(item.category_id)!.category_name }}
              </span>
            </td>
            <td class="p-3 whitespace-nowrap">
              <select
                :value="item.status_id"
                @change="selectedHistoryId = item.memo_id; store.transitionStatus(item.memo_id, ($event.target as HTMLSelectElement).value)"
                class="bg-[var(--content)] border border-[var(--card-border)] rounded-lg px-2 py-1 text-xs"
              >
                <option v-for="st in store.data.statuses" :key="st.status_id" :value="st.status_id">
                  {{ st.status_label }}
                </option>
              </select>
            </td>
            <td
              class="p-3 whitespace-nowrap"
              :class="
                isMemoOverdue(item, store.data.statuses, todayStr)
                  ? 'text-[var(--error)] font-medium'
                  : 'text-[var(--muted-foreground)]'
              "
            >
              {{ item.due_date || '未排期' }}
            </td>
            <td class="p-3 whitespace-nowrap space-x-2">
              <button @click="selectedHistoryId = item.memo_id" class="text-[var(--link)] hover:underline cursor-pointer">
                日志
              </button>
              <button @click="store.editingMemo.value = item" class="hover:underline cursor-pointer">编辑</button>
              <button @click="store.toggleArchive(item.memo_id)" class="text-[var(--muted-foreground)] hover:text-[var(--foreground)] cursor-pointer">
                归档
              </button>
              <button @click="store.softDeleteMemo(item.memo_id)" class="text-[var(--error)] hover:underline cursor-pointer">
                删除
              </button>
            </td>
          </tr>
          <tr v-if="!todos.length">
            <td colspan="5" class="p-8 text-center text-[var(--muted-foreground)]">当前分类下暂无待办事项</td>
          </tr>
        </tbody>
      </table>
    </div>

    <!-- Bottom Transition History Panel -->
    <div v-if="selectedHistoryMemo" class="bg-[var(--card)] border border-[var(--border)] rounded-xl p-4 space-y-2.5">
      <div class="flex flex-wrap items-center justify-between gap-2 text-xs">
        <div class="font-semibold flex items-center gap-1.5">
          <History :size="14" class="text-[var(--primary)]" />
          <span>状态流转日志：</span>
          <span class="text-[var(--primary)]">{{ selectedHistoryMemo.memo_content.slice(0, 42) }}</span>
        </div>
        <span class="text-[var(--muted-foreground)]">点击任意卡片的日志图标可切换查看</span>
      </div>
      <div class="flex flex-wrap items-center gap-2 text-xs">
        <template v-for="(log, idx) in (selectedHistoryMemo.transitions || [])" :key="idx">
          <span class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-lg bg-[var(--content)] border border-[var(--card-border)]">
            <span class="text-[var(--muted-foreground)] font-mono">{{ log.transition_time.slice(5, 16) }}</span>
            <span>{{ log.from_label }} → <strong>{{ log.to_label }}</strong></span>
          </span>
          <span v-if="idx < (selectedHistoryMemo.transitions || []).length - 1" class="text-[var(--muted-foreground)]">⟶</span>
        </template>
      </div>
    </div>
  </div>
</template>
