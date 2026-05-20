import { describe, it, expect, vi, beforeEach } from 'vitest'
import { render, screen, fireEvent, waitFor } from '@testing-library/react'
import { ItemCard } from '../components/ItemCard'

const mockItem = {
  id: 'item-uuid-1234',
  name: 'Vintage Camera',
  total_stock: 20,
  reserved_count: 5,
  available: 15,
}

describe('ItemCard — reserve happy path', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  it('renders Reserve Item button when available > 0', () => {
    const onReserve = vi.fn(() => Promise.resolve())
    render(<ItemCard item={mockItem} onReserve={onReserve} />)
    expect(screen.getByRole('button', { name: /reserve item/i })).toBeInTheDocument()
  })

  it('calls onReserve with item id when button clicked', async () => {
    const onReserve = vi.fn(() => Promise.resolve())
    render(<ItemCard item={mockItem} onReserve={onReserve} />)

    fireEvent.click(screen.getByRole('button', { name: /reserve item/i }))

    await waitFor(() => {
      expect(onReserve).toHaveBeenCalledOnce()
      expect(onReserve).toHaveBeenCalledWith(mockItem.id)
    })
  })

  it('shows loading state during request', async () => {
    let resolve!: () => void
    const onReserve = vi.fn(
      () => new Promise<void>((r) => { resolve = r }),
    )
    render(<ItemCard item={mockItem} onReserve={onReserve} />)

    fireEvent.click(screen.getByRole('button', { name: /reserve item/i }))

    await waitFor(() => {
      expect(screen.getByRole('button')).toBeDisabled()
    })

    resolve()
  })
})
