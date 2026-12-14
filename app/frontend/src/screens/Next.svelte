<script lang="ts">
  import { focusOnMount } from '../lib/focus'

  let { flagged, ticks = $bindable() }: { flagged: number; ticks: Record<string, boolean> } = $props()

  let steps = $derived([
    {
      title: 'Find it.',
      text: `${flagged ? 'Start with the device CamSweep flagged. ' : ''}Sweep a torch slowly across the room and watch for a glint from a lens. Some cameras show a faint red light in the dark.`,
    },
    {
      title: 'Photograph it before you touch it.',
      text: 'Take wide and close pictures that show where it is and what it faces. Keep the saved CamSweep report with them.',
    },
    {
      title: 'Cover or unplug it.',
      text: 'A towel or tape over the lens is enough. Never disable a smoke or carbon monoxide alarm, or block its openings.',
    },
    {
      title: 'Tell the booking platform.',
      text: 'Use its app and attach your photos and report. Airbnb and Vrbo don’t allow any indoor cameras, even switched-off ones, and never allow hidden ones.',
    },
    {
      title: 'Call the police if it faces a bed, shower or toilet.',
      text: 'Or if it records you without your consent. Leave it where it is, and don’t remove its memory card.',
    },
    {
      title: 'Contact the host only if it feels safe.',
      text: 'You don’t have to tell them before you tell the platform or the police.',
    },
  ])

  const rooms: { name: string; places: [string, string][] }[] = [
    {
      name: 'Bedroom',
      places: [
        ['Smoke and carbon monoxide detectors', 'A lens is a single round hole, unlike the sensor grille.'],
        ['Clocks and alarm clocks', 'Check the face and the edges for a pinhole.'],
        ['USB chargers and power adapters', 'Look for a small dark dot on the front.'],
        ['Anything facing the bed', 'Shelves, frames and ornaments with a clear view of it.'],
      ],
    },
    {
      name: 'Bathroom',
      places: [
        ['Mirrors', 'In the dark, shine a torch flat against the glass. You may see through a two-way mirror.'],
        ['Vents and wall or ceiling fittings', 'Look for a hole that doesn’t match the rest of the grille.'],
        ['Anything facing the shower or toilet', 'Hooks, holders, air fresheners.'],
      ],
    },
    {
      name: 'Living areas',
      places: [
        ['Air purifiers and air fresheners', 'Check the front panel and any display.'],
        ['TV boxes, routers and speakers', 'A lens can hide behind a dark plastic front.'],
        ['Plants and decorations', 'Look among leaves and inside ornaments.'],
      ],
    },
  ]

  const total = rooms.reduce((n, r) => n + r.places.length, 0)
  let checked = $derived(Object.values(ticks).filter(Boolean).length)
</script>

{#snippet stepList()}
  <section>
    <h2>{flagged ? 'Steps, in order' : 'If you find a camera'}</h2>
    <ol>
      {#each steps as step, i}
        <li class="row">
          <span class="side number num" aria-hidden="true">{i + 1}</span>
          <div class="body stack tight">
            <h3>{step.title}</h3>
            <p class="quiet text">{step.text}</p>
          </div>
        </li>
      {/each}
    </ol>
  </section>
{/snippet}

{#snippet checklist()}
  <section>
    <div class="head">
      <h2>Places to check by hand</h2>
      <span class="mono quiet" role="status">{checked} of {total} checked</span>
    </div>
    {#each rooms as room}
      <div class="row room">
        <h3 class="side small quiet">{room.name}</h3>
        <ul class="body stack">
          {#each room.places as [place, tip]}
            <li>
              <label>
                <input type="checkbox" bind:checked={ticks[place]} />
                <span class="stack tight">
                  <span class:done={ticks[place]}>{place}</span>
                  <span class="small quiet">{tip}</span>
                </span>
              </label>
            </li>
          {/each}
        </ul>
      </div>
    {/each}
  </section>
{/snippet}

<h1 tabindex="-1" use:focusOnMount>
  {flagged ? 'Something was flagged. Here’s what to do.' : 'Check the room by hand too.'}
</h1>
{#if flagged}<p class="lead">Take these steps in order.</p>{/if}

<div class="row before">
  <span class="side small quiet">Before anything</span>
  <p class="body">If you feel unsafe, leave first. Sort out the rest from somewhere else.</p>
</div>

{#if flagged}
  {@render stepList()}
  {@render checklist()}
{:else}
  {@render checklist()}
  {@render stepList()}
{/if}

<style>
  .before { margin-top: 64px; row-gap: 4px; }
  .before > .side { padding-top: 6px; }
  .before > .body { flex-basis: 400px; font-size: 21px; line-height: 1.4; font-weight: 600; }
  section { display: flex; flex-direction: column; gap: 40px; margin-top: 64px; }
  ol { display: flex; flex-direction: column; gap: 40px; }
  ol li { row-gap: 4px; }
  ol li > .body { flex-basis: 400px; }
  .number { font-size: 27px; line-height: 1.25; font-weight: 600; color: var(--text-2); }
  .text { max-width: 600px; }
  .head { display: flex; flex-wrap: wrap; align-items: baseline; gap: 8px 24px; }
  .room { row-gap: 16px; }
  .room > .side { padding-top: 4px; font-weight: 400; }
  .room > .body { flex-basis: 400px; }
  label { display: flex; align-items: flex-start; gap: 16px; cursor: pointer; }
  input { flex: none; width: 20px; height: 20px; margin: 4px 0 0; accent-color: var(--action); }
  .done { color: var(--text-2); text-decoration: line-through; }
</style>
