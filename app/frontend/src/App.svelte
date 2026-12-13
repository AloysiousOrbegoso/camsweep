<script lang="ts">
  import { onMount } from 'svelte'
  import { backend, onProgress } from './lib/backend'
  import type { NetworkInfo, Progress, ScanResult } from './lib/types'
  import About from './screens/About.svelte'
  import Home from './screens/Home.svelte'
  import Next from './screens/Next.svelte'
  import Results from './screens/Results.svelte'
  import Scanning from './screens/Scanning.svelte'

  type Screen = 'home' | 'scanning' | 'results' | 'next' | 'about'

  let screen = $state<Screen>('home')
  let network = $state<NetworkInfo | null>(null)
  let results = $state<ScanResult | null>(null)
  let progress = $state<Progress | null>(null)
  let tab = $state<'network' | 'wifi'>('network')
  let wifiOnly = $state(false)
  let cancelling = $state(false)
  let message = $state('')

  let flagged = $derived((results?.view.network?.flagged ?? 0) + (results?.view.wifi?.flagged ?? 0))

  async function refresh() {
    try {
      network = await backend().Network()
    } catch (e) {
      message = `Could not read the network settings: ${e}`
    }
  }

  onMount(() => {
    const stop = onProgress((p) => (progress = p))
    refresh()
    return stop
  })

  function show(next: Screen) {
    message = ''
    screen = next
    if (next === 'home') refresh()
  }

  async function scan(onlyWifi: boolean) {
    message = ''
    progress = null
    wifiOnly = onlyWifi
    cancelling = false
    screen = 'scanning'
    try {
      const out = onlyWifi ? await backend().ScanWifi() : await backend().ScanNetwork()
      if (out.cancelled) {
        show('home')
        message = 'Scan cancelled. Nothing new was recorded.'
        return
      }
      results = out
      tab = onlyWifi ? 'wifi' : 'network'
      screen = 'results'
    } catch (e) {
      show('home')
      message = `The scan failed: ${e}`
    }
  }

  function cancel() {
    cancelling = true
    backend().Cancel()
  }
</script>

<header>
  <span class="brand">CamSweep</span>
  {#if screen !== 'scanning'}
    <nav aria-label="Main">
      <button class="link" aria-current={screen === 'home' ? 'page' : undefined} onclick={() => show('home')}>
        Home
      </button>
      {#if results}
        <button class="link" aria-current={screen === 'results' ? 'page' : undefined} onclick={() => show('results')}>
          Results
        </button>
      {/if}
      <button class="link" aria-current={screen === 'next' ? 'page' : undefined} onclick={() => show('next')}>
        What to do next
      </button>
      <button class="link" aria-current={screen === 'about' ? 'page' : undefined} onclick={() => show('about')}>
        About
      </button>
    </nav>
  {/if}
</header>

<main>
  <p class="status" role="status">{message}</p>

  {#if screen === 'home'}
    <Home {network} onscan={() => scan(false)} onwifi={() => scan(true)} />
  {:else if screen === 'scanning'}
    <Scanning {progress} {wifiOnly} {cancelling} oncancel={cancel} />
  {:else if screen === 'results' && results}
    <Results {results} bind:tab onnext={() => show('next')} />
  {:else if screen === 'next'}
    <Next {flagged} />
  {:else if screen === 'about'}
    <About />
  {/if}
</main>
