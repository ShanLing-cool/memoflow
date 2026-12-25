import type { Memo, StatusNode } from '@/types/memo'

export type TimeBasis = 'due' | 'created'

export interface DayBucket {
  date: string
  dayOfMonth: number
  weekdayLabel: string
  isToday: boolean
  items: Memo[]
}

export interface MonthCell {
  date: string
  dayOfMonth: number
  inCurrentMonth: boolean
  isToday: boolean
  items: Memo[]
}

export interface HeatmapCell {
  date: string
  count: number
  level: 0 | 1 | 2 | 3
}

export function formatLocalDate(d: Date): string {
  const y = d.getFullYear()
  const m = String(d.getMonth() + 1).padStart(2, '0')
  const day = String(d.getDate()).padStart(2, '0')
  return `${y}-${m}-${day}`
}

export function todayDateString(): string {
  return formatLocalDate(new Date())
}

export function parseDateStr(dateStr: string): Date {
  const [y, m, d] = dateStr.split('-').map(Number)
  return new Date(y, (m || 1) - 1, d || 1)
}

export function addDays(dateStr: string, delta: number): string {
  const d = parseDateStr(dateStr)
  d.setDate(d.getDate() + delta)
  return formatLocalDate(d)
}

export function filterActiveMemos(memos: Memo[]): Memo[] {
  return memos.filter((m) => !m.archived_flag && m.deleted === 0)
}

export function isStatusTerminal(statusId: string, statuses: StatusNode[]): boolean {
  const st = statuses.find((s) => s.status_id === statusId)
  return Boolean(st?.terminal_flag)
}

export function isMemoOverdue(memo: Memo, statuses: StatusNode[], todayStr: string): boolean {
  if (memo.archived_flag || memo.deleted !== 0) return false
  if (!memo.todo_flag) return false
  if (!memo.due_date) return false
  if (isStatusTerminal(memo.status_id, statuses)) return false
  return memo.due_date < todayStr
}

export function getUnscheduledTodos(memos: Memo[], statuses: StatusNode[]): Memo[] {
  return filterActiveMemos(memos).filter(
    (m) => m.todo_flag && !m.due_date && !isStatusTerminal(m.status_id, statuses)
  )
}

function memoDateForBasis(memo: Memo, basis: TimeBasis): string {
  if (basis === 'due') {
    if (!memo.todo_flag) return ''
    return memo.due_date || ''
  }
  return memo.create_time ? memo.create_time.slice(0, 10) : ''
}

const WEEKDAY_LABELS = ['周一', '周二', '周三', '周四', '周五', '周六', '周日']

export function buildWeekGrid(
  memos: Memo[],
  basis: TimeBasis,
  anchorDateStr: string,
  todayStr: string = anchorDateStr
): DayBucket[] {
  const active = filterActiveMemos(memos)
  const anchor = parseDateStr(anchorDateStr)
  // JS getDay(): Sun=0, Mon=1 ... Sat=6 -> offset to Monday
  const jsDay = anchor.getDay()
  const offsetToMon = jsDay === 0 ? -6 : 1 - jsDay
  const monday = new Date(anchor.getFullYear(), anchor.getMonth(), anchor.getDate() + offsetToMon)

  const buckets: DayBucket[] = []
  for (let i = 0; i < 7; i++) {
    const cur = new Date(monday.getFullYear(), monday.getMonth(), monday.getDate() + i)
    const key = formatLocalDate(cur)
    buckets.push({
      date: key,
      dayOfMonth: cur.getDate(),
      weekdayLabel: WEEKDAY_LABELS[i],
      isToday: key === todayStr,
      items: active.filter((m) => memoDateForBasis(m, basis) === key)
    })
  }
  return buckets
}

export function buildMonthGrid(
  memos: Memo[],
  basis: TimeBasis,
  year: number,
  month: number,
  todayStr: string = todayDateString()
): MonthCell[] {
  const active = filterActiveMemos(memos)
  const firstDay = new Date(year, month - 1, 1)
  const jsDay = firstDay.getDay()
  const leadingEmpty = jsDay === 0 ? 6 : jsDay - 1
  const daysInMonth = new Date(year, month, 0).getDate()
  const totalCells = Math.ceil((leadingEmpty + daysInMonth) / 7) * 7

  const cells: MonthCell[] = []
  for (let idx = 0; idx < totalCells; idx++) {
    const cur = new Date(year, month - 1, 1 - leadingEmpty + idx)
    const key = formatLocalDate(cur)
    const inCurrentMonth = cur.getMonth() === month - 1 && cur.getFullYear() === year
    cells.push({
      date: key,
      dayOfMonth: cur.getDate(),
      inCurrentMonth,
      isToday: key === todayStr,
      items: active.filter((m) => memoDateForBasis(m, basis) === key)
    })
  }
  return cells
}

export function buildTimelineGroups(
  memos: Memo[],
  basis: TimeBasis
): { date: string; items: Memo[] }[] {
  const active = filterActiveMemos(memos)
  const map = new Map<string, Memo[]>()
  for (const m of active) {
    const k = memoDateForBasis(m, basis)
    if (!k) continue
    const arr = map.get(k) ?? []
    arr.push(m)
    map.set(k, arr)
  }
  return Array.from(map.entries())
    .sort((a, b) => (a[0] < b[0] ? 1 : -1))
    .map(([date, items]) => ({ date, items }))
}

export function buildHeatmap28(memos: Memo[], todayStr: string): HeatmapCell[] {
  const active = filterActiveMemos(memos)
  const counts = new Map<string, number>()
  for (const m of active) {
    const d = m.create_time ? m.create_time.slice(0, 10) : ''
    if (!d) continue
    counts.set(d, (counts.get(d) ?? 0) + 1)
  }

  const cells: HeatmapCell[] = []
  for (let i = 27; i >= 0; i--) {
    const date = addDays(todayStr, -i)
    const count = counts.get(date) ?? 0
    const level: 0 | 1 | 2 | 3 = count === 0 ? 0 : count === 1 ? 1 : count <= 3 ? 2 : 3
    cells.push({ date, count, level })
  }
  return cells
}

export function extractTagStats(memos: Memo[]): { tag: string; count: number }[] {
  const active = filterActiveMemos(memos)
  const counts = new Map<string, number>()
  for (const m of active) {
    for (const tag of m.tags || []) {
      counts.set(tag, (counts.get(tag) ?? 0) + 1)
    }
  }
  return Array.from(counts.entries())
    .map(([tag, count]) => ({ tag, count }))
    .sort((a, b) => b.count - a.count || a.tag.localeCompare(b.tag, 'zh-CN'))
}

export function colorVar(color: string): string {
  switch (color) {
    case 'blue':
      return 'var(--chart-1)'
    case 'teal':
      return 'var(--chart-2)'
    case 'amber':
      return 'var(--chart-3)'
    case 'purple':
      return 'var(--chart-4)'
    case 'rose':
      return 'var(--chart-5)'
    default:
      return 'var(--chart-6)'
  }
}
