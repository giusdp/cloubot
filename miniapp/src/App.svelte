<script lang="ts">
  import QueueSection from './lib/QueueSection.svelte'
</script>

<main>
  <QueueSection title="Movies" source="radarr" />
</main>

<style>
  main {
    display: flex;
    flex-direction: column;
    gap: 1.5rem;
  }
</style>
