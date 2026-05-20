import { useState, useEffect } from 'react'
import { api } from '../services/api'

const SESSION_KEY = 'session_id'

interface UseSessionResult {
  sessionId: string | null
  loading: boolean
  error: Error | null
  clear: () => void
}

export function useSession(): UseSessionResult {
  const [sessionId, setSessionId] = useState<string | null>(
    () => localStorage.getItem(SESSION_KEY),
  )
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState<Error | null>(null)

  useEffect(() => {
    if (sessionId) return

    setLoading(true)
    api
      .createSession()
      .then((session) => {
        localStorage.setItem(SESSION_KEY, session.id)
        setSessionId(session.id)
      })
      .catch((err) => setError(err instanceof Error ? err : new Error(String(err))))
      .finally(() => setLoading(false))
  }, [sessionId])

  const clear = () => {
    localStorage.removeItem(SESSION_KEY)
    setSessionId(null)
  }

  return { sessionId, loading, error, clear }
}
