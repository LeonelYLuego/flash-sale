import { useState, useEffect, useCallback } from 'react'
import { v4 as uuidv4 } from 'uuid'
import { api, ApiError } from '../services/api'
import type { Reservation } from '../types'

interface UseReservationsResult {
  reservations: Reservation[]
  reserve: (itemId: string) => Promise<void>
  release: (id: string) => Promise<void>
  removeReservation: (id: string) => void
  conflictItem: string | null
  clearConflict: () => void
}

export function useReservations(sessionId: string | null): UseReservationsResult {
  const [reservations, setReservations] = useState<Reservation[]>([])
  const [conflictItem, setConflictItem] = useState<string | null>(null)

  useEffect(() => {
    if (!sessionId) return
    api
      .listReservations(sessionId)
      .then(({ reservations }) => setReservations(reservations))
      .catch(() => {/* non-critical restore */})
  }, [sessionId])

  const removeReservation = useCallback((id: string) => {
    setReservations((prev) => prev.filter((r) => r.id !== id))
  }, [])

  const reserve = useCallback(async (itemId: string) => {
    if (!sessionId) throw new Error('No session')
    const key = uuidv4()
    const res = await api.createReservation(sessionId, itemId, key)
    setReservations((prev) => [...prev, res])
  }, [sessionId])

  const release = useCallback(async (id: string) => {
    if (!sessionId) throw new Error('No session')
    await api.releaseReservation(sessionId, id)
    removeReservation(id)
  }, [sessionId, removeReservation])

  const handleReserve = useCallback(async (itemId: string) => {
    try {
      await reserve(itemId)
    } catch (err) {
      if (err instanceof ApiError) {
        if (err.code === 'insufficient_stock') {
          setConflictItem(itemId)
          return
        }
        if (err.code === 'duplicate_active_reservation') {
          // User already holds this item — second click is a no-op
          return
        }
      }
      throw err
    }
  }, [reserve])

  return {
    reservations,
    reserve: handleReserve,
    release,
    removeReservation,
    conflictItem,
    clearConflict: () => setConflictItem(null),
  }
}
