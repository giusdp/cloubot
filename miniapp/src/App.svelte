<script lang="ts">
  import { App as KonstaApp, Block, Page } from 'konsta/svelte'
  import QueueSection from './lib/QueueSection.svelte'
  import type { Feed } from './lib/queue'
  import { signIn } from './lib/session'

  let feeds = $state.raw<Feed[] | null>(null)
  let generation = $state(0)
  let error = $state<string | null>(null)
  let signingIn = $state(false)
  let open = $state<Record<string, boolean>>({})
  const connecting = $derived(!error && !feeds?.every((feed) => open[feed.name]))

  function start() {
    if (signingIn) return
    signingIn = true
    signIn()
      .then((list) => {
        feeds = list
        generation++
      })
      .catch((e: Error) => (error = e.message))
      .finally(() => (signingIn = false))
  }

  function reconnect(opened: boolean) {
    if (opened) start()
    else error = 'Disconnected. Reopen the dashboard.'
  }

  start()
</script>

<KonstaApp theme="ios">
  <Page>
    {#if error}
      <Block class="text-hint">{error}</Block>
    {:else if feeds}
      {#each feeds as feed (feed.name)}
        <QueueSection
          title={feed.title}
          source={feed.name}
          {generation}
          onclosed={reconnect}
          bind:connected={open[feed.name]}
        />
      {/each}
    {/if}
  </Page>

  {#if connecting}
    <p class="status text-xs text-hint">{signingIn ? 'Signing in…' : 'Connecting…'}</p>
  {/if}
</KonstaApp>

<style>
  .status {
    position: fixed;
    left: 1rem;
    bottom: calc(
      0.5rem + var(--tg-safe-area-inset-bottom, env(safe-area-inset-bottom)) +
        var(--tg-content-safe-area-inset-bottom, 0px)
    );
    pointer-events: none;
    animation: appear 0s 400ms both;
  }

  @keyframes appear {
    from {
      visibility: hidden;
    }
  }
</style>
