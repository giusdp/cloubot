<script lang="ts">
  import QueueRow from './lib/QueueRow.svelte'
  import type { QueueItem } from './lib/queue'

  let items = $state.raw<QueueItem[] | null>(null)
  let connected = $state(false)

  $effect(() => {
    const source = new EventSource('/api/queue/radarr/stream')
    source.onopen = () => (connected = true)
    source.onerror = () => (connected = false)
    source.onmessage = (event) => (items = JSON.parse(event.data))
    return () => source.close()
  })
</script>

<main>
  <h1>Cloubot Dashboard</h1>

  {#if items === null}
    <p class="muted">Connecting…</p>
  {:else}
    {#if !connected}
      <p class="muted">Reconnecting…</p>
    {/if}
    {#if items.length === 0}
      <p class="muted">Nothing downloading.</p>
    {:else}
      <ul>
        {#each items as item (item.id)}
          <QueueRow {item} />
        {/each}
      </ul>
    {/if}
  {/if}
</main>

<style>
  ul {
    list-style: none;
    margin: 0;
    padding: 0;
  }
</style>
