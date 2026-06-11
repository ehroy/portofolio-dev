<script lang="ts">
  import { page } from '$app/stores';
</script>

<svelte:head><title>404 — Halaman Tidak Ditemukan</title></svelte:head>

<div class="not-found">
  <div class="nf-content">
    <div class="nf-code">404</div>
    <h1 class="nf-title">Halaman Tidak Ditemukan</h1>
    <p class="nf-desc">Halaman yang Anda cari tidak ada atau telah dipindahkan.</p>
    <div class="nf-actions">
      <a href="/" class="btn btn-primary">Ke Beranda</a>
      <a href="/portfolio" class="btn btn-ghost">Lihat Portfolio</a>
    </div>
  </div>
</div>

<style>
  .not-found {
    min-height: 80vh;
    display: flex;
    align-items: center;
    justify-content: center;
    text-align: center;
  }

  .nf-content { max-width: 400px; }

  .nf-code {
    font-family: var(--font-display);
    font-size: 8rem;
    font-weight: 800;
    line-height: 1;
    background: linear-gradient(135deg, var(--accent), var(--accent-2));
    -webkit-background-clip: text;
    -webkit-text-fill-color: transparent;
    background-clip: text;
    margin-bottom: 20px;
  }

  .nf-title {
    font-size: 1.8rem;
    margin-bottom: 12px;
  }

  .nf-desc {
    color: var(--text-muted);
    margin-bottom: 32px;
  }

  .nf-actions {
    display: flex;
    gap: 12px;
    justify-content: center;
    flex-wrap: wrap;
  }
</style>
