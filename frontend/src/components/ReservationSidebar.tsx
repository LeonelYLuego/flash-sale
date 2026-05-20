import type { Reservation } from '../types'

interface ReservationSidebarProps {
  reservations: Reservation[]
  onRelease: (id: string) => Promise<void>
}

export function ReservationSidebar({ reservations, onRelease }: ReservationSidebarProps) {
  return (
    <aside className="flex flex-col gap-3">
      <h2 className="font-semibold text-gray-900">Your Reservations</h2>
      {reservations.length === 0 ? (
        <p className="text-sm text-gray-500">No active reservations.</p>
      ) : (
        reservations.map((res) => (
          <div key={res.id} className="rounded-lg border border-gray-200 bg-white p-4 shadow-sm">
            <div className="flex justify-between items-center mb-1">
              <span className="font-medium text-sm">{res.item_name}</span>
              <span className="text-xs text-gray-400">{res.display_id}</span>
            </div>
            <p className="text-xs text-gray-500 mb-2">1 Unit Held</p>
            <button
              onClick={() => onRelease(res.id)}
              className="w-full text-xs rounded py-1.5 border border-gray-300 hover:bg-gray-50"
            >
              Release
            </button>
          </div>
        ))
      )}
    </aside>
  )
}
