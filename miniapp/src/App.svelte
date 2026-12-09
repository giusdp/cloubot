<script lang="ts">
  import QueueSection from './lib/QueueSection.svelte'
  import { signIn } from './lib/session'

  let session = $state(signIn())

  function reconnect(opened: boolean) {
    session = opened ? signIn() : Promise.reject(new Error('Disconnected. Reopen the dashboard.'))
  }
</script>

<main>
  {#await session}
    <p class="muted">Signing in…</p>
  {:then}
    <QueueSection title="Movies" source="movies" onclosed={reconnect} />
    <QueueSection title="Shows" source="shows" onclosed={reconnect} />
    <QueueSection title="Anime" source="anime" onclosed={reconnect} />
  {:catch error}
    <p class="muted">{error.message}</p>
  {/await}
</main>

<style>
  main {
    display: flex;
    flex-direction: column;
    gap: 1.5rem;
  }
</style>
