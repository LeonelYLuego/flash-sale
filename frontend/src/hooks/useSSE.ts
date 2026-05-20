import { useEffect, useState, useRef } from 'react'

interface UseSSEOptions {
  onConnect?: () => void
  onInventoryUpdate: (data: string) => void
  onReservationEvent: (type: 'expired' | 'released', data: string) => void
}

interface UseSSEResult {
  connected: boolean
}

export function useSSE(sessionId: string | null, options: UseSSEOptions): UseSSEResult {
  const [connected, setConnected] = useState(false)
  const optionsRef = useRef(options)
  optionsRef.current = options

  useEffect(() => {
    if (!sessionId) return

    const es = new EventSource(`/api/v1/events?session_id=${sessionId}`, {
      withCredentials: false,
    })

    es.onopen = () => {
      setConnected(true)
      optionsRef.current.onConnect?.()
    }
    es.onerror = () => setConnected(false)

    es.addEventListener('inventory-updated', (e) => {
      optionsRef.current.onInventoryUpdate((e as MessageEvent).data)
    })

    es.addEventListener('reservation-expired', (e) => {
      optionsRef.current.onReservationEvent('expired', (e as MessageEvent).data)
    })

    es.addEventListener('reservation-released', (e) => {
      optionsRef.current.onReservationEvent('released', (e as MessageEvent).data)
    })

    return () => {
      es.close()
      setConnected(false)
    }
  }, [sessionId])

  return { connected }
}
