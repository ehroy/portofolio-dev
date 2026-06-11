<script lang="ts">
  import { onMount } from 'svelte';
  import { articleApi } from '$lib/api';

  let articles: any[] = [];
  let loading = true;
  let showForm = false;
  let editItem: any = null;
  let saving = false;
  let toast = { show: false, msg: '', type: '' };

  let form = {
    title: '',
    excerpt: '',
    content: '',
    cover_image: '',
    tags: '',
    published: false
  };

  onMount(load);

  async function load() {
    loading = true;
    try {
      const res = await fetch('/api/articles', {
        headers: { Authorization: `Bearer ${localStorage.getItem('token')}` }
      });
      const data = await res.json();
      articles = data.data || [];
    } finally {
      loading = false;
    }
  }

  function showToast(msg: string, type = 'success') {
    toast = { show: true, msg, type };
    setTimeout(() => toast = { show: false, msg: '', type: '' }, 3000);
  }

  function openCreate() {
    editItem = null;
    form = { title: '', excerpt: '', content: '', cover_image: '', tags: '', published: false };
    showForm = true;
  }

  function openEdit(item: any) {
    editItem = item;
    const tagsArr = typeof item.tags === 'string' ? JSON.parse(item.tags || '[]') : (item.tags || []);
    form = {
      title: item.title,
      excerpt: item.excerpt || '',
      content: item.content || '',
      cover_image: item.cover_image || '',
      tags: Array.isArray(tagsArr) ? tagsArr.join(', ') : '',
      published: item.published
    };
    showForm = true;
  }

  async function save() {
    if (!form.title) { showToast('Judul wajib diisi', 'error'); return; }
    saving = true;
    try {
      const tagsArr = form.tags.split(',').map((s: string) => s.trim()).filter(Boolean);
      const payload = { ...form, tags: JSON.stringify(tagsArr) };

      if (editItem) {
        await articleApi.update(editItem.ID, payload);
        showToast('Artikel diperbarui!');
      } else {
        await articleApi.create(payload);
        showToast('Artikel dibuat!');
      }
      showForm = false;
      load();
    } catch (e: any) {
      showToast(e.message, 'error');
    } finally {
      saving = false;
    }
  }

  async function togglePublish(item: any) {
    try {
      await articleApi.update(item.ID, { published: !item.published });
      articles = articles.map(a => a.ID === item.ID ? { ...a, published: !a.published } : a);
      showToast(item.published ? 'Artikel disembunyikan' : 'Artikel dipublish!');
    } catch (e: any) {
      showToast(e.message, 'error');
    }
  }

  async function deleteItem(id: number) {
    if (!confirm('Hapus artikel ini?')) return;
    try {
      await articleApi.delete(id);
      articles = articles.filter(a => a.ID !== id);
      showToast('Artikel dihapus!');
    } catch (e: any) {
      showToast(e.message, 'error');
    }
  }

  function parseTags(tags: string): string[] {
    try { return JSON.parse(tags || '[]'); } catch { return []; }
  }

  function formatDate(d: string) {
    return new Date(d).toLocaleDateString('id-ID', { day: 'numeric', month: 'short', year: 'numeric' });
  }
</script>

<svelte:head><title>Admin — Artikel</title></svelte:head>

