<script lang="ts">
  import { Progressbar } from 'konsta/svelte'
  import { formatBytes, formatDuration, formatState, type QueueItem } from './queue'

  let { item }: { item: QueueItem } = $props()

  const sized = $derived(item.size > 0)
</script>

{#if sized}
  <Progressbar class="my-2" progress={item.progress} />
{/if}
<div class="flex flex-wrap gap-x-3 text-xs text-hint">
  <span>{formatState(item.state)}{sized ? ` · ${Math.round(item.progress * 100)}%` : ''}</span>
  {#if sized}
    <span>{formatBytes(item.size - item.sizeLeft)} / {formatBytes(item.size)}</span>
  {/if}
  {#if item.secondsLeft > 0}
    <span>{formatDuration(item.secondsLeft)} left</span>
  {/if}
</div>
{#if item.message}
  <div class="mt-1 text-xs text-destructive">{item.message}</div>
{/if}
