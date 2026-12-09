export interface QueueItem {
  id: number
  title: string
  year: number
  episode?: string
  status: string
  state: string
  message?: string
  size: number
  sizeLeft: number
  progress: number
  // Go time.Duration, in nanoseconds.
  timeLeft: number
  posterUrl?: string
}

export function formatDuration(ns: number): string {
  const total = Math.round(ns / 1e9)
  const h = Math.floor(total / 3600)
  const m = Math.floor((total % 3600) / 60)
  const s = total % 60
  if (h > 0) return `${h}h ${m}m`
  if (m > 0) return `${m}m ${s}s`
  return `${s}s`
}

const units = ['B', 'KB', 'MB', 'GB', 'TB']

export function formatBytes(bytes: number): string {
  let value = bytes
  let unit = 0
  while (value >= 1000 && unit < units.length - 1) {
    value /= 1000
    unit++
  }
  return `${value.toFixed(unit === 0 ? 0 : 1)} ${units[unit]}`
}
