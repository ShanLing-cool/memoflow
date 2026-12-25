import { describe, it, expect } from 'vitest'
import { captureHotkeyEvent } from './hotkeyRecorder'

describe('captureHotkeyEvent', () => {
  it('cancels cleanly when Escape is pressed without modifiers', () => {
    const res = captureHotkeyEvent({ key: 'Escape', code: 'Escape', ctrlKey: false, altKey: false, shiftKey: false })
    expect(res).toEqual({ action: 'cancel' })
  })

  it('uses physical key code so Shift+1 and Chinese IME Process still record properly', () => {
    const shiftDigit = captureHotkeyEvent({
      key: '!',
      code: 'Digit1',
      ctrlKey: false,
      altKey: false,
      shiftKey: true
    })
    expect(shiftDigit).toEqual({ action: 'recorded', hotkey: 'Shift+1' })

    const imeKey = captureHotkeyEvent({
      key: 'Process',
      code: 'KeyM',
      ctrlKey: true,
      altKey: false,
      shiftKey: true
    })
    expect(imeKey).toEqual({ action: 'recorded', hotkey: 'Ctrl+Shift+M' })

    const altSpace = captureHotkeyEvent({
      key: ' ',
      code: 'Space',
      ctrlKey: false,
      altKey: true,
      shiftKey: false
    })
    expect(altSpace).toEqual({ action: 'recorded', hotkey: 'Alt+Space' })
  })

  it('rejects single keys without modifiers', () => {
    const res = captureHotkeyEvent({ key: 'a', code: 'KeyA', ctrlKey: false, altKey: false, shiftKey: false })
    expect(res.action).toBe('error')
  })
})
