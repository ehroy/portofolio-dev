<script lang="ts">
  import { onMount } from 'svelte';
  import { goto } from '$app/navigation';

  onMount(() => {
    // Redirect ke backend endpoint
    window.location.href = '/api/cv/download';
  });
</script>

<div class="loading">
  <div class="spinner"></div>
  <p>Mengunduh CV...</p>
</div>

<style>
  .loading {
    min-height: 80vh;
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    gap: 16px;
    color: var(--text-muted);
  }
</style>
