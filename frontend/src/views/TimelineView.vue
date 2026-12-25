<script setup lang="ts">
import { computed, ref } from 'vue'
import { ChevronLeft, ChevronRight, AlertCircle, Pencil, History } from 'lucide-vue-next'
import { useMemoStore } from '@/stores/useMemoStore'
import IconSvg from '@/components/IconSvg.vue'
import {
  addDays,
  buildMonthGrid,
  buildTimelineGroups,
  buildWeekGrid,
  colorVar,
  getUnscheduledTodos,
  isMemoOverdue,
  isStatusTerminal,
  parseDateStr,
  todayDateString,
  type TimeBasis
} from '@/utils/memoHelpers'
import type { Memo } from '@/types/memo'

const store = useMemoStore()

const timeMode = ref<'week' | 'month' | 'axis'>('week')
const basis = ref<TimeBasis>('due')
const todayStr = computed(() => store.todayStr.value)
const anchorDate = ref(todayDateString())
const selectedMonthDay = ref(todayDateString())
const showUnscheduled = ref(false)

const anchorObj = computed(() => parseDateStr(anchorDate.value))
const anchorYear = computed(() => anchorObj.value.getFullYear())
const anchorMonth = computed(() => anchorObj.value.getMonth() + 1)

const weekBuckets = computed(() =>
  buildWeekGrid(store.data.memos, basis.value, anchorDate.value, todayStr.value)
)
const monthCells = computed(() =>
  buildMonthGrid(store.data.memos, basis.value, anchorYear.value, anchorMonth.value, todayStr.value)
)
const selectedMonthItems = computed(() => {
  const cell = monthCells.value.find((c) => c.date === selectedMonthDay.value)
  return cell ? cell.items : []
})
const timelineGroups = computed(() => buildTimelineGroups(store.data.memos, basis.value))
const unscheduledTodos = computed(() => getUnscheduledTodos(store.data.memos, store.data.statuses))

function stepPeriod(dir: -1 | 1) {
  if (timeMode.value === 'week') {
    anchorDate.value = addDays(anchorDate.value, dir * 7)
  } else {
    const d = new Date(anchorYear.value, anchorMonth.value - 1 + dir, 1)
    const y = d.getFullYear()
    const m = String(d.getMonth() + 1).padStart(2, '0')
    anchorDate.value = `${y}-${m}-01`
    selectedMonthDay.value = anchorDate.value
  }
}

function goToday() {
  store.refreshToday()
  anchorDate.value = store.todayStr.value
  selectedMonthDay.value = store.todayStr.value
}

function isDone(memo: Memo): boolean {
  return memo.todo_flag && isStatusTerminal(memo.status_id, store.data.statuses)
}
</script>

