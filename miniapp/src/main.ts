import { mount } from 'svelte'
import './app.css'
import App from './App.svelte'

window.Telegram?.WebApp.ready()
window.Telegram?.WebApp.expand()

const app = mount(App, {
  target: document.getElementById('app')!,
})

export default app
