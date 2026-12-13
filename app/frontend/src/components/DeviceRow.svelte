<script lang="ts">
  import type { Device } from '../lib/types'

  let { device }: { device: Device } = $props()
  let open = $state(false)

  const bandClass: Record<string, string> = {
    'Likely camera': 'likely',
    'Worth checking': 'worth',
    Unlikely: 'unlikely',
  }
</script>

<!-- Names, titles and banners come from other devices: text only, never {@html}. -->
<li class="item">
  <button class="row" aria-expanded={open} onclick={() => (open = !open)}>
    <span class="chip {bandClass[device.band] ?? ''}">{device.band || 'This computer'}</span>
    <span class="grow">
      <strong>{device.name || device.role || 'Unnamed device'}</strong>
      <span class="muted">{device.ip}</span>
    </span>
    {#if device.band}
      <span class="muted">score {device.score} of 100</span>
    {/if}
    <span aria-hidden="true">{open ? '▾' : '▸'}</span>
  </button>

  {#if open}
    <div class="detail">
      <p>{device.title}</p>
      {#if !device.band}
        <p>This is the computer running the scan.</p>
      {:else if device.reasons.length === 0}
        <p>Nothing observed about this device pointed to a camera. That does not rule it out.</p>
      {:else}
        <h3>Why</h3>
        <ul class="plain">
          {#each device.reasons as reason}
            <li><strong>{reason.points > 0 ? '+' : ''}{reason.points}</strong> {reason.text}</li>
          {/each}
        </ul>
      {/if}
      {#if device.facts.length > 0}
        <h3>What it revealed</h3>
        <dl>
          {#each device.facts as fact}
            <dt>{fact.label}</dt>
            <dd>{fact.text}</dd>
          {/each}
        </dl>
      {/if}
    </div>
  {/if}
</li>
