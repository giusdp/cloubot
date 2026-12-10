<script lang="ts">
  import { Tween } from 'svelte/motion'
  import { formatBytes, formatDuration, formatState, type QueueItem } from './queue'

  let { item }: { item: QueueItem } = $props()

  const sized = $derived(item.size > 0)
  const shown = Tween.of(() => item.progress, { duration: 500 })
</script>

<li>
  {#if item.posterUrl}
    <img src={item.posterUrl} alt="" loading="lazy" />
  {/if}
  <div class="info">
    <div class="title"><span class="name">{item.title}</span> <span class="muted">{item.season ?? `(${item.year})`}</span></div>
    {#if sized}
      <progress value={shown.current} aria-label="{item.title} progress"></progress>
    {/if}
    <div class="meta muted">
      <span>{formatState(item.state)}{#if sized} · {Math.round(item.progress * 100)}%{/if}</span>
      {#if sized}
        <span>{formatBytes(item.size - item.sizeLeft)} / {formatBytes(item.size)}</span>
      {/if}
      {#if item.secondsLeft > 0}
        <span>{formatDuration(item.secondsLeft)} left</span>
      {/if}
    </div>
    {#if item.message}
      <div class="message">{item.message}</div>
    {/if}
  </div>
</li>

<style>
  li {
    display: flex;
    gap: 0.75rem;
    padding: 0.75rem 0;
    border-bottom: 1px solid var(--separator);
  }

  img {
    width: 3rem;
    aspect-ratio: 2 / 3;
    object-fit: cover;
    border-radius: 0.25rem;
  }

  .info {
    flex: 1;
    min-width: 0;
    display: flex;
    flex-direction: column;
    gap: 0.35rem;
  }

  .title {
    display: flex;
    gap: 0.3em;
    font-weight: 600;
    white-space: nowrap;
  }

  .name {
    overflow: hidden;
    text-overflow: ellipsis;
  }

  progress {
    width: 100%;
    height: 0.4rem;
  }

  .meta {
    display: flex;
    flex-wrap: wrap;
    gap: 0.75rem;
    font-size: 0.8rem;
  }

  .message {
    font-size: 0.8rem;
    color: var(--destructive);
  }
</style>
