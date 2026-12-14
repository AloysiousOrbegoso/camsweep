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
  let found = $state<number | null>(null) // devices that answered, once known
  let tab = $state<'network' | 'wifi'>('network')
  let wifiOnly = $state(false)
  let cancelling = $state(false)
  let message = $state('')
  let scanName = $state('') // the network's name when the scan started
  let scanStarted = $state(0)
  let finished = $state('') // when the results arrived
  // Room checklist ticks, kept for as long as CamSweep is open.
  let ticks = $state<Record<string, boolean>>({})

  let flagged = $derived(
    (results?.view.network?.flagged ?? 0) + (results?.view.wifi?.flagged ?? 0),
  )

  async function refresh() {
    try {
      network = await backend().Network()
    } catch (e) {
      message = `Could not read the network settings: ${e}`
    }
  }

  onMount(() => {
    const stop = onProgress((p) => {
      progress = p
      if (p.stage === 'identifying devices') found = p.total
    })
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
    found = null
    wifiOnly = onlyWifi
    cancelling = false
    scanName = network?.wifiName ?? ''
    scanStarted = Date.now()
    screen = 'scanning'
    try {
      const out = await (onlyWifi ? backend().ScanWifi() : backend().ScanNetwork())
      if (out.cancelled) {
        show('home')
        message = 'Scan cancelled. Nothing new was recorded.'
        return
      }
      results = out
      finished = new Date().toISOString()
      tab = !out.view.network && out.view.wifi ? 'wifi' : 'network'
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
      <button aria-current={screen === 'home' ? 'page' : undefined} onclick={() => show('home')}>Home</button>
      {#if results}
        <button aria-current={screen === 'results' ? 'page' : undefined} onclick={() => show('results')}>Results</button>
      {/if}
      <button aria-current={screen === 'next' ? 'page' : undefined} onclick={() => show('next')}>What to do next</button>
      <button aria-current={screen === 'about' ? 'page' : undefined} onclick={() => show('about')}>About</button>
    </nav>
  {/if}
</header>

<main class:wide={screen === 'results' || screen === 'next' || screen === 'about'}>
  {#if screen === 'home'}
    <Home {network} {message} onscan={() => scan(false)} onwifi={() => scan(true)} onrefresh={refresh} />
  {:else if screen === 'scanning'}
    <Scanning {progress} {found} {wifiOnly} {cancelling} name={scanName} started={scanStarted} oncancel={cancel} />
  {:else if screen === 'results' && results}
    <Results
      {results}
      {wifiOnly}
      {finished}
      name={scanName}
      bind:tab
      onnext={() => show('next')}
      onhome={() => show('home')}
      onscan={() => scan(false)}
      onretry={() => scan(wifiOnly)}
    />
  {:else if screen === 'next'}
    <Next {flagged} bind:ticks />
  {:else if screen === 'about'}
    <About />
  {/if}
</main>
