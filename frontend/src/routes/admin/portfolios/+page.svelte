<script lang="ts">
  import { onMount } from 'svelte';
  import { portfolioApi } from '$lib/api';

  let portfolios: any[] = [];
  let loading = true;
  let showForm = false;
  let editItem: any = null;
  let saving = false;
  let toast = { show: false, msg: '', type: '' };
  let imageFile: FileList | null = null;
  let uploadingId: number | null = null;

  let form = {
    title: '',
    description: '',
    tech_stack: '',
    project_url: '',
    github_url: '',
    category: '',
    featured: false,
    order: 0
  };

  onMount(load);

  async function load() {
    loading = true;
    const res = await portfolioApi.list();
    portfolios = res.data || [];
    loading = false;
  }

  function showToast(msg: string, type = 'success') {
    toast = { show: true, msg, type };
    setTimeout(() => toast = { show: false, msg: '', type: '' }, 3000);
  }

  function openCreate() {
    editItem = null;
    form = { title: '', description: '', tech_stack: '', project_url: '', github_url: '', category: '', featured: false, order: 0 };
    showForm = true;
  }

  function openEdit(item: any) {
    editItem = item;
    const techArr = typeof item.tech_stack === 'string' ? JSON.parse(item.tech_stack || '[]') : item.tech_stack;
    form = {
      title: item.title,
      description: item.description,
      tech_stack: Array.isArray(techArr) ? techArr.join(', ') : '',
      project_url: item.project_url,
      github_url: item.github_url,
      category: item.category,
      featured: item.featured,
      order: item.order
    };
    showForm = true;
  }

  async function save() {
    if (!form.title) { showToast('Judul wajib diisi', 'error'); return; }
    saving = true;
    try {
      const techArr = form.tech_stack.split(',').map(s => s.trim()).filter(Boolean);
      const payload = { ...form, tech_stack: JSON.stringify(techArr) };

      if (editItem) {
        await portfolioApi.update(editItem.ID, payload);
        showToast('Portfolio diperbarui!');
      } else {
        await portfolioApi.create(payload);
        showToast('Portfolio ditambahkan!');
      }
      showForm = false;
      load();
    } catch (e: any) {
      showToast(e.message, 'error');
    } finally {
      saving = false;
    }
  }

  async function deleteItem(id: number) {
    if (!confirm('Hapus portfolio ini?')) return;
    try {
      await portfolioApi.delete(id);
      portfolios = portfolios.filter(p => p.ID !== id);
      showToast('Portfolio dihapus!');
    } catch (e: any) {
      showToast(e.message, 'error');
    }
  }

  async function uploadImage(id: number) {
    if (!imageFile?.[0]) return;
    uploadingId = id;
    try {
      const res = await portfolioApi.uploadImage(id, imageFile[0]);
      portfolios = portfolios.map(p => p.ID === id ? { ...p, image_url: res.image_url } : p);
      if (editItem && editItem.ID === id) {
        editItem.image_url = res.image_url;
      }
      showToast('Gambar diupload!');
    } catch (e: any) {
      showToast(e.message, 'error');
    } finally {
      uploadingId = null;
      imageFile = null;
    }
  }

  function parseTech(s: string): string[] {
    try { return JSON.parse(s || '[]'); } catch { return []; }
  }
</script>

<svelte:head><title>Admin — Portfolio</title></svelte:head>

