<script lang="ts">
  import QueueSection from './lib/QueueSection.svelte'
  import type { Feed } from './lib/queue'
  import { signIn } from './lib/session'

  let feeds = $state.raw<Feed[] | null>(null)
  let generation = $state(0)
  let error = $state<string | null>(null)
  let signingIn = false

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
  {:else if !feeds}
    <p class="muted">Signing in…</p>
  {:else}
    {#each feeds as feed (feed.name)}
      <QueueSection title={feed.title} source={feed.name} {generation} onclosed={reconnect} />
    {/each}
  {/if}
</main>

<style>
  main {
    display: flex;
    flex-direction: column;
    gap: 1.5rem;
  }
</style>
