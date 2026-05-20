import { useState, useEffect } from 'react'

type ColorState = 'amber' | 'red' | 'expired'

interface UseCountdownResult {
  remaining: number
  colorState: ColorState
}

function computeRemaining(expiresAt: string): number {
  return Math.max(0, (new Date(expiresAt).getTime() - Date.now()) / 1000)
}

function toColorState(remaining: number): ColorState {
  if (remaining <= 0) return 'expired'
  if (remaining <= 10) return 'red'
  return 'amber'
}

export function useCountdown(expiresAt: string): UseCountdownResult {
  const [remaining, setRemaining] = useState(() => computeRemaining(expiresAt))

  useEffect(() => {
    setRemaining(computeRemaining(expiresAt))

    const id = setInterval(() => {
      setRemaining(computeRemaining(expiresAt))
    }, 1000)

    return () => clearInterval(id)
  }, [expiresAt])

  return { remaining, colorState: toColorState(remaining) }
}
