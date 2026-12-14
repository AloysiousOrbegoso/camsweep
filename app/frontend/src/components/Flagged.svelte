<script lang="ts">
  import { points } from '../lib/copy'
  import type { Fact, Reason } from '../lib/types'

  interface Props {
    score: string
    unit: string
    colour: string
    name: string
    meta: string
    reasons: (Reason | { text: string })[]
    facts: Fact[]
    show: string
    hide: string
  }
  let { score, unit, colour, name, meta, reasons, facts, show, hide }: Props = $props()
  let open = $state(false)
</script>

<!-- Names, titles and banners come from other devices: text only, never {@html}. -->
<article class="row">
  <div class="side">
    <div class="score num" style:color={colour}>{score}</div>
    <div class="small quiet">{unit}</div>
  </div>
  <div class="body stack">
    <div>
      <h3>{name}</h3>
      <div class="mono quiet meta">{meta}</div>
    </div>
    <ul>
      {#each reasons as reason}
        <li>
          <span class="mono quiet points">{'points' in reason ? points(reason.points) : ''}</span>
          <span>{reason.text}</span>
        </li>
      {/each}
    </ul>
    {#if facts.length > 0}
      <button class="link" aria-expanded={open} onclick={() => (open = !open)}>{open ? hide : show}</button>
      {#if open}
        <dl class="facts">
          {#each facts as fact}
            <dt>{fact.label}</dt>
            <dd>{fact.text}</dd>
          {/each}
        </dl>
      {/if}
    {/if}
  </div>
</article>

<style>
  .row > .body { flex-basis: 480px; }
  .score { font-size: 44px; line-height: 1.1; font-weight: 600; letter-spacing: -0.02em; }
  .meta { white-space: pre-wrap; }
  ul { display: flex; flex-direction: column; gap: 8px; }
  li { display: flex; gap: 16px; }
  .points { flex: 0 0 40px; text-align: right; line-height: 1.9; }
</style>
