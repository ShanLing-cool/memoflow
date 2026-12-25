export interface KeyEventLike {
  key: string
  code: string
  ctrlKey: boolean
  altKey: boolean
  shiftKey: boolean
}

export type HotkeyCaptureResult =
  | { action: 'ignore' }
  | { action: 'cancel' }
  | { action: 'error'; message: string }
  | { action: 'recorded'; hotkey: string }

const MODIFIER_CODES = new Set([
  'ControlLeft',
  'ControlRight',
  'AltLeft',
  'AltRight',
  'ShiftLeft',
  'ShiftRight',
  'MetaLeft',
  'MetaRight'
])

function resolvePhysicalMainKey(code: string, fallbackKey: string): string | null {
  if (code === 'Space') return 'Space'
  if (/^Key[A-Z]$/.test(code)) return code.slice(3)
  if (/^Digit[0-9]$/.test(code)) return code.slice(5)
  if (/^F([1-9]|1[0-2])$/.test(code)) return code
  if (code === 'Enter' || code === 'NumpadEnter') return 'Enter'
  if (code === 'Tab') return 'Tab'
  if (code === 'Insert') return 'Insert'
  if (code === 'Home') return 'Home'
  if (code === 'End') return 'End'

  // Fallback for synthetic environments without KeyboardEvent.code
  if (fallbackKey === ' ') return 'Space'
  if (/^[a-zA-Z0-9]$/.test(fallbackKey)) return fallbackKey.toUpperCase()
  if (/^F([1-9]|1[0-2])$/i.test(fallbackKey)) return fallbackKey.toUpperCase()
  return null
}

export function captureHotkeyEvent(ev: KeyEventLike): HotkeyCaptureResult {
  if (ev.code === 'Escape' || ev.key === 'Escape') {
    return { action: 'cancel' }
  }
  if (MODIFIER_CODES.has(ev.code) || ['Control', 'Alt', 'Shift', 'Meta'].includes(ev.key)) {
    return { action: 'ignore' }
  }

  const mods: string[] = []
  if (ev.ctrlKey) mods.push('Ctrl')
  if (ev.altKey) mods.push('Alt')
  if (ev.shiftKey) mods.push('Shift')

  if (mods.length === 0) {
    return { action: 'error', message: '请至少按住 Ctrl、Alt 或 Shift 组合键' }
  }

  const mainKey = resolvePhysicalMainKey(ev.code, ev.key)
  if (!mainKey) {
    return { action: 'error', message: '不支持该按键，请改用字母、数字、空格或 F1-F12' }
  }

  return { action: 'recorded', hotkey: [...mods, mainKey].join('+') }
}
