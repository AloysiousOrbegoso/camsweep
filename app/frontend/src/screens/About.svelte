<script lang="ts">
  import { onMount } from 'svelte'
  import { backend } from '../lib/backend'
  import { focusOnMount } from '../lib/focus'

  let version = $state('')
  onMount(async () => {
    version = await backend().Version()
  })
</script>

<h1 tabindex="-1" use:focusOnMount>About CamSweep</h1>
<p class="lead">A free, open-source tool that helps travellers look for hidden cameras on the Wi-Fi they’ve joined.</p>

<div class="row section">
  <span class="side small quiet label">Privacy</span>
  <div class="body stack tight">
    <h2>Nothing leaves this computer.</h2>
    <p class="quiet text">
      CamSweep has no accounts, telemetry, analytics or cloud lookups. Results stay here, and a file is written only
      when you save a report.
    </p>
  </div>
</div>

<div class="row section">
  <span class="side small quiet label lower">How it works</span>
  <div class="body two">
    <div class="stack">
      <h3>It does</h3>
      <ul class="stack quiet">
        <li>Finds the devices on the network you’ve joined.</li>
        <li>Reads what each one announces about itself.</li>
        <li>Scores each device and shows the reasons for the score.</li>
        <li>Lists nearby Wi-Fi networks and points out the ones worth a look.</li>
      </ul>
    </div>
    <div class="stack">
      <h3>It never</h3>
      <ul class="stack quiet">
        <li>Tries passwords or logs in to a device.</li>
        <li>Opens, shows or records video or sound.</li>
        <li>Attacks, disconnects or jams anything.</li>
        <li>Joins a network you haven’t joined yourself.</li>
      </ul>
    </div>
  </div>
</div>

<div class="row section">
  <span class="side small quiet label">Limits</span>
  <div class="body stack tight">
    <h2>It can’t promise a room is clear.</h2>
    <p class="quiet text">
      It only sees devices on networks it can reach. Cameras that record to a memory card, use a phone network, or sit
      on a separate Wi-Fi won’t show up. Guest networks often hide other devices too.
    </p>
  </div>
</div>

<div class="row section">
  <span class="side small quiet label">Good to know</span>
  <div class="body stack">
    <h2>Reading your results</h2>
    <ul class="stack quiet text">
      <li>A score adds up the reasons listed under it. A high score is a reason to look, not proof of a camera.</li>
      <li>“Nothing flagged” covers only the devices that answered. Check the room by hand too.</li>
      <li>A scan takes about a minute. Cancelling keeps nothing from it.</li>
      <li>Ticks on the room checklist last only while CamSweep is open.</li>
      <li>
        Laws differ between countries. If you’re unsure what you may do with a device you find, ask the police before
        you touch it.
      </li>
    </ul>
  </div>
</div>

<dl>
  <dt class="quiet">Version</dt>
  <dd class="mono">{version}</dd>
  <dt class="quiet">Licence</dt>
  <dd>MIT, free to use, change and share</dd>
  <dt class="quiet">Source code</dt>
  <dd class="mono">github.com/AloysiousOrbegoso/camsweep</dd>
</dl>

<style>
  .section { margin-top: 64px; }
  .label { padding-top: 6px; }
  .lower { padding-top: 8px; }
  .section > .body { flex-basis: 480px; }
  .text { max-width: 600px; }
  .section > .two {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 24px 40px;
    align-content: start;
  }
  dl {
    display: grid;
    grid-template-columns: 144px minmax(0, 1fr);
    gap: 8px 24px;
    margin-top: auto;
    padding-top: 64px;
    font-size: 14px;
    line-height: 1.45;
  }
</style>
