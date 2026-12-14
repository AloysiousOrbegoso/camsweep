<script lang="ts">
  import Flagged from '../components/Flagged.svelte'
  import Group from '../components/Group.svelte'
  import { backend } from '../lib/backend'
  import { accessPointMeta, accessPointName, deviceLabel, plural, security, signal, signalUnit, when } from '../lib/copy'
  import { focusOnMount } from '../lib/focus'
  import type { Format, ScanResult } from '../lib/types'

  interface Props {
    results: ScanResult
    wifiOnly: boolean
    finished: string
    name: string
    tab: 'network' | 'wifi'
    onnext: () => void
    onhome: () => void
    onscan: () => void
    onretry: () => void
  }
  let { results, wifiOnly, finished, name, tab = $bindable(), onnext, onhome, onscan, onretry }: Props = $props()

  let network = $derived(results.view.network)
  let nearby = $derived(results.view.wifi)
  let devices = $derived(network?.devices ?? [])
  let likely = $derived(devices.filter((d) => d.band === 'Likely camera'))
  let worth = $derived(devices.filter((d) => d.band === 'Worth checking'))
  let rest = $derived(devices.filter((d) => d.band !== 'Likely camera' && d.band !== 'Worth checking'))
  let marked = $derived(nearby?.networks.filter((a) => a.flags.length > 0) ?? [])
  let others = $derived(nearby?.networks.filter((a) => a.flags.length === 0) ?? [])

  let deviceGroups = $derived([
    { title: 'Likely camera', colour: 'var(--likely)', list: likely },
    { title: 'Worth checking', colour: 'var(--worth)', list: worth },
  ])

  type Action = { label: string; run: () => void }
  type Verdict = { title: string; lead: string; primary: Action }

  const are = (n: number) => (n === 1 ? 'is' : 'are')

  let verdict = $derived.by((): Verdict => {
    const next: Action = { label: 'What to do next', run: onnext }
    const byHand: Action = { label: 'Check the room by hand', run: onnext }
    const n = network?.flagged ?? 0
    const w = marked.length

    // Nothing to report on: the network scan failed, or the Wi-Fi listing did.
    if (!network && (results.networkError || !nearby)) {
      const adapter = /interface|adapter|route/i.test(results.networkError || results.wifiError)
      return {
        title: wifiOnly ? 'Nearby Wi-Fi couldn’t be listed.' : 'This network couldn’t be scanned.',
        lead: adapter
          ? 'CamSweep couldn’t find an active network adapter. Check you’re connected to the Wi-Fi, then try again.'
          : 'Something stopped the scan. Check you’re connected to the Wi-Fi, then try again.',
        primary: { label: 'Try again', run: onretry },
      }
    }
    if (!network) {
      return w
        ? { title: `${plural(w, 'network')} ${are(w)} worth a closer look.`, lead: '', primary: next }
        : {
            title: 'Nothing was flagged among the nearby networks CamSweep could see.',
            lead: '',
            primary: { label: 'Scan this network', run: onscan },
          }
    }
    if (n > 0) {
      let lead = ''
      if (likely.length && n === 1) lead = 'It is likely to be a camera.'
      else if (likely.length === 1) lead = 'One is likely to be a camera.'
      else if (likely.length) lead = `${likely.length} are likely to be cameras.`
      return { title: `${plural(n, 'device')} ${are(n)} worth a closer look.`, lead, primary: next }
    }
    const wifiNote = w ? `${plural(w, 'nearby Wi-Fi network')} ${are(w)} worth a look.` : ''
    if (network.notice) {
      return {
        title: 'This network hid the other devices.',
        lead: `Only the router answered, so a clean result here means little. ${wifiNote}`.trim(),
        primary: byHand,
      }
    }
    if (w) {
      return {
        title: `Nothing on this network was flagged, but ${plural(w, 'nearby Wi-Fi network')} ${are(w)} worth a look.`,
        lead: '',
        primary: next,
      }
    }
    return {
      title: 'Nothing was flagged on the parts of this network CamSweep could see.',
      lead: '',
      primary: byHand,
    }
  })

  let failed = $derived(!network && !nearby)

  let scanned = $derived.by(() => {
    if (network) {
      return `${name || 'This network'}, ${when(network.at)}. ${devices.length} of ${plural(network.addresses, 'address', 'addresses')} answered.`
    }
    if (!nearby) return 'Nothing. No results were recorded.'
    return results.networkError
      ? `Nearby Wi-Fi only, ${when(finished)}. Nothing about this network was recorded.`
      : `Nearby networks, ${when(finished)}.`
  })

  // The command-line advice in the large-network note means nothing here.
  let notes = $derived(
    network?.notes.map((note) =>
      note.startsWith('This network is very large')
        ? 'This network is very large, so CamSweep checked only the addresses nearest to you, and the router.'
        : note,
    ) ?? [],
  )

  let choosing = $state(false)
  let saved = $state('')

  async function save(format: Format) {
    saved = ''
    try {
      const path = await backend().Export(format)
      if (path) saved = `Saved to ${path}`
    } catch (e) {
      saved = `Could not save the report: ${e}`
    }
  }

  function arrows(event: KeyboardEvent) {
    if (event.key !== 'ArrowLeft' && event.key !== 'ArrowRight') return
    event.preventDefault()
    tab = tab === 'network' ? 'wifi' : 'network'
    document.getElementById(`tab-${tab}`)?.focus()
  }
