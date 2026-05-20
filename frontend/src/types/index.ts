export interface Session {
  id: string
  created_at: string
}

export interface Item {
  id: string
  name: string
  total_stock: number
  reserved_count: number
  available: number
}

export interface Reservation {
  id: string
  display_id: string
  item_id: string
  item_name: string
  session_id: string
  quantity: number
  status: 'active' | 'released' | 'expired'
  created_at: string
  expires_at: string
}

export interface CreateReservationRequest {
  item_id: string
}

export interface ReleaseResponse {
  reservation_id: string
  released: boolean
  already_terminal: boolean
}

export interface ErrorResponse {
  code: string
  message: string
  details?: Record<string, unknown>
}

export interface SSEInventoryUpdatedEvent {
  item_id: string
  available?: number
  total_stock?: number
}

export interface SSEReservationEvent {
  reservation_id: string
  item_id?: string
}
