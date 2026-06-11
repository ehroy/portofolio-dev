<script lang="ts">
  import { onMount } from 'svelte';
  import { articleApi } from '$lib/api';

  let articles: any[] = [];
  let loading = true;
  let search = '';

  onMount(async () => {
    try {
      const res = await articleApi.list();
      articles = res.data || [];
    } finally {
      loading = false;
    }
  });

  $: filtered = articles.filter((a: any) =>
    a.title.toLowerCase().includes(search.toLowerCase()) ||
    a.excerpt?.toLowerCase().includes(search.toLowerCase())
  );

  function parseTags(tags: string): string[] {
    try { return JSON.parse(tags || '[]'); } catch { return []; }
  }
</script>

<svelte:head><title>Artikel — Blog & Tulisan</title></svelte:head>

<main class="main">
  <div class="container">
    <div class="page-header">
      <div class="section-tag">Blog & Tulisan</div>
      <h1 class="page-title">Artikel</h1>
      <p class="page-desc">Berbagi pengetahuan, pengalaman, dan insight seputar teknologi dan pengembangan software.</p>
      <div class="search-wrap">
        <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
          <circle cx="11" cy="11" r="8"/><path d="m21 21-4.35-4.35"/>
        </svg>
        <input class="search-input" bind:value={search} placeholder="Cari artikel..." />
      </div>
    </div>

    {#if loading}
      <div class="loading"><div class="spinner"></div></div>
    {:else if filtered.length === 0}
      <div class="empty">
        {search ? `Tidak ada artikel untuk "${search}"` : 'Belum ada artikel.'}
      </div>
    {:else}
      <div class="articles-list">
        {#each filtered as article}
          <a href="/articles/{article.slug}" class="article-card">
            {#if article.cover_image}
              <img src={article.cover_image} alt={article.title} class="article-cover" />
            {:else}
              <div class="article-cover-placeholder">
                <svg width="32" height="32" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1">
                  <path d="M14 2H6a2 2 0 00-2 2v16a2 2 0 002 2h12a2 2 0 002-2V8z"/>
                  <polyline points="14 2 14 8 20 8"/>
                </svg>
              </div>
            {/if}
            <div class="article-content">
              <div class="article-tags">
                {#each parseTags(article.tags).slice(0, 3) as tag}
                  <span class="badge badge-accent">{tag}</span>
                {/each}
              </div>
              <h2 class="article-title">{article.title}</h2>
              <p class="article-excerpt">{article.excerpt}</p>
              <div class="article-footer">
                <span class="article-date">
                  {new Date(article.published_at || article.created_at).toLocaleDateString('id-ID', { day: 'numeric', month: 'long', year: 'numeric' })}
                </span>
                <span class="article-views">👁 {article.view_count} views</span>
                <span class="article-read">Baca →</span>
              </div>
            </div>
          </a>
        {/each}
      </div>
    {/if}
  </div>
</main>

<style>
  .main { padding: 60px 0; }
  .page-header { text-align: center; margin-bottom: 48px; }
  .page-title { font-size: 3rem; margin: 12px 0 16px; }
  .page-desc { color: var(--text-muted); max-width: 500px; margin: 0 auto 24px; }

  .search-wrap {
    position: relative;
    max-width: 400px;
    margin: 0 auto;
  }

  .search-wrap svg {
    position: absolute;
    left: 14px; top: 50%;
    transform: translateY(-50%);
    color: var(--text-dim);
    pointer-events: none;
  }

  .search-input {
    width: 100%;
    padding: 10px 14px 10px 40px;
    background: var(--bg-card);
    border: 1px solid var(--border);
    border-radius: 999px;
    color: var(--text);
    font-size: 14px;
    transition: var(--transition);
  }

  .search-input:focus {
    outline: none;
    border-color: var(--accent);
    box-shadow: 0 0 0 3px var(--accent-glow);
  }

  .loading, .empty { display: flex; justify-content: center; padding: 80px; color: var(--text-muted); }

  .articles-list { display: flex; flex-direction: column; gap: 20px; }

  .article-card {
    display: grid;
    grid-template-columns: 280px 1fr;
    gap: 24px;
    background: var(--bg-card);
    border: 1px solid var(--border);
    border-radius: var(--radius-lg);
    overflow: hidden;
    transition: transform var(--transition), border-color var(--transition);
  }

  .article-card:hover { transform: translateX(4px); border-color: var(--accent); }

  .article-cover { width: 280px; height: 200px; object-fit: cover; }
  .article-cover-placeholder {
    width: 280px; height: 200px;
    background: var(--bg-elevated);
    display: flex; align-items: center; justify-content: center;
    color: var(--text-dim);
  }

  .article-content { padding: 24px 24px 24px 0; display: flex; flex-direction: column; justify-content: space-between; }

  .article-tags { display: flex; gap: 8px; flex-wrap: wrap; margin-bottom: 12px; }

  .article-title {
    font-size: 1.3rem;
    margin-bottom: 12px;
    transition: color var(--transition);
  }

  .article-card:hover .article-title { color: var(--accent); }

  .article-excerpt { font-size: 14px; color: var(--text-muted); line-height: 1.6; display: -webkit-box; -webkit-line-clamp: 2; -webkit-box-orient: vertical; overflow: hidden; }

  .article-footer {
    display: flex;
    align-items: center;
    gap: 16px;
    margin-top: 16px;
    padding-top: 16px;
    border-top: 1px solid var(--border);
    font-size: 13px;
    color: var(--text-muted);
  }

  .article-read { margin-left: auto; color: var(--accent); font-weight: 500; }

  @media (max-width: 768px) {
    .article-card { grid-template-columns: 1fr; }
    .article-cover, .article-cover-placeholder { width: 100%; height: 200px; }
    .article-content { padding: 20px; }
  }
</style>