<div class="page">
  <div class="page-header">
    <div>
      <h1 class="page-title">Artikel</h1>
      <p class="page-desc">{articles.length} artikel · {articles.filter(a => a.published).length} dipublish</p>
    </div>
    <button class="btn btn-primary" on:click={openCreate}>
      <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
        <line x1="12" y1="5" x2="12" y2="19"/><line x1="5" y1="12" x2="19" y2="12"/>
      </svg>
      Tulis Artikel
    </button>
  </div>

  {#if loading}
    <div class="loading"><div class="spinner"></div></div>
  {:else if articles.length === 0}
    <div class="empty-state">
      <div class="empty-icon">📝</div>
      <h3>Belum ada artikel</h3>
      <p>Mulai tulis artikel atau blog post pertama Anda</p>
      <button class="btn btn-primary" on:click={openCreate}>Tulis Artikel</button>
    </div>
  {:else}
    <div class="articles-list">
      {#each articles as article}
        <div class="article-row">
          <div class="article-main">
            <div class="article-row-header">
              <h3 class="article-title-row">{article.title}</h3>
              <span class="status-badge" class:published={article.published}>
                {article.published ? '✅ Published' : '📋 Draft'}
              </span>
            </div>
            <p class="article-excerpt-row">{article.excerpt || 'Tidak ada excerpt'}</p>
            <div class="article-meta-row">
              <span class="meta-item">
                <svg width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                  <circle cx="12" cy="12" r="10"/><polyline points="12 6 12 12 16 14"/>
                </svg>
                {formatDate(article.created_at)}
              </span>
              <span class="meta-item">👁 {article.view_count}</span>
              <span class="meta-item">/{article.slug}</span>
              <div class="article-tags-row">
                {#each parseTags(article.tags).slice(0, 3) as tag}
                  <span class="tag-chip">{tag}</span>
                {/each}
              </div>
            </div>
          </div>

          <div class="article-actions">
            <button
              class="btn btn-xs"
              class:btn-ghost={article.published}
              style={article.published ? 'color: #50c878; border-color: rgba(80,200,120,0.2)' : 'background: rgba(80,200,120,0.1); color: #50c878; border: 1px solid rgba(80,200,120,0.2)'}
              on:click={() => togglePublish(article)}
            >
              {article.published ? 'Sembunyikan' : 'Publish'}
            </button>
            {#if article.published}
              <a href="/articles/{article.slug}" target="_blank" class="btn btn-ghost btn-xs">
                <svg width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                  <path d="M18 13v6a2 2 0 01-2 2H5a2 2 0 01-2-2V8a2 2 0 012-2h6"/>
                  <polyline points="15 3 21 3 21 9"/><line x1="10" y1="14" x2="21" y2="3"/>
                </svg>
                Lihat
              </a>
            {/if}
            <button class="btn btn-ghost btn-xs" on:click={() => openEdit(article)}>
              <svg width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                <path d="M11 4H4a2 2 0 00-2 2v14a2 2 0 002 2h14a2 2 0 002-2v-7"/>
                <path d="M18.5 2.5a2.121 2.121 0 013 3L12 15l-4 1 1-4 9.5-9.5z"/>
              </svg>
              Edit
            </button>
            <button class="btn btn-danger btn-xs" on:click={() => deleteItem(article.ID)}>
              <svg width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                <polyline points="3 6 5 6 21 6"/>
                <path d="M19 6l-1 14H6L5 6M10 11v6M14 11v6"/><path d="M9 6V4h6v2"/>
              </svg>
              Hapus
            </button>
          </div>
        </div>
      {/each}
    </div>
  {/if}
</div>

<!-- Form Modal -->
{#if showForm}
  <div class="modal-overlay" on:click|self={() => showForm = false}>
    <div class="modal">
      <div class="modal-header">
        <h2>{editItem ? 'Edit Artikel' : 'Tulis Artikel Baru'}</h2>
        <button class="close-btn" on:click={() => showForm = false}>×</button>
      </div>

      <div class="modal-body">
        <div class="form-group">
          <label>Judul Artikel *</label>
          <input class="form-control" bind:value={form.title} placeholder="Tulis judul artikel yang menarik..." />
        </div>
        <div class="form-group" style="margin-top: 16px">
          <label>Excerpt / Ringkasan</label>
          <textarea class="form-control" bind:value={form.excerpt} placeholder="Ringkasan singkat artikel ini..." rows="2"></textarea>
        </div>
        <div class="form-group" style="margin-top: 16px">
          <label>Konten (Markdown didukung)</label>
          <textarea
            class="form-control content-editor"
            bind:value={form.content}
            placeholder="Tulis konten artikel Anda di sini...&#10;&#10;## Heading&#10;&#10;Paragraf biasa...&#10;&#10;**Bold** dan *italic* didukung."
            rows="12"
          ></textarea>
        </div>
        <div class="form-group" style="margin-top: 16px">
          <label>URL Cover Image</label>
          <input class="form-control" bind:value={form.cover_image} placeholder="https://example.com/image.jpg" />
          {#if form.cover_image}
            <img src={form.cover_image} alt="preview" class="cover-preview" on:error={(e) => e.currentTarget.style.display='none'} />
          {/if}
        </div>
        <div class="form-group" style="margin-top: 16px">
          <label>Tags (pisahkan koma)</label>
          <input class="form-control" bind:value={form.tags} placeholder="Golang, Web Development, Tutorial..." />
        </div>
        <div class="form-group" style="margin-top: 16px">
          <label class="checkbox-label">
            <input type="checkbox" bind:checked={form.published} />
            <span>Publish sekarang (langsung tampil di website)</span>
          </label>
        </div>
      </div>

      <div class="modal-footer">
        <button class="btn btn-ghost" on:click={() => showForm = false}>Batal</button>
        <button class="btn btn-primary" on:click={save} disabled={saving}>
          {#if saving}<div class="spinner" style="width:14px;height:14px;border-width:2px"></div>{/if}
          {saving ? 'Menyimpan...' : (editItem ? 'Perbarui Artikel' : 'Simpan Artikel')}
        </button>
      </div>
    </div>
  </div>
{/if}

{#if toast.show}
  <div class="toast {toast.type === 'error' ? 'toast-error' : 'toast-success'}">{toast.msg}</div>
{/if}

<style>
  .page { max-width: 1000px; }
  .page-header { display: flex; align-items: flex-start; justify-content: space-between; margin-bottom: 32px; }
  .page-title { font-size: 1.8rem; margin-bottom: 4px; }
  .page-desc { font-size: 13px; color: var(--text-muted); }
  .loading { display: flex; justify-content: center; padding: 60px; }

  .empty-state { text-align: center; padding: 80px; color: var(--text-muted); }
  .empty-icon { font-size: 48px; margin-bottom: 16px; }
  .empty-state h3 { font-size: 1.2rem; margin-bottom: 8px; color: var(--text); }
  .empty-state p { margin-bottom: 24px; }

  .articles-list { display: flex; flex-direction: column; gap: 12px; }

  .article-row {
    display: flex;
    gap: 20px;
    align-items: flex-start;
    justify-content: space-between;
    padding: 20px;
    background: var(--bg-card);
    border: 1px solid var(--border);
    border-radius: var(--radius-lg);
    transition: border-color var(--transition);
  }

  .article-row:hover { border-color: var(--accent); }

  .article-main { flex: 1; min-width: 0; }

  .article-row-header {
    display: flex;
    align-items: center;
    gap: 10px;
    margin-bottom: 6px;
    flex-wrap: wrap;
  }

  .article-title-row { font-size: 1rem; font-weight: 600; }

  .status-badge {
    padding: 3px 10px;
    border-radius: 999px;
    font-size: 11px;
    font-weight: 600;
    background: rgba(100, 100, 120, 0.15);
    color: var(--text-muted);
    border: 1px solid var(--border);
    flex-shrink: 0;
  }

  .status-badge.published {
    background: rgba(80, 200, 120, 0.1);
    color: #50c878;
    border-color: rgba(80, 200, 120, 0.2);
  }

  .article-excerpt-row {
    font-size: 13px;
    color: var(--text-muted);
    margin-bottom: 10px;
    display: -webkit-box;
    -webkit-line-clamp: 1;
    -webkit-box-orient: vertical;
    overflow: hidden;
  }

  .article-meta-row {
    display: flex;
    align-items: center;
    gap: 14px;
    flex-wrap: wrap;
  }

  .meta-item {
    display: flex;
    align-items: center;
    gap: 4px;
    font-size: 12px;
    color: var(--text-dim);
  }

  .article-tags-row { display: flex; gap: 4px; flex-wrap: wrap; }

  .tag-chip {
    padding: 2px 8px;
    border-radius: 999px;
    background: var(--accent-glow);
    color: var(--accent);
    border: 1px solid rgba(124, 106, 255, 0.2);
    font-size: 11px;
  }

  .article-actions {
    display: flex;
    gap: 6px;
    align-items: center;
    flex-shrink: 0;
    flex-wrap: wrap;
    justify-content: flex-end;
  }

  .btn-xs { padding: 6px 10px; font-size: 12px; }

  /* Modal */
  .modal-overlay {
    position: fixed; inset: 0;
    background: rgba(0, 0, 0, 0.75);
    backdrop-filter: blur(4px);
    display: flex; align-items: center; justify-content: center;
    z-index: 1000;
    padding: 24px;
  }

  .modal {
    background: var(--bg-card);
    border: 1px solid var(--border);
    border-radius: 20px;
    width: 100%;
    max-width: 720px;
    max-height: 90vh;
    overflow-y: auto;
  }

  .modal-header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 24px 24px 0;
    margin-bottom: 24px;
  }

  .modal-header h2 { font-size: 1.3rem; }

  .close-btn {
    background: none; border: none;
    font-size: 24px; color: var(--text-muted);
    cursor: pointer; line-height: 1; padding: 4px;
    transition: color var(--transition);
  }

  .close-btn:hover { color: var(--text); }

  .modal-body { padding: 0 24px; }
  .modal-footer {
    display: flex; justify-content: flex-end; gap: 10px;
    padding: 24px; border-top: 1px solid var(--border); margin-top: 24px;
  }

  .content-editor {
    font-family: 'Fira Code', 'Courier New', monospace;
    font-size: 13px;
    line-height: 1.7;
    min-height: 280px;
  }

  .cover-preview {
    margin-top: 10px;
    width: 100%;
    max-height: 160px;
    object-fit: cover;
    border-radius: var(--radius);
    border: 1px solid var(--border);
  }

  .checkbox-label {
    display: flex !important;
    flex-direction: row !important;
    align-items: center;
    gap: 10px;
    cursor: pointer;
    color: var(--text);
    font-size: 14px;
  }

  .checkbox-label input { width: auto; accent-color: var(--accent); }

  @media (max-width: 768px) {
    .article-row { flex-direction: column; }
    .article-actions { width: 100%; justify-content: flex-start; }
  }
</style>
