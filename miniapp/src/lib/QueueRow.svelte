<script lang="ts">
  import { formatBytes, formatDuration, type QueueItem } from './queue'

  let { item }: { item: QueueItem } = $props()

  const percent = $derived(Math.round(item.progress * 100))
</script>

<li>
  {#if item.posterUrl}
    <img src={item.posterUrl} alt="" loading="lazy" />
  {/if}
  <div class="info">
    <div class="title">{item.title} <span class="muted">({item.year})</span></div>
    <div class="bar"><div class="fill" style:width="{percent}%"></div></div>
    <div class="meta muted">
      <span>{item.state} · {percent}%</span>
      {#if item.size > 0}
        <span>{formatBytes(item.size - item.sizeLeft)} / {formatBytes(item.size)}</span>
      {/if}
      {#if item.timeLeft > 0}
        <span>{formatDuration(item.timeLeft)} left</span>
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
    border-bottom: 1px solid var(--tg-theme-section-separator-color, color-mix(in srgb, currentColor 15%, transparent));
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
    font-weight: 600;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .bar {
    height: 0.4rem;
    border-radius: 999px;
    background: var(--tg-theme-secondary-bg-color, color-mix(in srgb, currentColor 12%, transparent));
    overflow: hidden;
  }

  .fill {
    height: 100%;
    background: var(--tg-theme-button-color, #3390ec);
    transition: width 0.5s ease;
  }

  .meta {
    display: flex;
    flex-wrap: wrap;
    gap: 0.75rem;
    font-size: 0.8rem;
  }

  .message {
    font-size: 0.8rem;
    color: var(--tg-theme-destructive-text-color, #e53935);
  }
</style>