</script>

<h1 tabindex="-1" use:focusOnMount>{verdict.title}</h1>
{#if verdict.lead}<p class="lead">{verdict.lead}</p>{/if}

<div class="actions first">
  <button class="primary" onclick={verdict.primary.run}>{verdict.primary.label}</button>
  {#if failed}
    <button class="link" onclick={onhome}>Back to Home</button>
  {:else}
    <button class="link" aria-expanded={choosing} onclick={() => (choosing = !choosing)}>Save report</button>
  {/if}
</div>

{#if choosing && !failed}
  <div class="stack choose">
    <div class="actions">
      <button class="link" onclick={() => save('html')}>As HTML</button>
      <button class="link" onclick={() => save('text')}>As text</button>
      <button class="link" onclick={() => save('json')}>As JSON</button>
    </div>
    <p class="small quiet">The file lists devices and networks around you. Share it only with people you trust.</p>
  </div>
{/if}
<p class="status small quiet" role="status">{saved}</p>

<div class="row scanned">
  <span class="side small quiet label">Scanned</span>
  <p class="body quiet">{scanned}</p>
</div>

{#if !failed}
  <div role="tablist" aria-label="Results" tabindex="-1" onkeydown={arrows}>
    <button
      role="tab"
      id="tab-network"
      aria-selected={tab === 'network'}
      aria-controls="panel"
      tabindex={tab === 'network' ? 0 : -1}
      onclick={() => (tab = 'network')}
    >
      Network devices <span class="mono quiet">{network ? devices.length : ''}</span>
    </button>
    <button
      role="tab"
      id="tab-wifi"
      aria-selected={tab === 'wifi'}
      aria-controls="panel"
      tabindex={tab === 'wifi' ? 0 : -1}
      onclick={() => (tab = 'wifi')}
    >
      Nearby Wi-Fi <span class="mono quiet">{nearby ? nearby.networks.length : ''}</span>
    </button>
  </div>

  <div id="panel" role="tabpanel" aria-labelledby="tab-{tab}">
    <!-- Keyed so a new scan starts with its own open and closed groups. -->
    {#key results}
      {#if tab === 'network'}
        {#if !network}
          <p class="quiet">
            {results.networkError
              ? `This network couldn’t be scanned: ${results.networkError}`
              : 'This network has not been scanned yet. Use “Scan this network” on the Home screen.'}
          </p>
        {:else}
          {#each deviceGroups as group (group.title)}
            {#if group.list.length > 0}
              <Group title={group.title} colour={group.colour} note={plural(group.list.length, 'device')}>
                {#each group.list as d (d.ip)}
                  <Flagged
                    score={String(d.score)}
                    unit="score of 100"
                    colour={group.colour}
                    name={deviceLabel(d)}
                    meta={[d.ip, d.vendor].filter(Boolean).join('   ')}
                    reasons={d.reasons}
                    facts={[...d.facts, ...(d.mac ? [{ label: 'MAC', text: d.mac }] : [])]}
                    show="Show what it revealed"
                    hide="Hide what it revealed"
                  />
                {/each}
              </Group>
            {/if}
          {/each}
          {#if rest.length > 0}
            <Group title="Unlikely" note={plural(rest.length, 'device')} collapsible collapsed={network.flagged > 0}>
              <ul class="stack">
                {#each rest as d (d.ip)}
                  <li class="row">
                    <span class="side mono quiet tall num">{d.band ? d.score : ''}</span>
                    <span class="body name">{deviceLabel(d)}</span>
                    <span class="mono quiet tall">{d.ip}</span>
                  </li>
                {/each}
              </ul>
            </Group>
          {/if}
          {#if notes.length > 0}
            <div class="stack small quiet">
              {#each notes as note}<p>{note}</p>{/each}
            </div>
          {/if}
        {/if}
      {:else}
        {#if results.wifiError}<p class="quiet">{results.wifiError}</p>{/if}
        {#if nearby}
          {#each nearby.notices as notice}<p class="small quiet">{notice}</p>{/each}
          {#if marked.length > 0}
            <Group title="Worth checking" colour="var(--worth)" note={plural(marked.length, 'network')}>
              {#each marked as a}
                <Flagged
                  score={signal(a)}
                  unit={signalUnit(a)}
                  colour="var(--worth)"
                  name={accessPointName(a)}
                  meta={accessPointMeta(a)}
                  reasons={a.flags.map((text) => ({ text }))}
                  facts={[
                    ...(a.bssid ? [{ label: 'BSSID', text: a.bssid }] : []),
                    ...(a.vendor ? [{ label: 'Maker', text: a.vendor }] : []),
                  ]}
                  show="Show details"
                  hide="Hide details"
                />
              {/each}
            </Group>
          {/if}
          {#if others.length > 0}
            <Group title={marked.length ? 'Other networks' : 'Nothing flagged'} note={plural(others.length, 'network')}>
              <ul class="stack">
                {#each others as a}
                  <li class="row">
                    <span class="side mono quiet tall num">{signal(a)}</span>
                    <span class="body name">{accessPointName(a)}</span>
                    <span class="mono quiet tall">{security(a.security)}</span>
                  </li>
                {/each}
              </ul>
            </Group>
          {:else if marked.length === 0}
            <p class="quiet">No nearby networks were listed.</p>
          {/if}
          <p class="small quiet">CamSweep does not join any of these networks.</p>
        {/if}
      {/if}
    {/key}
  </div>
{/if}

{#if results.networkError}
  <p class="small quiet footnote">Error: {results.networkError}</p>
{/if}

<style>
  .first { margin-top: 40px; }
  .choose { margin-top: 24px; }
  .status { margin-top: 16px; }
  .scanned { margin-top: 64px; row-gap: 4px; }
  .label { padding-top: 2px; }
  .scanned > .body { flex-basis: 400px; }
  [role='tablist'] { display: flex; flex-wrap: wrap; gap: 8px 40px; margin-top: 64px; }
  [role='tab'] { padding-bottom: 8px; font-size: 21px; line-height: 1.4; color: var(--text-2); }
  [role='tab']:hover { color: var(--text); }
  [role='tab'][aria-selected='true'] {
    color: var(--text);
    font-weight: 600;
    box-shadow: inset 0 -2px 0 var(--text);
  }
  #panel { display: flex; flex-direction: column; gap: 64px; margin-top: 40px; }
  li.row { row-gap: 0; }
  .tall { line-height: 1.9; }
  li > .name { flex-basis: 260px; white-space: pre-wrap; }
  .footnote { max-width: 560px; margin-top: auto; padding-top: 64px; }
</style>
