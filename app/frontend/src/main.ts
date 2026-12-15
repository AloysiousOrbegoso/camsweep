import { mount } from 'svelte'
import '@fontsource/geist-sans/latin-400.css'
import '@fontsource/geist-sans/latin-600.css'
import '@fontsource/geist-mono/latin-400.css'
import App from './App.svelte'
import './app.css'

async function start() {
  // In the dev server only, `?demo=…` stands in for the Go side so each screen
  // can be checked in a browser. Production builds drop this block.
  if (import.meta.env.DEV && new URLSearchParams(location.search).has('demo')) {
    ;(await import('./lib/demo')).install()
  }
  mount(App, { target: document.getElementById('app')! })
}

start()
