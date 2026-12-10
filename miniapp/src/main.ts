import { mount } from 'svelte'
import './app.css'
import App from './App.svelte'

const webApp = window.Telegram?.WebApp
webApp?.ready()
webApp?.expand()
webApp?.disableVerticalSwipes()
webApp?.setHeaderColor('bg_color')

const app = mount(App, {
  target: document.getElementById('app')!,
})

export default app
