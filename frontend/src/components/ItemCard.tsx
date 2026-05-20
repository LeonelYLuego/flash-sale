import { useState } from 'react'
import { Progress } from './ui/progress'
import { cn } from '../lib/utils'
import type { Item } from '../types'

interface ItemCardProps {
  item: Item
  onReserve: (itemId: string) => Promise<void>
}

export function ItemCard({ item, onReserve }: ItemCardProps) {
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState<string | null>(null)

  const pct = item.total_stock > 0
    ? Math.round((item.available / item.total_stock) * 100)
    : 0

  const handleReserve = async () => {
    setLoading(true)
    setError(null)
    try {
      await onReserve(item.id)
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to reserve item')
    } finally {
      setLoading(false)
    }
  }

  return (
    <div className="rounded-xl border border-gray-200 bg-white p-5 shadow-sm flex flex-col gap-3">
      <div className="flex items-center gap-3">
        <div className="flex h-10 w-10 items-center justify-center rounded-full bg-slate-800 text-white font-bold text-sm">
          {item.name[0]}
        </div>
        <span className="font-semibold text-gray-900">{item.name}</span>
      </div>

      <div className="space-y-1">
        <div className="flex justify-between text-xs text-gray-500">
          <span>Total Stock Meter</span>
          <span>{pct}%</span>
        </div>
        <Progress value={pct} />
        <p className="text-xs text-gray-600">
          {item.available} / {item.total_stock} Available
        </p>
      </div>

      {error && (
        <p className="text-xs text-red-600">{error}</p>
      )}

      <button
        onClick={handleReserve}
        disabled={item.available === 0 || loading}
        className={cn(
          'w-full rounded-lg py-2 text-sm font-medium transition-colors',
          item.available === 0
            ? 'bg-gray-100 text-gray-400 cursor-not-allowed'
            : 'bg-slate-800 text-white hover:bg-slate-700 disabled:opacity-60',
        )}
      >
        {item.available === 0 ? 'Out of Stock' : loading ? 'Reserving…' : 'Reserve Item'}
      </button>
    </div>
  )
}
