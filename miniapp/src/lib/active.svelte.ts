import { createSubscriber } from 'svelte/reactivity'

const webApp = window.Telegram?.WebApp

const subscribe = createSubscriber((update) => {
  document.addEventListener('visibilitychange', update)
  webApp?.onEvent('activated', update)
  webApp?.onEvent('deactivated', update)
  return () => {
    document.removeEventListener('visibilitychange', update)
    webApp?.offEvent('activated', update)
    webApp?.offEvent('deactivated', update)
  }
})

// Telegram keeps a minimised mini app's page visible, so visibility alone misses it.
export function isActive(): boolean {
  subscribe()
  return document.visibilityState === 'visible' && (webApp?.isActive ?? true)
}
