<script lang="ts">
  import { onMount } from 'svelte';
  import { profileApi, statsApi } from '$lib/api';
  import { auth } from '$lib/stores/auth';

  let stats: Record<string, number> = {};
  let profile: any = null;
  let statCards: Array<{ key: string; label: string; desc: string; href: string; icon: string }> = [];

  const statMeta: Record<string, { label: string; desc: string; href: string; icon: string }> = {
    portfolios: {
      label: 'Total Portfolio',
      desc: 'Semua proyek yang tersimpan',
      href: '/admin/portfolios',
      icon: `<path d="M4 7.5A2.5 2.5 0 016.5 5h11A2.5 2.5 0 0120 7.5v9A2.5 2.5 0 0117.5 19h-11A2.5 2.5 0 014 16.5v-9Z"/><path d="M7 9h10"/><path d="M7 12h6"/>`
    },
    featured_portfolios: {
      label: 'Portfolio Featured',
      desc: 'Portfolio yang ditandai unggulan',
      href: '/admin/portfolios',
      icon: `<path d="M12 3l2.9 5.88L22 10.27l-5 4.87 1.18 6.88L12 19.77l-6.18 3.25L7 15.14l-5-4.87 7.1-1.39L12 3Z"/>`
    },
    articles: {
      label: 'Total Artikel',
      desc: 'Artikel publik dan draft',
      href: '/admin/articles',
      icon: `<path d="M6 3h9l5 5v13a2 2 0 01-2 2H6a2 2 0 01-2-2V5a2 2 0 012-2Z"/><path d="M15 3v6h6"/><path d="M8 13h8"/><path d="M8 17h8"/>`
    },
    published_articles: {
      label: 'Artikel Publish',
      desc: 'Artikel yang sudah tayang',
      href: '/admin/articles',
      icon: `<path d="M20 6L9 17l-5-5"/><path d="M5 12a7 7 0 1114 0"/>`
    },
    draft_articles: {
      label: 'Artikel Draft',
      desc: 'Tulisan yang belum dipublikasikan',
      href: '/admin/articles',
      icon: `<path d="M4 20h16"/><path d="M7 16l9-9 3 3-9 9H7v-3Z"/><path d="M14 7l3 3"/>`
    },
    article_views: {
      label: 'Total Views',
      desc: 'Akumulasi kunjungan artikel',
      href: '/admin/articles',
      icon: `<path d="M2 12s3.5-6 10-6 10 6 10 6-3.5 6-10 6-10-6-10-6Z"/><circle cx="12" cy="12" r="2.5"/>`
    },
    profile_completion: {
      label: 'Profil Lengkap',
      desc: 'Persentase kelengkapan profil',
      href: '/admin/profile',
      icon: `<path d="M12 2l3 6 6 .9-4.3 4.2 1 6-5.7-3-5.7 3 1-6L3 8.9 9 8l3-6Z"/>`
    }
  };

  const statOrder = [
    'portfolios',
    'featured_portfolios',
    'articles',
    'published_articles',
    'draft_articles',
    'article_views',
    'profile_completion'
  ];

  onMount(async () => {
    const [statsRes, profileRes] = await Promise.all([
      statsApi.get().catch(() => ({})),
      profileApi.get().catch(() => ({ data: null })),
    ]);

    stats = statsRes || {};
    profile = profileRes.data;
  });

  $: statCards = statOrder.map((key) => ({ key, ...statMeta[key] }));

  const quickActions = [
    {
      label: 'Tambah Portfolio',
      href: '/admin/portfolios/new',
      desc: 'Tambahkan proyek baru ke portfolio',
      icon: `<path d="M12 5v14"/><path d="M5 12h14"/>`
    },
    {
      label: 'Tulis Artikel',
      href: '/admin/articles/new',
      desc: 'Buat artikel atau blog post baru',
      icon: `<path d="M4 20h16"/><path d="M7 16l9-9 3 3-9 9H7v-3Z"/><path d="M14 7l3 3"/>`
    },
    {
      label: 'Edit Profil',
      href: '/admin/profile',
      desc: 'Perbarui informasi profil Anda',
      icon: `<path d="M20 21v-2a4 4 0 00-4-4H8a4 4 0 00-4 4v2"/><circle cx="12" cy="7" r="4"/>`
    },
  ];

  const getStat = (key: string) => (stats as any)[key] || 0;

  const formatStat = (key: string, value: number) => {
    if (key === 'profile_completion') return `${value}%`;
    return new Intl.NumberFormat('id-ID').format(value);
  };
</script>

<svelte:head><title>Dashboard Admin</title></svelte:head>

