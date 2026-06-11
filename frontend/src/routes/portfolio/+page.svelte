<script lang="ts">
  import { onMount } from 'svelte';
  import { portfolioApi } from '$lib/api';

  let portfolios: any[] = [];
  let filtered: any[] = [];
  let loading = true;
  let activeCategory = 'Semua';

  let categories: string[] = ['Semua'];

  onMount(async () => {
    try {
      const res = await portfolioApi.list();
      portfolios = res.data || [];
      filtered = portfolios;
      const cats = [...new Set(portfolios.map((p: any) => p.category).filter(Boolean))];
      categories = ['Semua', ...cats];
    } finally {
      loading = false;
    }
  });

  function filterByCategory(cat: string) {
    activeCategory = cat;
    filtered = cat === 'Semua' ? portfolios : portfolios.filter((p: any) => p.category === cat);
  }

  function parseTech(s: string): string[] {
    try { return JSON.parse(s || '[]'); } catch { return []; }
  }
</script>

<svelte:head><title>Portfolio — Karya Saya</title></svelte:head>

<main class="main">
  <div class="container">
    <div class="page-header">
      <div class="section-tag">Semua Karya</div>
      <h1 class="page-title">Portfolio Saya</h1>
      <p class="page-desc">Kumpulan proyek yang telah saya kerjakan, dari web app hingga mobile app.</p>
    </div>

    <div class="category-tabs">
      {#each categories as cat}
        <button class="cat-btn" class:active={activeCategory === cat} on:click={() => filterByCategory(cat)}>
          {cat}
        </button>
      {/each}
    </div>

    {#if loading}
      <div class="loading"><div class="spinner"></div></div>
    {:else if filtered.length === 0}
      <div class="empty">Belum ada portfolio.</div>
    {:else}
      <div class="portfolio-grid">
        {#each filtered as item}
          <div class="porto-card">
            <div class="porto-img">
              {#if item.image_url}
                <img src={item.image_url} alt={item.title} />
              {:else}
                <div class="porto-placeholder">
                  <svg width="48" height="48" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1">
                    <rect x="3" y="3" width="18" height="18" rx="2"/><circle cx="8.5" cy="8.5" r="1.5"/>
                    <polyline points="21 15 16 10 5 21"/>
                  </svg>
                </div>
              {/if}
              {#if item.featured}
                <span class="featured-badge">⭐ Unggulan</span>
              {/if}
              <div class="porto-overlay">
                <div class="porto-links">
                  {#if item.project_url}<a href={item.project_url} target="_blank" class="btn btn-primary">Live Demo</a>{/if}
                  {#if item.github_url}<a href={item.github_url} target="_blank" class="btn btn-ghost" style="background:rgba(255,255,255,0.1); border:none; color:white;">GitHub</a>{/if}
                </div>
              </div>
            </div>
            <div class="porto-body">
              <div class="porto-meta">
                <span class="badge badge-accent">{item.category || 'Web'}</span>
              </div>
              <h3 class="porto-title">{item.title}</h3>
              <p class="porto-desc">{item.description}</p>
              <div class="tech-stack">
                {#each parseTech(item.tech_stack) as tech}
                  <span class="tech-tag">{tech}</span>
                {/each}
              </div>
              <div style="margin-top: 20px; display: flex; justify-content: flex-end;">
                <a href={`/portfolio/${item.ID}`} style="font-size: 13px; font-weight: 600; color: var(--accent); display: inline-flex; align-items: center; gap: 4px; transition: opacity 0.2s;" on:mouseover={(e) => e.currentTarget.style.opacity = '0.7'} on:mouseout={(e) => e.currentTarget.style.opacity = '1'}>
                  Lihat Detail 
                  <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M5 12h14M12 5l7 7-7 7"/></svg>
                </a>
              </div>
            </div>
          </div>
        {/each}
      </div>
    {/if}
  </div>
</main>

<style>
  .main { padding: 60px 0; }
  .page-header { text-align: center; margin-bottom: 48px; }
  .page-title { font-size: 3rem; margin: 12px 0 16px; }
  .page-desc { color: var(--text-muted); max-width: 500px; margin: 0 auto; }

  .category-tabs { display: flex; gap: 10px; flex-wrap: wrap; justify-content: center; margin-bottom: 40px; }

  .cat-btn {
    padding: 8px 20px;
    border-radius: 999px;
    border: 1px solid var(--border);
    background: transparent;
    color: var(--text-muted);
    font-size: 13px;
    font-weight: 500;
    transition: var(--transition);
  }

  .cat-btn:hover { border-color: var(--accent); color: var(--text); }
  .cat-btn.active { background: var(--accent); border-color: var(--accent); color: white; }

  .loading, .empty { display: flex; justify-content: center; padding: 80px; color: var(--text-muted); }

  .portfolio-grid { display: grid; grid-template-columns: repeat(3, 1fr); gap: 24px; }

  .porto-card {
    background: var(--bg-card);
    border: 1px solid var(--border);
    border-radius: var(--radius-lg);
    overflow: hidden;
    transition: transform var(--transition), border-color var(--transition);
  }

  .porto-card:hover { transform: translateY(-4px); border-color: var(--accent); }

  .porto-img { position: relative; aspect-ratio: 16/9; overflow: hidden; background: var(--bg-elevated); }
  .porto-img img { width: 100%; height: 100%; object-fit: cover; transition: transform 0.4s; }
  .porto-card:hover .porto-img img { transform: scale(1.05); }
  .porto-placeholder { width: 100%; height: 100%; display: flex; align-items: center; justify-content: center; color: var(--text-dim); }

  .featured-badge {
    position: absolute; top: 12px; left: 12px;
    background: rgba(255, 200, 0, 0.15);
    color: #ffc800;
    border: 1px solid rgba(255, 200, 0, 0.2);
    border-radius: 999px;
    padding: 4px 10px;
    font-size: 11px;
    font-weight: 600;
  }

  .porto-overlay {
    position: absolute; inset: 0;
    background: rgba(10, 10, 15, 0.85);
    display: flex; align-items: center; justify-content: center;
    opacity: 0; transition: opacity var(--transition);
    gap: 10px;
  }

  .porto-card:hover .porto-overlay { opacity: 1; }

  .porto-body { padding: 20px; }
  .porto-meta { margin-bottom: 10px; }
  .porto-title { font-size: 1.1rem; margin-bottom: 8px; }
  .porto-desc { font-size: 13px; color: var(--text-muted); line-height: 1.6; margin-bottom: 16px; display: -webkit-box; -webkit-line-clamp: 2; -webkit-box-orient: vertical; overflow: hidden; }

  .tech-stack { display: flex; flex-wrap: wrap; gap: 6px; }
  .tech-tag { padding: 3px 10px; border-radius: 999px; background: var(--bg-elevated); border: 1px solid var(--border); font-size: 11px; color: var(--text-muted); }

  @media (max-width: 1024px) { .portfolio-grid { grid-template-columns: repeat(2, 1fr); } }
  @media (max-width: 640px) { .portfolio-grid { grid-template-columns: 1fr; } }
</style>
