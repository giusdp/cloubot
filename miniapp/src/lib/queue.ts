export interface Feed {
  name: string
  title: string
}

export interface QueueItem {
  id: string
  title: string
  year: number
  season?: string
  episodeTitle?: string
  status: string
  state: string
  message?: string
  size: number
  sizeLeft: number
  progress: number
  secondsLeft: number
  posterUrl?: string
  stillUrl?: string
  episodes?: number
  downloads?: QueueItem[]
}

const stateLabels: Record<string, string> = {
  importPending: 'Waiting to import',
  failedPending: 'Failed',
}

export function formatState(state: string): string {
  if (state in stateLabels) return stateLabels[state]
  const words = state.replace(/[A-Z]/g, ' $&').toLowerCase()
  return words.charAt(0).toUpperCase() + words.slice(1)
}

export function formatDuration(total: number): string {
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

function byId(items: QueueItem[]): Map<string, QueueItem> {
  return new Map(items.flatMap((item) => [item, ...(item.downloads ?? [])]).map((item) => [item.id, item]))
}

export function change(prev: QueueItem[], next: QueueItem[]): 'success' | 'warning' | undefined {
  const before = byId(prev)
  let result: 'success' | undefined
  for (const item of byId(next).values()) {
    const was = before.get(item.id)
    if (!was) continue
    if (item.message && !was.message) return 'warning'
    if (item.progress >= 1 && was.progress < 1) result = 'success'
  }
  return result
}
