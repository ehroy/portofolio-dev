<script lang="ts">
  import { onMount } from 'svelte';
  import { page } from '$app/stores';
  import { portfolioApi } from '$lib/api';
  import { goto } from '$app/navigation';

  let item: any = null;
  let loading = true;
  let error = '';

  $: id = $page.params.id;

  onMount(async () => {
    try {
      loading = true;
      const res = await portfolioApi.get(Number(id));
      if (res.data) {
        item = res.data;
      } else {
        error = 'Portfolio tidak ditemukan.';
      }
    } catch (e: any) {
      error = 'Terjadi kesalahan saat memuat data.';
    } finally {
      loading = false;
    }
  });

  function parseTech(s: string): string[] {
    try { return JSON.parse(s || '[]'); } catch { return []; }
  }
</script>

<svelte:head>
  <title>{item ? item.title + ' — Portfolio' : 'Memuat... — Portfolio'}</title>
</svelte:head>

<main class="main">
  <div class="container">
    <button class="back-btn" on:click={() => goto('/portfolio')}>
      <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
        <line x1="19" y1="12" x2="5" y2="12"></line>
        <polyline points="12 19 5 12 12 5"></polyline>
      </svg>
      Kembali ke Portfolio
    </button>

    {#if loading}
      <div class="state-container">
        <div class="spinner"></div>
      </div>
    {:else if error}
      <div class="state-container">
        <h2>{error}</h2>
      </div>
    {:else if item}
      <div class="detail-header">
        <div class="meta-tags">
          {#if item.category}<span class="badge badge-accent">{item.category}</span>{/if}
          {#if item.featured}<span class="badge" style="background:rgba(255,200,0,.1);color:#ffc800;border:1px solid rgba(255,200,0,.2)">⭐ Unggulan</span>{/if}
        </div>
        <h1 class="title">{item.title}</h1>
        
        <div class="action-links">
          {#if item.project_url}
            <a href={item.project_url} target="_blank" class="btn btn-primary">
              <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M18 13v6a2 2 0 01-2 2H5a2 2 0 01-2-2V8a2 2 0 012-2h6"/><polyline points="15 3 21 3 21 9"/><line x1="10" y1="14" x2="21" y2="3"/></svg>
              Live Demo
            </a>
          {/if}
          {#if item.github_url}
            <a href={item.github_url} target="_blank" class="btn btn-ghost">
              <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M9 19c-5 1.5-5-2.5-7-3m14 6v-3.87a3.37 3.37 0 0 0-.94-2.61c3.14-.35 6.44-1.54 6.44-7A5.44 5.44 0 0 0 20 4.77 5.07 5.07 0 0 0 19.91 1S18.73.65 16 2.48a13.38 13.38 0 0 0-7 0C6.27.65 5.09 1 5.09 1A5.07 5.07 0 0 0 5 4.77a5.44 5.44 0 0 0-1.5 3.78c0 5.42 3.3 6.61 6.44 7A3.37 3.37 0 0 0 9 18.13V22"></path></svg>
              Repository
            </a>
          {/if}
        </div>
      </div>

      <div class="image-container">
        {#if item.image_url}
          <img src={item.image_url} alt={item.title} />
        {:else}
          <div class="placeholder">Tidak ada gambar untuk portfolio ini</div>
        {/if}
      </div>

      <div class="content-grid">
        <div class="main-content">
          <h3>Tentang Proyek</h3>
          <div class="description">
            {#each item.description.split('\n') as p}
              <p>{p}</p>
            {/each}
          </div>
        </div>
        
        <div class="sidebar">
          <div class="tech-card">
            <h3>Tech Stack</h3>
            <div class="tech-list">
              {#each parseTech(item.tech_stack) as tech}
                <span class="tech-chip">{tech}</span>
              {/each}
            </div>
          </div>
        </div>
      </div>
    {/if}
  </div>
</main>

<style>
  .main { padding: 40px 0 80px; }
  .container { max-width: 900px; margin: 0 auto; padding: 0 20px; }
  
  .back-btn {
    display: inline-flex; align-items: center; gap: 8px;
    background: none; border: none;
    color: var(--text-muted); font-size: 14px;
    cursor: pointer; padding: 8px 0; margin-bottom: 24px;
    transition: color var(--transition);
  }
  .back-btn:hover { color: var(--accent); }
  
  .state-container { display: flex; justify-content: center; padding: 100px 0; color: var(--text-muted); }
  
  .detail-header { margin-bottom: 32px; }
  .meta-tags { display: flex; gap: 10px; margin-bottom: 16px; }
  .title { font-size: 3rem; margin-bottom: 24px; line-height: 1.2; }
  
  .action-links { display: flex; gap: 12px; }
  .action-links .btn { display: inline-flex; align-items: center; gap: 8px; padding: 10px 20px; }
  
  .image-container {
    width: 100%; aspect-ratio: 16/9;
    border-radius: var(--radius-lg);
    overflow: hidden; background: var(--bg-elevated);
    border: 1px solid var(--border); margin-bottom: 40px;
  }
  .image-container img { width: 100%; height: 100%; object-fit: cover; }
  .placeholder { width: 100%; height: 100%; display: flex; align-items: center; justify-content: center; color: var(--text-muted); }
  
  .content-grid {
    display: grid; grid-template-columns: 2fr 1fr; gap: 40px;
  }
  
  h3 { font-size: 1.4rem; margin-bottom: 16px; border-bottom: 1px solid var(--border); padding-bottom: 12px; }
  
  .description p { line-height: 1.8; color: var(--text); margin-bottom: 16px; font-size: 1.05rem; }
  
  .tech-card {
    background: var(--bg-card); padding: 24px;
    border-radius: var(--radius); border: 1px solid var(--border);
  }
  .tech-card h3 { border: none; padding: 0; margin-bottom: 16px; font-size: 1.2rem; }
  .tech-list { display: flex; flex-wrap: wrap; gap: 8px; }
  .tech-chip {
    padding: 6px 12px; border-radius: 999px;
    background: var(--bg-elevated); border: 1px solid var(--border);
    font-size: 13px; color: var(--text);
  }
  
  @media (max-width: 768px) {
    .title { font-size: 2.2rem; }
    .content-grid { grid-template-columns: 1fr; gap: 32px; }
  }
</style>
