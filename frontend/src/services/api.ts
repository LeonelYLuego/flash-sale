import type {
  Session,
  Item,
  Reservation,
  ReleaseResponse,
  ErrorResponse,
} from '../types'

const BASE = '/api/v1'

export class ApiError extends Error {
  code: string

  constructor(code: string, message: string) {
    super(message)
    this.name = 'ApiError'
    this.code = code
  }
}

async function request<T>(
  path: string,
  sessionId: string | null,
  options: RequestInit = {},
): Promise<T> {
  const headers: Record<string, string> = {
    'Content-Type': 'application/json',
    ...(options.headers as Record<string, string>),
  }
  if (sessionId) {
    headers['X-Session-ID'] = sessionId
  }

  const res = await fetch(`${BASE}${path}`, { ...options, headers })

  if (!res.ok) {
    let err: ErrorResponse = { code: 'unknown_error', message: res.statusText }
    try {
      err = await res.json()
    } catch {
      // ignore parse failure
    }
    throw new ApiError(err.code, err.message)
  }

  if (res.status === 204) return undefined as T
  return res.json() as Promise<T>
}

export const api = {
  createSession(): Promise<Session> {
    return request<Session>('/sessions', null, { method: 'POST' })
  },

  listItems(sessionId: string): Promise<{ items: Item[] }> {
    return request<{ items: Item[] }>('/items', sessionId)
  },

  listReservations(sessionId: string): Promise<{ reservations: Reservation[] }> {
    return request<{ reservations: Reservation[] }>('/reservations', sessionId)
  },

  createReservation(
    sessionId: string,
    itemId: string,
    idempotencyKey: string,
  ): Promise<Reservation> {
    return request<Reservation>('/reservations', sessionId, {
      method: 'POST',
      headers: { 'Idempotency-Key': idempotencyKey },
      body: JSON.stringify({ item_id: itemId }),
    })
  },

  releaseReservation(sessionId: string, id: string): Promise<ReleaseResponse> {
    return request<ReleaseResponse>(`/reservations/${id}`, sessionId, {
      method: 'DELETE',
    })
  },
}
