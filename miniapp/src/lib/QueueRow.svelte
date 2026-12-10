<script lang="ts">
  import { ListItem } from 'konsta/svelte'
  import { haptics } from './haptics'
  import QueueProgress from './QueueProgress.svelte'
  import type { QueueItem } from './queue'

  let { item }: { item: QueueItem } = $props()

  let open = $state(false)
  const toggle = () => {
    open = !open
    haptics.tap()
  }
</script>

{#snippet poster()}
  <img src={item.posterUrl} alt="" loading="lazy" class="aspect-[2/3] w-12 rounded object-cover" />
{/snippet}

{#snippet episodes()}
  {item.episodes} episodes
  <svg class="size-4 opacity-40 transition-transform" class:rotate-90={open} viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round">
    <path d="m9 6 6 6-6 6" />
  </svg>
{/snippet}

<ListItem
  link={!!item.downloads}
  linkComponent="button"
  linkProps={{ type: 'button', 'aria-expanded': open }}
  contentClass="w-full text-left"
  chevron={false}
  onClick={item.downloads && toggle}
  after={item.downloads && episodes}
  media={item.posterUrl ? poster : undefined}
>
  {#snippet title()}
    {item.title}
    <span class="text-hint">{item.season ?? `(${item.year})`}</span>
  {/snippet}
  {#snippet subtitle()}<QueueProgress {item} />{/snippet}
</ListItem>
{#if open && item.downloads}
  {#each item.downloads as download (download.id)}
    <ListItem>
      {#snippet title()}
        <span class="text-hint">{download.season}</span>
        {download.episodeTitle}
      {/snippet}
      {#snippet media()}
        {#if download.stillUrl}
          <img src={download.stillUrl} alt="" loading="lazy" class="aspect-video w-20 rounded object-cover" />
        {:else}
          <div class="aspect-video w-20 rounded bg-hint/15"></div>
        {/if}
      {/snippet}
      {#snippet subtitle()}<QueueProgress item={download} />{/snippet}
    </ListItem>
  {/each}
{/if}
