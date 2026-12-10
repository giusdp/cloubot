<script lang="ts">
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

<main>
  {#if error}
    <p class="muted">{error}</p>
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
</main>

{#if connecting}
  <p class="status muted">{signingIn ? 'Signing in…' : 'Connecting…'}</p>
{/if}

<style>
  main {
    display: flex;
    flex-direction: column;
    gap: 1.5rem;
  }

  .status {
    position: fixed;
    right: 0.75rem;
    bottom: calc(
      0.5rem + var(--tg-safe-area-inset-bottom, env(safe-area-inset-bottom)) +
        var(--tg-content-safe-area-inset-bottom, 0px)
    );
    margin: 0;
    font-size: 0.8rem;
    pointer-events: none;
    animation: appear 0s 400ms both;
  }

  @keyframes appear {
    from {
      visibility: hidden;
    }
  }
</style>
