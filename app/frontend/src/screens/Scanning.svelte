<script lang="ts">
  import { plural } from '../lib/copy'
  import { focusOnMount } from '../lib/focus'
  import type { Progress } from '../lib/types'

  interface Props {
    progress: Progress | null
    found: number | null
    wifiOnly: boolean
    cancelling: boolean
    name: string
    started: number
    oncancel: () => void
  }
  let { progress, found, wifiOnly, cancelling, name, started, oncancel }: Props = $props()

  const stages = ['finding devices', 'identifying devices', 'checking Wi-Fi']
  let current = $derived(wifiOnly ? 0 : Math.max(0, stages.indexOf(progress?.stage ?? '')))

  // Each step's share of the bar. A Wi-Fi listing reports no counts, so it has
  // no percentage at all.
  let percent = $derived.by(() => {
    if (wifiOnly) return null
    const part = progress?.total ? progress.done / progress.total : 0
    if (current === 2) return 85
    return Math.round(current === 0 ? 50 * part : 50 + 35 * part)
  })

  let timeLeft = $derived.by(() => {
    if (cancelling) return 'Nothing from this scan will be kept.'
    if (current === 2) return 'A few seconds left.'
    const seconds = (Date.now() - started) / 1000
    if (percent === null || percent < 15 || seconds < 3) return ''
    const left = (seconds * (100 - percent)) / percent
    return left < 10 ? 'A few seconds left.' : `About ${Math.round(left / 5) * 5} seconds left.`
  })

  function working(stage: number): string {
    if (stage === 2) return 'Listening for networks around you.'
    if (!progress?.total) return 'Starting.'
    return stage === 0
      ? `Checked ${progress.done} of ${plural(progress.total, 'address', 'addresses')}.`
      : `Checked ${progress.done} of ${plural(progress.total, 'device')}.`
  }

  function done(stage: number): string {
    if (found === null) return ''
    if (stage === 0) return `${plural(found, 'device')} answered.`
    return stage === 1 ? `All ${plural(found, 'device')} checked.` : ''
  }

  let steps = $derived(
    (wifiOnly
      ? [{ name: 'List nearby Wi-Fi networks', stage: 2 }]
      : [
          { name: 'Find devices on this network', stage: 0 },
          { name: 'Work out what each device is', stage: 1 },
          { name: 'List nearby Wi-Fi networks', stage: 2 },
        ]
    ).map((s, i) => ({
      name: s.name,
      state: `${i + 1}  ${i < current ? 'Done' : i === current ? 'Now' : 'Next'}`,
      now: i === current,
      detail: i < current ? done(s.stage) : i === current ? working(s.stage) : 'Waiting.',
    })),
  )
</script>

<h1 tabindex="-1" use:focusOnMount>
  {cancelling ? 'Stopping the scan' : wifiOnly ? 'Listing nearby Wi-Fi' : `Scanning ${name || 'this network'}`}
</h1>
<p class="lead eta" role="status">{timeLeft}</p>

<div class="bar">
  <div class="counts">
    <span class="percent num">{percent === null ? '' : `${percent}%`}</span>
    <span class="small quiet">{wifiOnly ? 'One step' : `Step ${current + 1} of 3`}</span>
  </div>
  <div
    class="track"
    role="progressbar"
    aria-label="Scan progress"
    aria-valuemin="0"
    aria-valuemax="100"
    aria-valuenow={percent ?? undefined}
  >
    <div class="fill" style:width="{percent ?? 0}%"></div>
  </div>
</div>

<ol>
  {#each steps as step}
    <li class="row">
      <span class="side mono quiet state">{step.state}</span>
      <div class="body stack tight">
        <span class="name" class:now={step.now}>{step.name}</span>
        <span class="small quiet">{step.detail}</span>
      </div>
    </li>
  {/each}
</ol>

<div class="cancel">
  <button class="link" disabled={cancelling} onclick={oncancel}>
    {cancelling ? 'Cancelling…' : 'Cancel scan'}
  </button>
</div>

<style>
  .eta { min-height: 1.4em; }
  .bar { display: flex; flex-direction: column; gap: 16px; margin-top: 64px; }
  .counts { display: flex; align-items: baseline; justify-content: space-between; gap: 24px; }
  .percent { font-size: 27px; line-height: 1.25; font-weight: 600; }
  .track { height: 4px; background: var(--track); }
  .fill { height: 4px; background: var(--text); }
  ol { display: flex; flex-direction: column; gap: 24px; margin-top: 40px; }
  li { row-gap: 4px; }
  .state { padding-top: 5px; white-space: pre; }
  .name { font-size: 21px; line-height: 1.4; color: var(--text-2); }
  .name.now { color: var(--text); font-weight: 600; }
  .cancel { margin-top: 64px; }
</style>
