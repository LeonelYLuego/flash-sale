import { ReservationCard } from './ReservationCard'
import type { Reservation } from '../types'

interface ReservationSidebarProps {
  reservations: Reservation[]
  onRelease: (id: string) => Promise<void>
}

export function ReservationSidebar({ reservations, onRelease }: ReservationSidebarProps) {
  return (
    <aside className="flex flex-col gap-3">
      <h2 className="font-semibold text-gray-900 text-base">Your Reservations</h2>
      {reservations.length === 0 ? (
        <p className="text-sm text-gray-500">No active reservations.</p>
      ) : (
        reservations.map((res) => (
          <ReservationCard key={res.id} reservation={res} onRelease={onRelease} />
        ))
      )}
    </aside>
  )
}
