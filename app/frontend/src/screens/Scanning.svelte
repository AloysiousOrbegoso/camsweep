<script lang="ts">
  import { focusOnMount } from '../lib/focus'
  import type { Progress } from '../lib/types'

  let {
    progress,
    wifiOnly,
    cancelling,
    oncancel,
  }: { progress: Progress | null; wifiOnly: boolean; cancelling: boolean; oncancel: () => void } = $props()

  // The names are the stages sent by the scan and by app.go.
  let steps = $derived(
    wifiOnly ? ['checking Wi-Fi'] : ['finding devices', 'identifying devices', 'checking Wi-Fi'],
  )
  let current = $derived(Math.max(0, steps.indexOf(progress?.stage ?? '')))
</script>

<h1 tabindex="-1" use:focusOnMount>Scanning</h1>
<p>This usually takes under a minute.</p>

<ol class="steps">
  {#each steps as step, i}
    <li aria-current={i === current ? 'step' : undefined}>
      <span>{step[0].toUpperCase() + step.slice(1)}</span>
      <span class="muted">{i < current ? 'done' : i === current ? 'working…' : 'waiting'}</span>
    </li>
  {/each}
</ol>

{#if progress && progress.total > 0}
  <progress aria-label="Progress of this step" value={progress.done} max={progress.total}></progress>
{:else}
  <progress aria-label="Progress of this step"></progress>
{/if}

<div class="actions">
  <button onclick={oncancel} disabled={cancelling}>{cancelling ? 'Cancelling…' : 'Cancel'}</button>
</div>