<div class="dashboard">
  <div class="welcome">
    <div class="welcome-text">
      <h1 class="welcome-title">
        Selamat datang, <span class="accent">{$auth.user?.username}!</span>
      </h1>
      <p class="welcome-sub">Kelola porfolio, artikel, dan profil Anda dari sini.</p>
    </div>
    {#if profile?.avatar_url}
      <img src={profile.avatar_url} alt="avatar" class="welcome-avatar" />
    {/if}
  </div>

  <!-- Stats -->
  <div class="stats-grid">
    {#each statCards as card}
      <a href={card.href} class="stat-card">
        <span class="stat-icon" aria-hidden="true">
          <svg width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round">
            {@html card.icon}
          </svg>
        </span>
        <div class="stat-info">
          <span class="stat-num">{formatStat(card.key, getStat(card.key))}</span>
          <span class="stat-label">{card.label}</span>
          <span class="stat-desc">{card.desc}</span>
        </div>
        <div class="stat-arrow" aria-hidden="true">
          <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
            <path d="M5 12h14" />
            <path d="M13 6l6 6-6 6" />
          </svg>
        </div>
      </a>
    {/each}
  </div>

  <!-- Quick Actions -->
  <div class="section">
    <h2 class="section-title">Aksi Cepat</h2>
    <div class="actions-grid">
      {#each quickActions as action}
        <a href={action.href} class="action-card">
          <span class="action-icon" aria-hidden="true">
            <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round">
              {@html action.icon}
            </svg>
          </span>
          <div>
            <div class="action-label">{action.label}</div>
            <div class="action-desc">{action.desc}</div>
          </div>
          <span class="action-arrow">→</span>
        </a>
      {/each}
    </div>
  </div>

  <!-- Profile status -->
  <div class="section">
    <h2 class="section-title">Status Profil</h2>
    <div class="profile-status card">
      <div class="profile-info">
        <div class="status-item" class:ok={!!profile?.name}>
          <span class="status-dot"></span>
          <span>Nama: {profile?.name || 'Belum diisi'}</span>
        </div>
        <div class="status-item" class:ok={!!profile?.bio}>
          <span class="status-dot"></span>
          <span>Bio: {profile?.bio ? 'Sudah diisi' : 'Belum diisi'}</span>
        </div>
        <div class="status-item" class:ok={!!profile?.avatar_url}>
          <span class="status-dot"></span>
          <span>Foto: {profile?.avatar_url ? 'Sudah upload' : 'Belum upload'}</span>
        </div>
        <div class="status-item" class:ok={!!profile?.cv_file}>
          <span class="status-dot"></span>
          <span>CV: {profile?.cv_file ? 'Sudah upload' : 'Belum upload'}</span>
        </div>
      </div>
      <a href="/admin/profile" class="btn btn-primary">
        Lengkapi Profil
        <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" style="margin-left: 6px;">
          <path d="M5 12h14" />
          <path d="M13 6l6 6-6 6" />
        </svg>
      </a>
    </div>
  </div>
</div>

<style>
  .dashboard { max-width: 900px; }

  .welcome {
    display: flex;
    align-items: center;
    justify-content: space-between;
    margin-bottom: 40px;
    padding: 32px;
    background: var(--bg-card);
    border: 1px solid var(--border);
    border-radius: var(--radius-lg);
    position: relative;
    overflow: hidden;
  }

  .welcome::before {
    content: '';
    position: absolute;
    inset: 0;
    background: linear-gradient(135deg, var(--accent-glow), transparent);
    pointer-events: none;
  }

  .welcome-title { font-size: 2rem; margin-bottom: 8px; }
  .accent { color: var(--accent); }
  .welcome-sub { color: var(--text-muted); }

  .welcome-avatar {
    width: 80px; height: 80px;
    border-radius: 20px;
    object-fit: cover;
    border: 2px solid var(--border);
    flex-shrink: 0;
  }

  .stats-grid {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(220px, 1fr));
    gap: 16px;
    margin-bottom: 40px;
  }

  .stat-card {
    display: flex;
    align-items: center;
    gap: 16px;
    padding: 20px;
    background: var(--bg-card);
    border: 1px solid var(--border);
    border-radius: var(--radius-lg);
    transition: var(--transition);
  }

  .stat-card:hover { border-color: var(--accent); transform: translateY(-2px); }

  .stat-icon {
    width: 44px;
    height: 44px;
    display: grid;
    place-items: center;
    border-radius: 14px;
    background: var(--bg-elevated);
    color: var(--accent);
    flex-shrink: 0;
  }

  .stat-info { flex: 1; }
  .stat-num { display: block; font-family: var(--font-display); font-size: 2rem; font-weight: 800; color: var(--accent); }
  .stat-label { font-size: 12px; color: var(--text-muted); }
  .stat-desc { display: block; margin-top: 2px; font-size: 11px; color: var(--text-dim); }
  .stat-arrow { color: var(--text-dim); display: grid; place-items: center; }

  .section { margin-bottom: 40px; }
  .section-title { font-size: 1.2rem; margin-bottom: 16px; }

  .actions-grid { display: grid; grid-template-columns: repeat(3, 1fr); gap: 16px; }

  .action-card {
    display: flex;
    align-items: center;
    gap: 14px;
    padding: 20px;
    background: var(--bg-card);
    border: 1px solid var(--border);
    border-radius: var(--radius-lg);
    transition: var(--transition);
  }

  .action-card:hover { border-color: var(--accent); background: var(--bg-elevated); }

  .action-icon {
    width: 40px;
    height: 40px;
    display: grid;
    place-items: center;
    border-radius: 12px;
    background: var(--bg-elevated);
    color: var(--accent);
    flex-shrink: 0;
  }

  .action-label { font-weight: 600; font-size: 14px; margin-bottom: 2px; }
  .action-desc { font-size: 12px; color: var(--text-muted); }
  .action-arrow { margin-left: auto; color: var(--text-dim); }

  .profile-status {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 24px;
  }

  .profile-info { display: grid; grid-template-columns: repeat(2, 1fr); gap: 12px; flex: 1; }

  .status-item {
    display: flex;
    align-items: center;
    gap: 8px;
    font-size: 13px;
    color: var(--text-muted);
  }

  .status-dot {
    width: 8px; height: 8px;
    border-radius: 50%;
    background: var(--text-dim);
    flex-shrink: 0;
  }

  .status-item.ok .status-dot { background: #50c878; }
  .status-item.ok { color: var(--text); }

  @media (max-width: 768px) {
    .actions-grid { grid-template-columns: 1fr; }
    .profile-status { flex-direction: column; }
    .profile-info { grid-template-columns: 1fr; }
  }
</style>
