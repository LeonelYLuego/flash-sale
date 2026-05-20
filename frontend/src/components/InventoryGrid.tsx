import { ItemCard } from './ItemCard'
import type { Item } from '../types'

interface InventoryGridProps {
  items: Item[]
  loading: boolean
  error: Error | null
  onReserve: (itemId: string) => Promise<void>
}

function SkeletonCard() {
  return (
    <div className="rounded-xl border border-gray-200 bg-white p-5 shadow-sm animate-pulse">
      <div className="flex items-center gap-3 mb-3">
        <div className="h-10 w-10 rounded-full bg-gray-200" />
        <div className="h-4 w-32 rounded bg-gray-200" />
      </div>
      <div className="space-y-2">
        <div className="h-2 rounded bg-gray-200" />
        <div className="h-3 w-24 rounded bg-gray-200" />
      </div>
      <div className="mt-3 h-9 rounded-lg bg-gray-200" />
    </div>
  )
}

export function InventoryGrid({ items, loading, error, onReserve }: InventoryGridProps) {
  if (error) {
    return (
      <div className="rounded-lg border border-red-200 bg-red-50 p-4 text-red-700 text-sm">
        Failed to load inventory: {error.message}
      </div>
    )
  }

  if (loading) {
    return (
      <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-3">
        {Array.from({ length: 6 }).map((_, i) => (
          <SkeletonCard key={i} />
        ))}
      </div>
    )
  }

  if (items.length === 0) {
    return (
      <p className="text-center text-gray-500 py-12">No items available.</p>
    )
  }

  return (
    <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-3">
      {items.map((item) => (
        <ItemCard key={item.id} item={item} onReserve={onReserve} />
      ))}
    </div>
  )
}
