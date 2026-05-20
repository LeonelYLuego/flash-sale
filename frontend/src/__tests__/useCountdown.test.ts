import { describe, it, expect, beforeEach, afterEach, vi } from 'vitest'
import { renderHook, act } from '@testing-library/react'
import { useCountdown } from '../hooks/useCountdown'

function futureISO(seconds: number): string {
  return new Date(Date.now() + seconds * 1000).toISOString()
}

describe('useCountdown', () => {
  beforeEach(() => {
    vi.useFakeTimers()
  })

  afterEach(() => {
    vi.useRealTimers()
  })

  it('starts with approximately 60 seconds remaining', () => {
    const expiresAt = futureISO(60)
    const { result } = renderHook(() => useCountdown(expiresAt))
    expect(result.current.remaining).toBeCloseTo(60, 0)
  })

  it('decrements by 1 each second', () => {
    const expiresAt = futureISO(60)
    const { result } = renderHook(() => useCountdown(expiresAt))
    const initial = result.current.remaining
    act(() => { vi.advanceTimersByTime(1000) })
    expect(result.current.remaining).toBeCloseTo(initial - 1, 0)
  })

  it('colorState is amber when remaining > 10', () => {
    const expiresAt = futureISO(30)
    const { result } = renderHook(() => useCountdown(expiresAt))
    expect(result.current.colorState).toBe('amber')
  })

  it('colorState is red when remaining <= 10', () => {
    const expiresAt = futureISO(10)
    const { result } = renderHook(() => useCountdown(expiresAt))
    expect(result.current.colorState).toBe('red')
  })

  it('colorState is expired when remaining reaches 0', () => {
    const expiresAt = futureISO(1)
    const { result } = renderHook(() => useCountdown(expiresAt))
    act(() => { vi.advanceTimersByTime(2000) })
    expect(result.current.colorState).toBe('expired')
    expect(result.current.remaining).toBe(0)
  })

  it('cleans up interval on unmount', () => {
    const clearIntervalSpy = vi.spyOn(globalThis, 'clearInterval')
    const expiresAt = futureISO(60)
    const { unmount } = renderHook(() => useCountdown(expiresAt))
    unmount()
    expect(clearIntervalSpy).toHaveBeenCalled()
    clearIntervalSpy.mockRestore()
  })
})
