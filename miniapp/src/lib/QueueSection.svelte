<script lang="ts">
  import QueueRow from './QueueRow.svelte'
  import { isActive } from './active.svelte'
  import type { QueueItem } from './queue'

  type Props = { title: string; source: string; generation: number; onclosed: (opened: boolean) => void }
  let { title, source, generation, onclosed }: Props = $props()

  let items = $state.raw<QueueItem[] | null>(null)
  let readyState = $state<number>(EventSource.CONNECTING)
  let openedIn = 0

  $effect(() => {
    if (!isActive()) return
    const current = generation
    const stream = new EventSource(`/api/queue/${source}/stream`)
    readyState = stream.readyState
    stream.onopen = () => {
      openedIn = current
      readyState = stream.readyState
    }
    stream.onerror = () => {
      readyState = stream.readyState
      if (readyState === EventSource.CLOSED) onclosed(openedIn === current)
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
