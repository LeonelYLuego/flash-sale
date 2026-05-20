import { useState } from 'react'
import { CountdownTimer } from './CountdownTimer'
import { useCountdown } from '../hooks/useCountdown'
import type { Reservation } from '../types'

interface ReservationCardProps {
  reservation: Reservation
  onRelease: (id: string) => Promise<void>
}

export function ReservationCard({ reservation, onRelease }: ReservationCardProps) {
  const [loading, setLoading] = useState(false)
  const { colorState } = useCountdown(reservation.expires_at)

  if (colorState === 'expired') return null

  const handleRelease = async () => {
    setLoading(true)
    try {
      await onRelease(reservation.id)
    } finally {
      setLoading(false)
    }
  }

  return (
    <div className="rounded-lg border border-gray-200 bg-white p-4 shadow-sm">
      <div className="flex justify-between items-start mb-2">
        <span className="font-semibold text-sm text-gray-900">{reservation.item_name}</span>
        <span className="text-xs text-gray-400 font-mono">{reservation.display_id}</span>
      </div>
      <div className="flex items-center justify-between mb-2">
        <span className="text-xs text-gray-500">Countdown</span>
        <CountdownTimer expiresAt={reservation.expires_at} />
      </div>
      <p className="text-xs text-gray-500 mb-3">1 Unit Held</p>
      <button
        onClick={handleRelease}
        disabled={loading}
        className="w-full rounded-md border border-gray-300 py-1.5 text-xs font-medium hover:bg-gray-50 disabled:opacity-50"
      >
        {loading ? 'Releasing…' : 'Release'}
      </button>
    </div>
  )
}
