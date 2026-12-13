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
<p>Version {version}. Free and open source under the MIT licence.</p>

<h2>What it does</h2>
<ul>
  <li>Looks for devices on the network you have joined and reads what they announce about themselves.</li>
  <li>Scores each one and shows the reasons for the score.</li>
  <li>Lists nearby Wi-Fi networks and flags the ones worth a look.</li>
</ul>

<h2>What it does not do</h2>
<ul>
  <li>It never tries passwords or logs in to a device.</li>
  <li>It never opens, shows or records video or audio.</li>
  <li>It never attacks, disconnects or jams anything.</li>
  <li>It cannot find cameras on networks it cannot see, and cannot promise that a room is clear.</li>
</ul>

<h2>Privacy</h2>
<p>
  CamSweep has no accounts, telemetry, analytics or cloud lookups. Your results stay on this computer. A file is written
  only when you save a report.
</p>
