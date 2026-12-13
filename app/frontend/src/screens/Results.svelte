<script lang="ts">
  import DeviceRow from '../components/DeviceRow.svelte'
  import NetworkRow from '../components/NetworkRow.svelte'
  import { backend } from '../lib/backend'
  import { focusOnMount } from '../lib/focus'
  import type { Format, ScanResult } from '../lib/types'

  type Tab = 'network' | 'wifi'

  let {
    results,
    tab = $bindable(),
    onnext,
  }: { results: ScanResult; tab: Tab; onnext: () => void } = $props()

  const tabs: { id: Tab; label: string }[] = [
    { id: 'network', label: 'Network devices' },
    { id: 'wifi', label: 'Nearby Wi-Fi' },
  ]

  let network = $derived(results.view.network)
  let nearby = $derived(results.view.wifi)
  let flagged = $derived((network?.flagged ?? 0) + (nearby?.flagged ?? 0))
  let saved = $state('')

  function onkeydown(event: KeyboardEvent) {
    if (event.key !== 'ArrowLeft' && event.key !== 'ArrowRight') return
    event.preventDefault()
    tab = tab === 'network' ? 'wifi' : 'network'
    document.getElementById(`tab-${tab}`)?.focus()
  }

  async function save(format: Format) {
    saved = ''
    try {
      const path = await backend().Export(format)
      if (path) saved = `Saved to ${path}`
    } catch (e) {
      saved = `Could not save the report: ${e}`
    }
  }
</script>

<h1 tabindex="-1" use:focusOnMount>Results</h1>

{#if flagged > 0}
  <section class="card attention">
    <p>A flag is a reason to check, not proof of a camera.</p>
    <button class="primary" onclick={onnext}>What to do next</button>
  </section>
{/if}

<div class="tabs" role="tablist" aria-label="Results">
  {#each tabs as t}
    <button
      id="tab-{t.id}"
      role="tab"
      aria-selected={tab === t.id}
      aria-controls="panel"
      tabindex={tab === t.id ? 0 : -1}
      onclick={() => (tab = t.id)}
      {onkeydown}
    >
      {t.label}
    </button>
  {/each}
</div>

<div id="panel" role="tabpanel" aria-labelledby="tab-{tab}">
  {#if tab === 'network'}
    {#if results.networkError}
      <p class="card warning">The network could not be scanned: {results.networkError}</p>
    {:else if !network}
      <p>This network has not been scanned yet. Use “Scan this network” on the Home screen.</p>
    {:else}
      {#if network.notice}
        <p class="card warning">{network.notice}</p>
      {/if}
      {#each network.summary as line}
        <p>{line}</p>
      {/each}
      <p class="muted">Scanned {network.when}: {network.ranges} ({network.addresses} addresses).</p>
      {#each network.notes as note}
        <p class="muted">{note}</p>
      {/each}
      <ul class="list">
        {#each network.devices as device (device.ip)}
          <DeviceRow {device} />
        {/each}
      </ul>
    {/if}
  {:else}
    {#if results.wifiError}
      <p class="card warning">{results.wifiError}</p>
    {/if}
    {#if nearby}
      {#each nearby.notices as notice}
        <p class="card warning">{notice}</p>
      {/each}
      <p>{nearby.summary}</p>
      <p class="muted">Checked {nearby.when}. CamSweep does not join any of these networks.</p>
      <ul class="list">
        {#each nearby.networks as accessPoint}
          <NetworkRow {accessPoint} />
        {/each}
      </ul>
    {/if}
  {/if}
</div>

<section class="card">
  <h2>Save a report</h2>
  <p class="muted">The file lists devices and networks around you. Share it only with people you trust.</p>
  <div class="actions">
    <button onclick={() => save('html')}>Save as web page</button>
    <button onclick={() => save('text')}>Save as text</button>
    <button onclick={() => save('json')}>Save as JSON</button>
  </div>
  <p class="status" role="status">{saved}</p>
</section>
