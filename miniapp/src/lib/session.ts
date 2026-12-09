export async function signIn(): Promise<void> {
  const initData = window.Telegram?.WebApp.initData
  if (!initData) throw new Error('Open the dashboard from the Telegram group.')

  const res = await fetch('/api/session', { method: 'POST', body: initData })
  if (res.status === 403) throw new Error('The dashboard is for members of the group.')
  if (!res.ok) throw new Error('Could not sign in. Try again in a bit.')
}
