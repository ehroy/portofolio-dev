<script lang="ts">
  import { onMount } from 'svelte';
  import { page } from '$app/stores';
  import { articleApi } from '$lib/api';

  let article: any = null;
  let loading = true;
  let error = '';

  onMount(async () => {
    try {
      const res = await articleApi.get($page.params.slug);
      article = res.data;
    } catch (e: any) {
      error = e.message;
    } finally {
      loading = false;
    }
  });

  function parseTags(tags: string): string[] {
    try { return JSON.parse(tags || '[]'); } catch { return []; }
  }

  function renderMarkdown(content: string): string {
    // Simple markdown rendering (you can use marked library instead)
    return content
      .replace(/^### (.+)$/gm, '<h3>$1</h3>')
      .replace(/^## (.+)$/gm, '<h2>$1</h2>')
      .replace(/^# (.+)$/gm, '<h1>$1</h1>')
      .replace(/\*\*(.+?)\*\*/g, '<strong>$1</strong>')
      .replace(/\*(.+?)\*/g, '<em>$1</em>')
      .replace(/`(.+?)`/g, '<code>$1</code>')
      .replace(/\n\n/g, '</p><p>')
      .replace(/^(.+)$/gm, (line) => {
        if (line.startsWith('<h') || line.startsWith('<p') || line.startsWith('</p>')) return line;
        return line;
      });
  }
</script>

<svelte:head>
  <title>{article?.title || 'Artikel'}</title>
  {#if article?.excerpt}<meta name="description" content={article.excerpt} />{/if}
</svelte:head>

<main class="main">
  <div class="container">
    <a href="/articles" class="back-link">← Kembali ke Artikel</a>

    {#if loading}
      <div class="loading"><div class="spinner"></div></div>
    {:else if error}
      <div class="error-state">
        <h2>Artikel tidak ditemukan</h2>
        <a href="/articles" class="btn btn-primary">Kembali</a>
      </div>
    {:else if article}
      <article class="article">
        {#if article.cover_image}
          <img src={article.cover_image} alt={article.title} class="article-cover" />
        {/if}

        <div class="article-header">
          <div class="article-tags">
            {#each parseTags(article.tags) as tag}
              <span class="badge badge-accent">{tag}</span>
            {/each}
          </div>
          <h1 class="article-title">{article.title}</h1>
          <p class="article-excerpt">{article.excerpt}</p>
          <div class="article-meta">
            <span>
              {new Date(article.published_at || article.created_at).toLocaleDateString('id-ID', {
                weekday: 'long', day: 'numeric', month: 'long', year: 'numeric'
              })}
            </span>
            <span>·</span>
            <span>👁 {article.view_count} views</span>
          </div>
        </div>

        <div class="article-divider"></div>

        <div class="article-content prose">
          {@html renderMarkdown(article.content || '')}
        </div>
      </article>
    {/if}
  </div>
</main>

<style>
  .main { padding: 40px 0 80px; }
  .container { max-width: 780px; }

  .back-link {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    color: var(--text-muted);
    font-size: 14px;
    margin-bottom: 32px;
    transition: color var(--transition);
  }

  .back-link:hover { color: var(--accent); }

  .loading { display: flex; justify-content: center; padding: 80px; }

  .error-state {
    text-align: center;
    padding: 80px;
    color: var(--text-muted);
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 20px;
  }

  .article-cover {
    width: 100%;
    max-height: 400px;
    object-fit: cover;
    border-radius: var(--radius-lg);
    margin-bottom: 40px;
    border: 1px solid var(--border);
  }

  .article-header { margin-bottom: 32px; }

  .article-tags { display: flex; gap: 8px; flex-wrap: wrap; margin-bottom: 16px; }

  .article-title {
    font-size: clamp(2rem, 4vw, 2.8rem);
    line-height: 1.2;
    margin-bottom: 16px;
  }

  .article-excerpt {
    font-size: 1.1rem;
    color: var(--text-muted);
    line-height: 1.7;
    margin-bottom: 20px;
  }

  .article-meta {
    display: flex;
    align-items: center;
    gap: 10px;
    font-size: 13px;
    color: var(--text-muted);
  }

  .article-divider {
    height: 1px;
    background: linear-gradient(to right, var(--accent), transparent);
    margin-bottom: 40px;
    opacity: 0.3;
  }

  .prose :global(h1), .prose :global(h2), .prose :global(h3) {
    font-family: var(--font-display);
    margin: 2em 0 0.5em;
    color: var(--text);
  }

  .prose :global(h2) { font-size: 1.6rem; }
  .prose :global(h3) { font-size: 1.3rem; }

  .prose :global(p) {
    color: var(--text-muted);
    line-height: 1.8;
    margin-bottom: 1.2em;
  }

  .prose :global(strong) { color: var(--text); font-weight: 600; }
  .prose :global(em) { color: var(--accent); font-style: italic; }

  .prose :global(code) {
    background: var(--bg-elevated);
    border: 1px solid var(--border);
    padding: 2px 6px;
    border-radius: 4px;
    font-size: 0.9em;
    color: var(--accent-2);
  }
</style>
