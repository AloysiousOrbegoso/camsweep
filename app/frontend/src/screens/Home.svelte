<script lang="ts">
  import { plural } from '../lib/copy'
  import { focusOnMount } from '../lib/focus'
  import type { NetworkInfo } from '../lib/types'

  interface Props {
    network: NetworkInfo | null
    message: string
    onscan: () => void
    onwifi: () => void
    onrefresh: () => void
  }
  let { network, message, onscan, onwifi, onrefresh }: Props = $props()
  let details = $state(false)

  let offline = $derived(!!network && !!network.error && !network.address)
  // A second range is the router, scanned on its own because it is further away.
  let router = $derived(network?.ranges.includes(', ') ? 1 : 0)
</script>

<h1 tabindex="-1" use:focusOnMount>Check this place for hidden&nbsp;cameras.</h1>

<div class="home">
  {#if network}
    <div class="row">
      <span class="side small quiet label">Network</span>
      <div class="body stack tight">
        {#if offline}
          <h2>Not connected</h2>
          <p class="quiet">Join the Wi-Fi the host gave you, not your phone’s hotspot, then check again.</p>
          <p class="small quiet">{network.error}</p>
        {:else}
          <h2>{network.wifiName || `Network on ${network.interface}`}</h2>
          {#if network.error}
            <p class="quiet">{network.error}</p>
          {:else if network.partOf}
            <p class="quiet">
              A large network. CamSweep will check the {plural(network.addresses - router, 'address', 'addresses')}
              nearest to you{router ? ', and the router' : ''}.
            </p>
          {:else}
            <p class="quiet">
              {plural(network.addresses, 'address', 'addresses')}. The scan takes about a minute.
            </p>
          {/if}
        {/if}
      </div>
    </div>

    {#if !offline}
      <div class="row">
        <span class="side small quiet details-label">Details</span>
        <div class="body stack">
          <button class="link" aria-expanded={details} onclick={() => (details = !details)}>
            {details ? 'Hide technical details' : 'Show technical details'}
          </button>
          {#if details}
            <dl class="facts">
              <dt>Adapter</dt>
              <dd>{network.interface}</dd>
              <dt>Your address</dt>
              <dd>{network.address}</dd>
              <dt>Router</dt>
              <dd>{network.router || 'unknown'}</dd>
              <dt>Range</dt>
              <dd>{network.partOf ? `${network.ranges.split(', ')[0]}, part of ${network.partOf}` : network.ranges}</dd>
            </dl>
          {/if}
        </div>
      </div>
    {/if}
  {/if}
</div>

<div class="actions go">
  {#if offline}
    <button class="primary" onclick={onrefresh}>Check again</button>
  {:else}
    <button class="primary" onclick={onscan}>Scan this network</button>
  {/if}
  <button class="link" onclick={onwifi}>Only list nearby Wi-Fi</button>
</div>

<p class="status small quiet" role="status">{message}</p>

<style>
  .home { display: flex; flex-direction: column; gap: 24px; margin-top: 64px; }
  .label { padding-top: 8px; }
  .details-label { padding-top: 2px; }
  .go { margin-top: 64px; }
  .status { margin-top: 24px; }
</style>
