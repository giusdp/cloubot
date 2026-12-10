<script lang="ts">
  import QueueProgress from './QueueProgress.svelte'
  import type { QueueItem } from './queue'

  let { item }: { item: QueueItem } = $props()

  let open = $state(false)
</script>

<li>
  {#if item.posterUrl}
    <img src={item.posterUrl} alt="" loading="lazy" />
  {/if}
  <div class="info">
    <div class="title"><span class="name">{item.title}</span> <span class="muted">{item.season ?? `(${item.year})`}</span></div>
    <QueueProgress {item} />
    {#if item.downloads}
      <button class="toggle muted" aria-expanded={open} onclick={() => (open = !open)}>
        {open ? '▾' : '▸'} {item.episodes} episodes
      </button>
      {#if open}
        {#each item.downloads as download (download.id)}
          <div class="info download">
            <span class="episode">{download.season}</span>
            <QueueProgress item={download} />
          </div>
        {/each}
      {/if}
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

  .toggle {
    align-self: flex-start;
    padding: 0;
    border: 0;
    background: none;
    font: inherit;
    font-size: 0.8rem;
    cursor: pointer;
  }

  .download {
    padding-top: 0.6rem;
  }

  .episode {
    font-size: 0.85rem;
    font-weight: 600;
  }
</style>