<div class="page">
  <div class="page-header">
    <div>
      <h1 class="page-title">Portfolio</h1>
      <p class="page-desc">{portfolios.length} proyek</p>
    </div>
    <button class="btn btn-primary" on:click={openCreate}>
      <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><line x1="12" y1="5" x2="12" y2="19"/><line x1="5" y1="12" x2="19" y2="12"/></svg>
      Tambah Portfolio
    </button>
  </div>

  {#if loading}
    <div class="loading"><div class="spinner"></div></div>
  {:else if portfolios.length === 0}
    <div class="empty-state">
      <div class="empty-icon">🎨</div>
      <h3>Belum ada portfolio</h3>
      <p>Tambahkan proyek pertama Anda</p>
      <button class="btn btn-primary" on:click={openCreate}>Tambah Portfolio</button>
    </div>
  {:else}
    <div class="porto-table">
      {#each portfolios as item}
        <div class="porto-row">
          <div class="porto-img">
            {#if item.image_url}
              <img src={item.image_url} alt={item.title} />
            {:else}
              <div class="porto-img-empty">
                <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5">
                  <rect x="3" y="3" width="18" height="18" rx="2"/><circle cx="8.5" cy="8.5" r="1.5"/>
                  <polyline points="21 15 16 10 5 21"/>
                </svg>
              </div>
            {/if}
          </div>
          <div class="porto-info">
            <div class="porto-row-header">
              <h3 class="porto-name">{item.title}</h3>
              {#if item.featured}<span class="badge" style="background:rgba(255,200,0,.1);color:#ffc800;border:1px solid rgba(255,200,0,.2)">⭐ Unggulan</span>{/if}
              {#if item.category}<span class="badge badge-accent">{item.category}</span>{/if}
            </div>
            <p class="porto-desc">{item.description || '-'}</p>
            <div class="porto-tech">
              {#each parseTech(item.tech_stack) as tech}
                <span class="tech-chip">{tech}</span>
              {/each}
            </div>
          </div>
          <div class="porto-actions">
            <label class="btn btn-outline btn-xs" style="cursor:pointer; display:inline-flex; align-items:center;" title="Upload gambar">
              <input type="file" accept="image/*" style="display:none" on:change={(e) => { imageFile = e.currentTarget.files; uploadImage(item.ID); }} />
              {#if uploadingId === item.ID}
                <div class="spinner" style="width:12px;height:12px;border-width:2px;margin-right:4px;"></div>
                Upload...
              {:else}
                <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" style="margin-right:4px;"><path d="M21 15v4a2 2 0 01-2 2H5a2 2 0 01-2-2v-4M17 8l-5-5-5 5M12 3v12"/></svg>
                Gambar
              {/if}
            </label>
            {#if item.project_url}
              <a href={item.project_url} target="_blank" class="btn btn-ghost btn-xs" title="Live Demo">
                <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M18 13v6a2 2 0 01-2 2H5a2 2 0 01-2-2V8a2 2 0 012-2h6"/><polyline points="15 3 21 3 21 9"/><line x1="10" y1="14" x2="21" y2="3"/></svg>
              </a>
            {/if}
            <button class="btn btn-ghost btn-xs" on:click={() => openEdit(item)}>
              <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M11 4H4a2 2 0 00-2 2v14a2 2 0 002 2h14a2 2 0 002-2v-7"/><path d="M18.5 2.5a2.121 2.121 0 013 3L12 15l-4 1 1-4 9.5-9.5z"/></svg>
              Edit
            </button>
            <button class="btn btn-danger btn-xs" on:click={() => deleteItem(item.ID)}>
              <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><polyline points="3 6 5 6 21 6"/><path d="M19 6l-1 14H6L5 6M10 11v6M14 11v6"/><path d="M9 6V4h6v2"/></svg>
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
        <h2>{editItem ? 'Edit Portfolio' : 'Tambah Portfolio'}</h2>
        <button class="close-btn" on:click={() => showForm = false}>×</button>
      </div>

      <div class="modal-body">
        <div class="form-grid">
          <div class="form-group span-2">
            <label>Judul Proyek *</label>
            <input class="form-control" bind:value={form.title} placeholder="Nama proyek Anda" />
          </div>
          <div class="form-group">
            <label>Kategori</label>
            <input class="form-control" bind:value={form.category} placeholder="Web, Mobile, etc." />
          </div>
          <div class="form-group">
            <label>Urutan Tampil</label>
            <input type="number" class="form-control" bind:value={form.order} min="0" />
          </div>
          <div class="form-group span-2">
            <label>Deskripsi</label>
            <textarea class="form-control" bind:value={form.description} placeholder="Ceritakan tentang proyek ini..." rows="3"></textarea>
          </div>
          <div class="form-group span-2">
            <label>Tech Stack (pisahkan koma)</label>
            <input class="form-control" bind:value={form.tech_stack} placeholder="Golang, PostgreSQL, Docker..." />
          </div>
          <div class="form-group">
            <label>URL Live Demo</label>
            <input class="form-control" bind:value={form.project_url} placeholder="https://..." />
          </div>
          <div class="form-group">
            <label>URL GitHub</label>
            <input class="form-control" bind:value={form.github_url} placeholder="https://github.com/..." />
          </div>
          <div class="form-group span-2">
            <label class="checkbox-label">
              <input type="checkbox" bind:checked={form.featured} />
              <span>Tandai sebagai portfolio unggulan</span>
            </label>
          </div>
          {#if editItem}
            <div class="form-group span-2">
              <label>Upload/Ubah Gambar Portfolio</label>
              <div style="display:flex; align-items:center; gap: 12px; margin-top: 4px;">
                {#if editItem.image_url}
                  <img src={editItem.image_url} alt="Current" style="height:40px; border-radius:4px; object-fit:cover;" />
                {/if}
                <input type="file" accept="image/*" class="form-control" on:change={(e) => { imageFile = e.currentTarget.files; uploadImage(editItem.ID); }} style="padding: 4px;" />
                {#if uploadingId === editItem.ID}
                  <span class="spinner" style="width:16px;height:16px;border-width:2px"></span>
                {/if}
              </div>
              <small style="color:var(--text-muted); display:block; margin-top:4px;">Gambar akan langsung terupload dan tersimpan ke portfolio ini.</small>
            </div>
          {:else}
            <div class="form-group span-2">
              <p style="color:var(--text-muted); font-size:13px; margin:0; padding:12px; background:var(--bg-elevated); border-radius:6px; border:1px dashed var(--border);">
                💡 <strong>Tips:</strong> Untuk mengupload gambar, silakan <strong>Simpan</strong> portfolio ini terlebih dahulu. Setelah tersimpan, Anda bisa menambahkan gambar melalui tombol "Edit" atau tombol "Gambar" di daftar portfolio.
              </p>
            </div>
          {/if}
        </div>
      </div>

      <div class="modal-footer">
        <button class="btn btn-ghost" on:click={() => showForm = false}>Batal</button>
        <button class="btn btn-primary" on:click={save} disabled={saving}>
          {saving ? 'Menyimpan...' : (editItem ? 'Perbarui' : 'Simpan')}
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

  .porto-table { display: flex; flex-direction: column; gap: 12px; }

  .porto-row {
    display: grid;
    grid-template-columns: 120px 1fr auto;
    gap: 20px;
    align-items: start;
    padding: 16px;
    background: var(--bg-card);
    border: 1px solid var(--border);
    border-radius: var(--radius-lg);
    transition: border-color var(--transition);
  }

  .porto-row:hover { border-color: var(--accent); }

  .porto-img { width: 120px; height: 80px; border-radius: var(--radius); overflow: hidden; background: var(--bg-elevated); flex-shrink: 0; }
  .porto-img img { width: 100%; height: 100%; object-fit: cover; }
  .porto-img-empty { width: 100%; height: 100%; display: flex; align-items: center; justify-content: center; color: var(--text-dim); }

  .porto-row-header { display: flex; align-items: center; gap: 8px; margin-bottom: 6px; flex-wrap: wrap; }
  .porto-name { font-size: 1rem; font-weight: 600; }
  .porto-desc { font-size: 13px; color: var(--text-muted); margin-bottom: 10px; display: -webkit-box; -webkit-line-clamp: 1; -webkit-box-orient: vertical; overflow: hidden; }
  .porto-tech { display: flex; flex-wrap: wrap; gap: 4px; }
  .tech-chip { padding: 2px 8px; border-radius: 999px; background: var(--bg-elevated); border: 1px solid var(--border); font-size: 11px; color: var(--text-muted); }

  .porto-actions { display: flex; gap: 6px; align-items: center; flex-shrink: 0; }

  .btn-xs { padding: 6px 10px; font-size: 12px; }

  /* Modal */
  .modal-overlay {
    position: fixed; inset: 0;
    background: rgba(0, 0, 0, 0.7);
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
    max-width: 640px;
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
    cursor: pointer; line-height: 1;
    padding: 4px;
    transition: color var(--transition);
  }

  .close-btn:hover { color: var(--text); }

  .modal-body { padding: 0 24px; }
  .modal-footer { display: flex; justify-content: flex-end; gap: 10px; padding: 24px; border-top: 1px solid var(--border); margin-top: 24px; }

  .form-grid { display: grid; grid-template-columns: repeat(2, 1fr); gap: 16px; }
  .span-2 { grid-column: span 2; }

  .checkbox-label {
    display: flex !important;
    flex-direction: row !important;
    align-items: center;
    gap: 10px;
    cursor: pointer;
    color: var(--text);
  }

  .checkbox-label input { width: auto; accent-color: var(--accent); }

  @media (max-width: 768px) {
    .porto-row { grid-template-columns: 1fr; }
    .porto-img { width: 100%; height: 160px; }
    .form-grid { grid-template-columns: 1fr; }
    .span-2 { grid-column: span 1; }
  }
</style>
