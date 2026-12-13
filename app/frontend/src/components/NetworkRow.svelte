<script lang="ts">
  import type { AccessPoint } from '../lib/types'

  let { accessPoint }: { accessPoint: AccessPoint } = $props()
</script>

<!-- Network names are chosen by whoever runs them: text only, never {@html}. -->
<li class="item">
  <div class="row">
    {#if accessPoint.flags.length > 0}
      <span class="chip worth">Worth checking</span>
    {/if}
    <span class="grow">
      <strong>{accessPoint.name}</strong>
      <span class="muted">{accessPoint.facts}</span>
    </span>
  </div>
  {#if accessPoint.flags.length > 0}
    <ul class="detail">
      {#each accessPoint.flags as flag}
        <li>{flag}</li>
      {/each}
    </ul>
  {/if}
</li>
