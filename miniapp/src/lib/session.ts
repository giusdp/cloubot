import type { Feed } from './queue'

export async function signIn(): Promise<Feed[]> {
  const initData = window.Telegram?.WebApp.initData
  if (!initData) throw new Error('Open the dashboard from the Telegram group.')

  const res = await fetch('/api/session', { method: 'POST', body: initData })
  if (res.status === 403) throw new Error('The dashboard is for members of the group.')
  if (!res.ok) throw new Error('Could not sign in. Try again in a bit.')
  return res.json()
}
