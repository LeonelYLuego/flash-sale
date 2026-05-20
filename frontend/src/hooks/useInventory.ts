import { useState, useEffect, useCallback } from 'react'
import { api } from '../services/api'
import type { Item } from '../types'

interface UseInventoryResult {
  items: Item[]
  loading: boolean
  error: Error | null
  refetch: () => void
  updateItem: (id: string, patch: Partial<Item>) => void
}

export function useInventory(sessionId: string | null): UseInventoryResult {
  const [items, setItems] = useState<Item[]>([])
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState<Error | null>(null)

  const fetchItems = useCallback(() => {
    if (!sessionId) return

    setLoading(true)
    setError(null)
    api
      .listItems(sessionId)
      .then(({ items }) => setItems(items))
      .catch((err) => setError(err instanceof Error ? err : new Error(String(err))))
      .finally(() => setLoading(false))
  }, [sessionId])

  useEffect(() => {
    fetchItems()
  }, [fetchItems])

  const updateItem = useCallback((id: string, patch: Partial<Item>) => {
    setItems((prev) =>
      prev.map((item) => {
        if (item.id !== id) return item
        const updated = { ...item, ...patch }
        updated.available = updated.total_stock - updated.reserved_count
        return updated
      }),
    )
  }, [])

  return { items, loading, error, refetch: fetchItems, updateItem }
}
