import { describe, it, expect } from 'vitest'
import { ICON_CATALOG, ICON_GROUPS, searchIcons, resolveIconComponent } from './icons'

describe('ICON_CATALOG', () => {
  it('provides at least 64 icons across all 4 Chinese groups', () => {
    expect(ICON_CATALOG.length).toBeGreaterThanOrEqual(64)
    expect(ICON_GROUPS).toEqual(['全部', '工作', '笔记', '生活', '标记'])
    for (const g of ['工作', '笔记', '生活', '标记']) {
      expect(ICON_CATALOG.filter((i) => i.group === g).length).toBeGreaterThanOrEqual(12)
    }
  })

  it('finds icons by Chinese keyword and group filter', () => {
    const devIcons = searchIcons('代码', '全部')
    expect(devIcons.some((i) => i.id === 'code')).toBe(true)

    const shopIcons = searchIcons('买菜', '生活')
    expect(shopIcons.some((i) => i.id === 'shopping-cart')).toBe(true)

    const wrongGroup = searchIcons('买菜', '工作')
    expect(wrongGroup.length).toBe(0)
  })

  it('falls back gracefully for unknown icon ids', () => {
    const comp = resolveIconComponent('non-existent-icon-xyz')
    expect(comp).toBeTruthy()
  })
})
