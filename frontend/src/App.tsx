import './index.css'
import { useSession } from './hooks/useSession'
import { useInventory } from './hooks/useInventory'
import { useReservations } from './hooks/useReservations'
import { useSSE } from './hooks/useSSE'
import { StatusIndicator } from './components/StatusIndicator'
import { InventoryGrid } from './components/InventoryGrid'
import { ReservationSidebar } from './components/ReservationSidebar'
import { ConflictToast } from './components/ConflictToast'
import type { SSEInventoryUpdatedEvent } from './types'

export default function App() {
  const { sessionId } = useSession()
  const { items, loading, error, refetch } = useInventory(sessionId)
  const { reservations, reserve, release, conflictItem, clearConflict } = useReservations(sessionId)

  const { connected } = useSSE(sessionId, {
    onInventoryUpdate: (data) => {
      try {
        const event: SSEInventoryUpdatedEvent = JSON.parse(data)
        if (event.item_id) {
          refetch()
        }
      } catch {
        refetch()
      }
    },
    onReservationEvent: (type, data) => {
      try {
        const { reservation_id } = JSON.parse(data)
        if (type === 'expired' || type === 'released') {
          // Remove from local state
          // useReservations handles this via its own SSE integration in full impl
          // For now refetch items to update stock counts
          refetch()
          // Remove expired reservation from sidebar
          void reservation_id
        }
      } catch {
        refetch()
      }
    },
  })

  const conflictItemName = conflictItem
    ? (items.find((i) => i.id === conflictItem)?.name ?? 'this item')
    : null

  return (
    <div className="min-h-screen bg-gray-50">
      {conflictItemName && (
        <ConflictToast itemName={conflictItemName} onDismiss={clearConflict} />
      )}

      <header className="border-b border-gray-200 bg-white px-6 py-4">
        <div className="mx-auto max-w-6xl flex items-center justify-between">
          <h1 className="text-xl font-bold text-gray-900">Atomic Inventory</h1>
          <div className="flex items-center gap-4">
            <StatusIndicator connected={connected} />
            <button
              onClick={refetch}
              className="rounded-md border border-gray-300 px-3 py-1.5 text-sm hover:bg-gray-50"
            >
              Refresh
            </button>
          </div>
        </div>
      </header>

      <main className="mx-auto max-w-6xl px-6 py-6 flex gap-6">
        <div className="flex-1">
          <InventoryGrid
            items={items}
            loading={loading}
            error={error}
            onReserve={reserve}
          />
        </div>
        <div className="w-72 shrink-0">
          <ReservationSidebar reservations={reservations} onRelease={release} />
        </div>
      </main>
    </div>
  )
}
