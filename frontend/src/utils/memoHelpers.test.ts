import { describe, it, expect } from 'vitest'
import type { Memo, StatusNode } from '@/types/memo'
import {
  isMemoOverdue,
  filterActiveMemos,
  buildWeekGrid,
  buildMonthGrid,
  buildHeatmap28,
  extractTagStats,
  getUnscheduledTodos
} from './memoHelpers'

const statuses: StatusNode[] = [
  { status_id: 'st_todo', status_label: '待处理', status_color: 'blue', terminal_flag: false, sort_order: 1 },
  { status_id: 'st_doing', status_label: '进行中', status_color: 'amber', terminal_flag: false, sort_order: 2 },
  { status_id: 'st_done', status_label: '已完成', status_color: 'teal', terminal_flag: true, sort_order: 3 }
]

const sampleMemos: Memo[] = [
  {
    memo_id: 'm1',
    memo_content: '逾期未完成 #上线 #数据库',
    category_id: 'cat_work',
    todo_flag: true,
    status_id: 'st_doing',
    due_date: '2026-12-23',
    tags: ['#上线', '#数据库'],
    subtasks: [],
    transitions: [],
    archived_flag: false,
    deleted: 0,
    create_time: '2026-12-23 09:00:00',
    update_time: '2026-12-23 09:00:00',
    completed_time: ''
  },
  {
    memo_id: 'm2',
    memo_content: '过去日期但已完成 #上线',
    category_id: 'cat_work',
    todo_flag: true,
    status_id: 'st_done',
    due_date: '2026-12-22',
    tags: ['#上线'],
    subtasks: [],
    transitions: [],
    archived_flag: false,
    deleted: 0,
    create_time: '2026-12-22 10:00:00',
    update_time: '2026-12-22 12:00:00',
    completed_time: '2026-12-22 12:00:00'
  },
  {
    memo_id: 'm3',
    memo_content: '未排期待办',
    category_id: 'cat_work',
    todo_flag: true,
    status_id: 'st_todo',
    due_date: '',
    tags: [],
    subtasks: [],
    transitions: [],
    archived_flag: false,
    deleted: 0,
    create_time: '2026-12-25 08:00:00',
    update_time: '2026-12-25 08:00:00',
    completed_time: ''
  },
  {
    memo_id: 'm4',
    memo_content: '已归档任务 #归档标签',
    category_id: 'cat_work',
    todo_flag: true,
    status_id: 'st_todo',
    due_date: '2026-12-24',
    tags: ['#归档标签'],
    subtasks: [],
    transitions: [],
    archived_flag: true,
    deleted: 0,
    create_time: '2026-12-24 09:00:00',
    update_time: '2026-12-24 09:00:00',
    completed_time: ''
  },
  {
    memo_id: 'm5',
    memo_content: '回收站任务 #删除标签',
    category_id: 'cat_work',
    todo_flag: true,
    status_id: 'st_todo',
    due_date: '2026-12-25',
    tags: ['#删除标签'],
    subtasks: [],
    transitions: [],
    archived_flag: false,
    deleted: 1,
    create_time: '2026-12-25 09:00:00',
    update_time: '2026-12-25 09:00:00',
    completed_time: ''
  }
]

describe('memoHelpers', () => {
  it('flags only active non-terminal todos with due_date < today as overdue', () => {
    expect(isMemoOverdue(sampleMemos[0], statuses, '2026-12-25')).toBe(true)
    expect(isMemoOverdue(sampleMemos[1], statuses, '2026-12-25')).toBe(false)
    expect(isMemoOverdue(sampleMemos[2], statuses, '2026-12-25')).toBe(false)
    expect(isMemoOverdue(sampleMemos[3], statuses, '2026-12-25')).toBe(false)
    expect(isMemoOverdue(sampleMemos[4], statuses, '2026-12-25')).toBe(false)
  })

  it('excludes archived and trashed memos from week/month/heatmap and tags', () => {
    expect(filterActiveMemos(sampleMemos).map((m) => m.memo_id)).toEqual(['m1', 'm2', 'm3'])

    const week = buildWeekGrid(sampleMemos, 'due', '2026-12-25')
    const allWeekIds = week.flatMap((d) => d.items.map((m) => m.memo_id))
    expect(allWeekIds).toContain('m1')
    expect(allWeekIds).toContain('m2')
    expect(allWeekIds).not.toContain('m4')
    expect(allWeekIds).not.toContain('m5')

    const month = buildMonthGrid(sampleMemos, 'due', 2026, 12)
    const allMonthIds = month.flatMap((c) => c.items.map((m) => m.memo_id))
    expect(allMonthIds).not.toContain('m4')
    expect(allMonthIds).not.toContain('m5')

    const heat = buildHeatmap28(sampleMemos, '2026-12-25')
    expect(heat).toHaveLength(28)
    const dec25 = heat.find((h) => h.date === '2026-12-25')
    expect(dec25?.count).toBe(1) // only m3, excludes m5 (deleted)

    const tags = extractTagStats(sampleMemos)
    expect(tags).toEqual([
      { tag: '#上线', count: 2 },
      { tag: '#数据库', count: 1 }
    ])
  })

  it('returns only active non-terminal unscheduled todos', () => {
    const unscheduled = getUnscheduledTodos(sampleMemos, statuses)
    expect(unscheduled.map((m) => m.memo_id)).toEqual(['m3'])
  })
})
