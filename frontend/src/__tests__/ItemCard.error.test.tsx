import { describe, it, expect, vi, beforeEach } from 'vitest'
import { render, screen, fireEvent, waitFor } from '@testing-library/react'
import { ItemCard } from '../components/ItemCard'
import { ApiError } from '../services/api'

const mockItem = {
  id: 'item-uuid-1234',
  name: 'Vintage Camera',
  total_stock: 20,
  reserved_count: 19,
  available: 1,
}

describe('ItemCard — error state (insufficient stock)', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  it('displays error message when reserve fails with insufficient_stock', async () => {
    const onReserve = vi
      .fn()
      .mockRejectedValue(new ApiError('insufficient_stock', 'No available units for this item'))

    render(<ItemCard item={mockItem} onReserve={onReserve} />)
    fireEvent.click(screen.getByRole('button', { name: /reserve item/i }))

    await waitFor(() => {
      expect(screen.getByText(/no available units/i)).toBeInTheDocument()
    })
  })

  it('re-enables button after failure', async () => {
    const onReserve = vi
      .fn()
      .mockRejectedValue(new ApiError('insufficient_stock', 'No available units for this item'))

    render(<ItemCard item={mockItem} onReserve={onReserve} />)
    fireEvent.click(screen.getByRole('button', { name: /reserve item/i }))

    await waitFor(() => {
      expect(screen.getByRole('button', { name: /reserve item/i })).not.toBeDisabled()
    })
  })

  it('shows Out of Stock button when available = 0', () => {
    const item = { ...mockItem, available: 0 }
    render(<ItemCard item={item} onReserve={vi.fn()} />)
    expect(screen.getByRole('button', { name: /out of stock/i })).toBeDisabled()
  })
})
