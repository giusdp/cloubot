<script lang="ts">
  import QueueRow from './QueueRow.svelte'
  import { isActive } from './active.svelte'
  import type { QueueItem } from './queue'

  let { title, source, onclosed }: { title: string; source: string; onclosed: (opened: boolean) => void } = $props()

  let items = $state.raw<QueueItem[] | null>(null)
  let readyState = $state<number>(EventSource.CONNECTING)
  let opened = false

  $effect(() => {
    if (!isActive()) return
    const stream = new EventSource(`/api/queue/${source}/stream`)
    readyState = stream.readyState
    stream.onopen = () => {
      opened = true
      readyState = stream.readyState
    }
    stream.onerror = () => {
      readyState = stream.readyState
      if (readyState === EventSource.CLOSED) onclosed(opened)
    }
    stream.onmessage = (event) => (items = JSON.parse(event.data))
    return () => stream.close()
  })
</script>

<section>
  <h2>{title}</h2>

  {#if !items || readyState !== EventSource.OPEN}
    <p class="muted">{items ? 'Reconnecting…' : 'Connecting…'}</p>
  {/if}
  {#if items?.length}
    <ul>
      {#each items as item (item.id)}
        <QueueRow {item} />
      {/each}
    </ul>
  {:else if items}
    <p class="muted">Nothing downloading.</p>
  {/if}
</section>

<style>
  h2 {
    font-size: 1.1rem;
    margin: 0 0 0.25rem;
  }

  p {
    margin: 0.5rem 0;
  }

  ul {
    list-style: none;
    margin: 0;
    padding: 0;
  }
</style>
