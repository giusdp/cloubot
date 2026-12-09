<script lang="ts">
  import QueueSection from './lib/QueueSection.svelte'
  import { signIn } from './lib/session'
</script>

<main>
  {#await signIn()}
    <p class="muted">Signing in…</p>
  {:then}
    <QueueSection title="Movies" source="movies" />
    <QueueSection title="Shows" source="shows" />
    <QueueSection title="Anime" source="anime" />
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
