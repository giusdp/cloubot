<script lang="ts">
  const name = window.Telegram?.WebApp.initDataUnsafe.user?.first_name ?? 'stranger'
</script>

<main>
  <h1>cloubot</h1>
  <p>hi, {name}</p>
</main>
