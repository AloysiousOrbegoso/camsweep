<script lang="ts">
  import { untrack, type Snippet } from 'svelte'

  interface Props {
    title: string
    colour?: string
    note: string
    collapsed?: boolean // starts hidden
    collapsible?: boolean
    children: Snippet
  }
  let { title, colour, note, collapsed = false, collapsible = false, children }: Props = $props()
  // The starting state only; after that the button decides.
  let open = $state(untrack(() => !collapsed))
</script>

<section>
  <div class="head">
    <h2 style:color={colour ?? 'var(--text-2)'}>{title}</h2>
    <span class="small quiet">{note}</span>
    {#if collapsible}
      <button class="link" aria-expanded={open} onclick={() => (open = !open)}>{open ? 'Hide' : 'Show'}</button>
    {/if}
  </div>
  {#if open}
    {@render children()}
  {/if}
</section>

<style>
  section { display: flex; flex-direction: column; gap: 40px; }
  .head { display: flex; flex-wrap: wrap; align-items: baseline; gap: 8px 24px; }
  .head .link { align-self: baseline; }
</style>
