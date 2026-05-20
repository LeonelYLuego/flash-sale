import { useCountdown } from '../hooks/useCountdown'
import { cn } from '../lib/utils'

interface CountdownTimerProps {
  expiresAt: string
}

function formatTime(seconds: number): string {
  const m = Math.floor(seconds / 60)
  const s = Math.floor(seconds % 60)
  return `${String(m).padStart(2, '0')}:${String(s).padStart(2, '0')}`
}

export function CountdownTimer({ expiresAt }: CountdownTimerProps) {
  const { remaining, colorState } = useCountdown(expiresAt)

  if (colorState === 'expired') {
    return <span className="text-xs font-mono text-gray-400">Expired</span>
  }

  return (
    <span
      className={cn(
        'font-mono text-sm font-semibold',
        colorState === 'amber' && 'text-amber-500',
        colorState === 'red' && 'text-red-500',
      )}
    >
      {formatTime(remaining)}
    </span>
  )
}
