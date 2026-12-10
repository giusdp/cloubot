import { mount } from 'svelte'
import './app.css'
import App from './App.svelte'

const webApp = window.Telegram?.WebApp
webApp?.ready()
webApp?.expand()
webApp?.disableVerticalSwipes()
webApp?.setHeaderColor('secondary_bg_color')
webApp?.setBackgroundColor('secondary_bg_color')

function followColorScheme() {
  document.documentElement.classList.toggle('dark', webApp?.colorScheme === 'dark')
}
followColorScheme()
webApp?.onEvent('themeChanged', followColorScheme)

const app = mount(App, {
  target: document.getElementById('app')!,
})

export default app
