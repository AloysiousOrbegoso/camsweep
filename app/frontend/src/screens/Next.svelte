<script lang="ts">
  import { focusOnMount } from '../lib/focus'

  let { flagged }: { flagged: number } = $props()

  const places = [
    'Smoke and carbon monoxide detectors',
    'Clocks and alarm clocks',
    'USB chargers and power adapters',
    'Mirrors',
    'Air purifiers and air fresheners',
    'TV boxes, routers and speakers',
    'Vents and wall or ceiling fittings',
    'Plants and decorations',
    'Anything with a pinhole facing the bed or the shower',
  ]
</script>

<h1 tabindex="-1" use:focusOnMount>What to do next</h1>

{#if flagged > 0}
  <p>Something was flagged. A flag is a reason to look, not proof. Take these steps in order.</p>
{:else}
  <p>
    A scan cannot see every camera: some record to a memory card or use a different network. Check the room by hand
    too.
  </p>
{/if}

<p class="card warning">If you feel unsafe, leave first and sort out the rest from somewhere else.</p>

<ol>
  <li>
    <strong>Find it.</strong> Darken the room and sweep a torch slowly, watching for a small glint from a lens. Some
    cameras show faint red lights in the dark.
  </li>
  <li>
    <strong>Photograph it before you touch it.</strong> Take wide and close pictures showing where it is and what it
    faces. Keep the saved report.
  </li>
  <li>
    <strong>Cover or unplug it.</strong> A towel or tape over the lens is enough. Never disable a smoke or carbon
    monoxide alarm, or block its openings.
  </li>
  <li><strong>Tell the booking platform</strong> using its app, and attach your photos.</li>
  <li>
    <strong>Contact the police</strong> if it points at a bedroom or bathroom, or records without your consent. Do not
    take it apart or remove its memory card.
  </li>
  <li><strong>Contact the host only if it feels safe.</strong></li>
</ol>

<h2>Places to check by hand</h2>
<ul class="checklist">
  {#each places as place}
    <li><label><input type="checkbox" /> {place}</label></li>
  {/each}
</ul>
<p class="muted">Ticks are not saved.</p>
