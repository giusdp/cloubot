<script lang="ts">
  import QueueSection from './lib/QueueSection.svelte'
</script>

<main>
  <QueueSection title="Movies" source="movies" />
  <QueueSection title="Shows" source="shows" />
  <QueueSection title="Anime" source="anime" />
</main>

<style>
  main {
    display: flex;
    flex-direction: column;
    gap: 1.5rem;
  }
</style>
