import { useEffect } from 'react'

interface ConflictToastProps {
  itemName: string
  onDismiss: () => void
}

export function ConflictToast({ itemName, onDismiss }: ConflictToastProps) {
  useEffect(() => {
    const timer = setTimeout(onDismiss, 5000)
    return () => clearTimeout(timer)
  }, [onDismiss])

  return (
    <div className="fixed top-4 left-1/2 -translate-x-1/2 z-50 flex items-start gap-3 rounded-lg border border-red-200 bg-red-50 px-4 py-3 shadow-lg min-w-72">
      <div className="flex-1">
        <p className="font-semibold text-red-800 text-sm">Item Taken</p>
        <p className="text-red-700 text-xs mt-0.5">
          Sorry, the {itemName} was just reserved by another user.
        </p>
      </div>
      <button onClick={onDismiss} className="text-red-400 hover:text-red-600 text-xs">
        ✕
      </button>
    </div>
  )
}