<template>
  <div class="space-y-4">
    <!-- Toolbar -->
    <div class="bg-[var(--card)] border border-[var(--border)] rounded-xl p-3.5 flex flex-wrap items-center justify-between gap-3">
      <div class="flex items-center gap-2 text-xs">
        <span class="font-semibold text-sm tabular-nums">{{ anchorYear }}年 {{ anchorMonth }}月</span>
        <div v-if="timeMode !== 'axis'" class="inline-flex items-center gap-1 ml-1">
          <button
            @click="stepPeriod(-1)"
            class="p-1.5 rounded-lg bg-[var(--content)] border border-[var(--card-border)] hover:border-[var(--primary)] cursor-pointer"
            title="上一周期"
          >
            <ChevronLeft :size="14" />
          </button>
          <button
            @click="goToday"
            class="px-2.5 py-1 rounded-lg bg-[var(--content)] border border-[var(--card-border)] hover:border-[var(--primary)] cursor-pointer"
          >
            今天
          </button>
          <button
            @click="stepPeriod(1)"
            class="p-1.5 rounded-lg bg-[var(--content)] border border-[var(--card-border)] hover:border-[var(--primary)] cursor-pointer"
            title="下一周期"
          >
            <ChevronRight :size="14" />
          </button>
        </div>
      </div>

      <div class="flex flex-wrap items-center gap-2 text-xs">
        <div class="flex items-center gap-1 bg-[var(--content)] border border-[var(--card-border)] rounded-lg p-1">
          <button
            @click="timeMode = 'week'"
            class="px-3 py-1 rounded-md cursor-pointer"
            :class="timeMode === 'week' ? 'bg-[var(--card)] font-semibold shadow-sm' : 'text-[var(--muted-foreground)]'"
          >
            周计划
          </button>
          <button
            @click="timeMode = 'month'"
            class="px-3 py-1 rounded-md cursor-pointer"
            :class="timeMode === 'month' ? 'bg-[var(--card)] font-semibold shadow-sm' : 'text-[var(--muted-foreground)]'"
          >
            月历
          </button>
          <button
            @click="timeMode = 'axis'"
            class="px-3 py-1 rounded-md cursor-pointer"
            :class="timeMode === 'axis' ? 'bg-[var(--card)] font-semibold shadow-sm' : 'text-[var(--muted-foreground)]'"
          >
            时间轴
          </button>
        </div>

        <select
          v-model="basis"
          class="bg-[var(--content)] border border-[var(--card-border)] rounded-lg px-2.5 py-1.5 text-xs text-[var(--foreground)]"
        >
          <option value="due">按截止 / 计划日期</option>
          <option value="created">按记录创建时间</option>
        </select>
      </div>
    </div>

    <!-- Unscheduled Todos Collapsible Banner (in Due-date basis) -->
    <div
      v-if="basis === 'due' && unscheduledTodos.length"
      class="bg-[var(--card)] border border-[var(--border)] rounded-xl p-3.5 space-y-2.5 text-xs"
    >
      <div class="flex items-center justify-between">
        <span class="font-medium">
          未排期待办（{{ unscheduledTodos.length }} 条未设置截止日期）
        </span>
        <button
          @click="showUnscheduled = !showUnscheduled"
          class="text-[var(--link)] hover:underline cursor-pointer"
        >
          {{ showUnscheduled ? '收起' : '展开查看 / 排期' }}
        </button>
      </div>
      <div v-if="showUnscheduled" class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-2">
        <div
          v-for="item in unscheduledTodos"
          :key="item.memo_id"
          class="p-2.5 rounded-lg bg-[var(--content)] border border-[var(--card-border)] flex items-center justify-between gap-2"
        >
          <span class="truncate">{{ item.memo_content || '（含子任务）' }}</span>
          <button
            @click="store.editingMemo.value = item"
            class="text-[var(--link)] hover:underline shrink-0 cursor-pointer"
          >
            设日期
          </button>
        </div>
      </div>
    </div>

    <!-- Week View -->
    <div v-if="timeMode === 'week'" class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-7 gap-3">
      <div
        v-for="bucket in weekBuckets"
        :key="bucket.date"
        class="bg-[var(--card)] border rounded-xl p-3 space-y-2.5 min-h-[240px]"
        :class="bucket.isToday ? 'border-[var(--primary)] ring-1 ring-[var(--primary)]/20' : 'border-[var(--border)]'"
      >
        <div class="flex items-center justify-between pb-2 border-b border-[var(--card-border)] text-xs">
          <span :class="bucket.isToday ? 'text-[var(--primary)] font-semibold' : 'text-[var(--muted-foreground)]'">
            {{ bucket.weekdayLabel }}{{ bucket.isToday ? ' · 今' : '' }}
          </span>
          <span class="font-bold tabular-nums">{{ bucket.dayOfMonth }}</span>
        </div>

        <div v-if="bucket.items.length" class="space-y-2">
          <div
            v-for="item in bucket.items"
            :key="item.memo_id"
            class="p-2 rounded-lg bg-[var(--content)] border border-[var(--card-border)] space-y-1.5 text-xs hover:border-[var(--primary)] transition"
          >
            <div class="flex items-center justify-between gap-1">
              <span v-if="store.getCategory(item.category_id)" class="inline-flex items-center gap-1">
                <span
                  class="w-2 h-2 rounded-full"
                  :style="{ backgroundColor: colorVar(store.getCategory(item.category_id)!.category_color) }"
                ></span>
                <IconSvg :name="store.getCategory(item.category_id)!.category_icon" :size="12" />
              </span>
              <button
                v-if="item.todo_flag"
                @click="store.transitionStatus(item.memo_id)"
                class="px-1.5 py-0.5 rounded border text-xs cursor-pointer"
                :style="{
                  color: colorVar(store.getStatus(item.status_id)?.status_color || 'blue'),
                  borderColor: colorVar(store.getStatus(item.status_id)?.status_color || 'blue')
                }"
              >
                {{ store.getStatus(item.status_id)?.status_label }}
              </button>
              <span v-else class="text-[var(--muted-foreground)]">备忘</span>
            </div>

            <div
              @click="store.editingMemo.value = item"
              class="leading-snug cursor-pointer break-words"
              :class="isDone(item) ? 'line-through text-[var(--muted-foreground)]' : ''"
            >
              <AlertCircle
                v-if="isMemoOverdue(item, store.data.statuses, todayStr)"
                :size="11"
                class="inline text-[var(--error)] mr-0.5"
              />
              {{ item.memo_content.slice(0, 36) }}{{ item.memo_content.length > 36 ? '…' : '' }}
            </div>
          </div>
        </div>
        <div v-else class="text-xs text-[var(--muted-foreground)] pt-6 text-center opacity-60">无安排</div>
      </div>
    </div>

    <!-- Month View -->
    <div v-else-if="timeMode === 'month'" class="space-y-4">
      <div class="bg-[var(--card)] border border-[var(--border)] rounded-xl p-4 space-y-2.5 overflow-x-auto">
        <div class="grid grid-cols-7 gap-2 text-center text-xs font-medium text-[var(--muted-foreground)] min-w-[600px]">
          <div>周一</div><div>周二</div><div>周三</div><div>周四</div><div>周五</div><div>周六</div><div>周日</div>
        </div>
        <div class="grid grid-cols-7 gap-2 min-w-[600px]">
          <button
            v-for="cell in monthCells"
            :key="cell.date"
            @click="selectedMonthDay = cell.date"
            class="min-h-[84px] rounded-lg p-2 border text-left space-y-1 transition cursor-pointer align-top flex flex-col"
            :class="[
              !cell.inCurrentMonth ? 'opacity-40' : '',
              selectedMonthDay === cell.date
                ? 'border-[var(--primary)] bg-[var(--accent)]'
                : cell.isToday
                  ? 'border-[var(--primary)]/60 bg-[var(--content)]'
                  : 'border-[var(--card-border)] bg-[var(--content)] hover:border-[var(--primary)]'
            ]"
          >
            <div
              class="text-xs font-semibold tabular-nums"
              :class="cell.isToday ? 'text-[var(--primary)]' : 'text-[var(--muted-foreground)]'"
            >
              {{ cell.dayOfMonth }}{{ cell.isToday ? ' · 今' : '' }}
            </div>
            <div
              v-for="it in cell.items.slice(0, 2)"
              :key="it.memo_id"
              class="w-full truncate text-xs px-1.5 py-0.5 rounded bg-[var(--card)] border flex items-center gap-1"
              :class="
                isMemoOverdue(it, store.data.statuses, todayStr)
                  ? 'border-[var(--error)] text-[var(--error)]'
                  : 'border-[var(--card-border)]'
              "
            >
              <span
                class="w-1.5 h-1.5 rounded-full shrink-0"
                :style="{ backgroundColor: colorVar(store.getCategory(it.category_id)?.category_color || 'blue') }"
              ></span>
              <span class="truncate">{{ it.memo_content || '（子任务）' }}</span>
            </div>
            <div v-if="cell.items.length > 2" class="text-xs text-[var(--muted-foreground)]">
              +{{ cell.items.length - 2 }} 条
            </div>
          </button>
        </div>
      </div>

      <!-- Selected Day Detail -->
      <div class="bg-[var(--card)] border border-[var(--border)] rounded-xl p-4 space-y-2.5">
        <div class="text-xs font-semibold">
          {{ selectedMonthDay }} 当日记录（{{ selectedMonthItems.length }}）
        </div>
        <div v-if="selectedMonthItems.length" class="space-y-2">
          <div
            v-for="item in selectedMonthItems"
            :key="item.memo_id"
            class="p-3 rounded-lg bg-[var(--content)] border border-[var(--card-border)] flex flex-wrap items-center justify-between gap-2 text-xs"
          >
            <div class="flex items-center gap-2 min-w-0 flex-1">
              <span
                class="w-2 h-2 rounded-full shrink-0"
                :style="{ backgroundColor: colorVar(store.getCategory(item.category_id)?.category_color || 'blue') }"
              ></span>
              <span class="truncate" :class="isDone(item) ? 'line-through text-[var(--muted-foreground)]' : ''">
                <AlertCircle
                  v-if="isMemoOverdue(item, store.data.statuses, todayStr)"
                  :size="12"
                  class="inline text-[var(--error)] mr-1"
                />
                {{ item.memo_content || '（含子任务）' }}
              </span>
            </div>
            <div class="flex items-center gap-2">
              <button
                v-if="(item.transitions || []).length"
                @click="store.historyMemo.value = item"
                title="查看流转日志"
                class="text-[var(--muted-foreground)] hover:text-[var(--foreground)] cursor-pointer"
              >
                <History :size="13" />
              </button>
              <button
                v-if="item.todo_flag"
                @click="store.transitionStatus(item.memo_id)"
                class="px-2 py-0.5 rounded-full border cursor-pointer"
                :style="{
                  color: colorVar(store.getStatus(item.status_id)?.status_color || 'blue'),
                  borderColor: colorVar(store.getStatus(item.status_id)?.status_color || 'blue')
                }"
              >
                {{ store.getStatus(item.status_id)?.status_label }} ↻
              </button>
              <button @click="store.editingMemo.value = item" class="text-[var(--muted-foreground)] hover:text-[var(--foreground)] cursor-pointer">
                <Pencil :size="13" />
              </button>
            </div>
          </div>
        </div>
        <div v-else class="text-xs text-[var(--muted-foreground)]">该日暂无事项</div>
      </div>
    </div>

    <!-- Vertical Timeline Axis -->
    <div v-else class="bg-[var(--card)] border border-[var(--border)] rounded-xl p-5">
      <div v-if="timelineGroups.length" class="relative border-l-2 border-[var(--border)] pl-5 space-y-5">
        <div v-for="group in timelineGroups" :key="group.date" class="relative space-y-2">
          <span class="absolute -left-[27px] top-1 w-3 h-3 rounded-full bg-[var(--primary)] border-2 border-[var(--card)]"></span>
          <div class="text-xs font-semibold text-[var(--primary)]">
            {{ group.date }} {{ group.date === todayStr ? '（今天）' : '' }}
          </div>
          <div class="space-y-2">
            <div
              v-for="item in group.items"
              :key="item.memo_id"
              class="bg-[var(--content)] border border-[var(--card-border)] rounded-lg p-3 flex flex-wrap items-center justify-between gap-2 text-xs"
            >
              <div class="space-y-1 min-w-0 flex-1">
                <div class="flex items-center gap-2 text-[var(--muted-foreground)]">
                  <span v-if="store.getCategory(item.category_id)" class="inline-flex items-center gap-1">
                    <span
                      class="w-2 h-2 rounded-full"
                      :style="{ backgroundColor: colorVar(store.getCategory(item.category_id)!.category_color) }"
                    ></span>
                    <IconSvg :name="store.getCategory(item.category_id)!.category_icon" :size="12" />
                    {{ store.getCategory(item.category_id)!.category_name }}
                  </span>
                  <span>记录于 {{ item.create_time.slice(11, 16) }}</span>
                  <span
                    v-if="isMemoOverdue(item, store.data.statuses, todayStr)"
                    class="inline-flex items-center gap-0.5 text-[var(--error)] font-medium"
                  >
                    <AlertCircle :size="11" /> 已逾期
                  </span>
                </div>
                <div class="text-sm text-[var(--foreground)]" :class="isDone(item) ? 'line-through opacity-60' : ''">
                  {{ item.memo_content || '（含子任务）' }}
                </div>
              </div>
              <div class="flex items-center gap-2">
                <button
                  v-if="(item.transitions || []).length"
                  @click="store.historyMemo.value = item"
                  title="查看流转日志"
                  class="text-[var(--muted-foreground)] hover:text-[var(--foreground)] cursor-pointer"
                >
                  <History :size="13" />
                </button>
                <button
                  v-if="item.todo_flag"
                  @click="store.transitionStatus(item.memo_id)"
                  class="px-2.5 py-0.5 rounded-full border cursor-pointer"
                  :style="{
                    color: colorVar(store.getStatus(item.status_id)?.status_color || 'blue'),
                    borderColor: colorVar(store.getStatus(item.status_id)?.status_color || 'blue')
                  }"
                >
                  {{ store.getStatus(item.status_id)?.status_label }} ↻
                </button>
                <span v-else class="px-2 py-0.5 rounded-full border border-[var(--card-border)] text-[var(--muted-foreground)]">
                  纯备忘
                </span>
                <button @click="store.editingMemo.value = item" class="text-[var(--muted-foreground)] hover:text-[var(--foreground)] cursor-pointer">
                  <Pencil :size="13" />
                </button>
              </div>
            </div>
          </div>
        </div>
      </div>
      <div v-else class="text-center text-xs text-[var(--muted-foreground)] py-8">当前维度暂无记录</div>
    </div>
  </div>
</template>
