<script lang="ts">
  import { focusOnMount } from '../lib/focus'
  import type { NetworkInfo } from '../lib/types'

  let { network, onscan, onwifi }: { network: NetworkInfo | null; onscan: () => void; onwifi: () => void } = $props()
</script>

<h1 tabindex="-1" use:focusOnMount>Look for hidden cameras</h1>
<p>Join the Wi-Fi of the place you are staying, then scan it.</p>

<section class="card" aria-label="Your connection">
  {#if !network}
    <p class="muted">Checking your connection…</p>
  {:else}
    {#if network.wifiName}
      <p>Connected Wi-Fi: <strong>{network.wifiName}</strong></p>
    {/if}
    {#if network.error}
      <p>{network.error}</p>
    {:else}
      <p class="muted">
        Will scan {network.ranges} ({network.addresses} addresses) from {network.address} on {network.interface}.
      </p>
    {/if}
    {#each network.notes as note}
      <p>{note}</p>
    {/each}
  {/if}
</section>

<div class="actions">
  <button class="primary big" onclick={onscan}>Scan this network</button>
  <button class="big" onclick={onwifi}>Scan nearby Wi-Fi</button>
</div>

<p class="muted">Helps you look — can't guarantee.</p>
