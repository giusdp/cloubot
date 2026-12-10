<script lang="ts">
  import { BlockTitle, List, ListItem } from 'konsta/svelte'
  import QueueRow from './QueueRow.svelte'
  import { isActive } from './active.svelte'
  import type { QueueItem } from './queue'

  type Props = {
    title: string
    source: string
    generation: number
    onclosed: (opened: boolean) => void
    connected?: boolean
  }
  let { title, source, generation, onclosed, connected = $bindable() }: Props = $props()

  let items = $state.raw<QueueItem[] | null>(null)
  let openedIn = 0

  $effect(() => {
    if (!isActive()) return
    const current = generation
    const stream = new EventSource(`/api/queue/${source}/stream`)
    stream.onopen = () => {
      openedIn = current
      connected = true
    }
    stream.onerror = () => {
      connected = false
      if (stream.readyState === EventSource.CLOSED) onclosed(openedIn === current)
    }
    stream.onmessage = (event) => (items = JSON.parse(event.data))
    return () => {
      stream.close()
      connected = false
    }
  })
</script>

<BlockTitle>{title}</BlockTitle>
{#if items}
  <List strong inset class="rounded-xl">
    {#each items as item (item.id)}
      <QueueRow {item} />
    {:else}
      <ListItem>
        {#snippet title()}<span class="text-hint">Nothing downloading.</span>{/snippet}
      </ListItem>
    {/each}
  </List>
{/if}
