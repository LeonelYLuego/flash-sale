interface StatusIndicatorProps {
  connected: boolean
}

export function StatusIndicator({ connected }: StatusIndicatorProps) {
  return (
    <span className="flex items-center gap-1.5 text-sm font-medium">
      <span
        className={`h-2 w-2 rounded-full ${connected ? 'bg-green-500' : 'bg-red-500'}`}
      />
      Status: {connected ? 'Live' : 'Offline'}
    </span>
  )
}
