<script lang="ts">
  import { onMount } from 'svelte';
  import { page } from '$app/stores';
  import { auth, checkAuth, logout } from '$lib/stores/auth';
  import { goto } from '$app/navigation';

  let checking = true;

  onMount(async () => {
    const isAuth = await checkAuth();
    checking = false;
    if (!isAuth && $page.url.pathname !== '/admin/login') {
      goto('/admin/login');
    }
  });

  $: isLogin = $page.url.pathname === '/admin/login';

  const navItems = [
    { href: '/admin', label: 'Dashboard', icon: `<path d="M3 9l9-7 9 7v11a2 2 0 01-2 2H5a2 2 0 01-2-2z"/><polyline points="9 22 9 12 15 12 15 22"/>` },
    { href: '/admin/profile', label: 'Profil', icon: `<path d="M20 21v-2a4 4 0 00-4-4H8a4 4 0 00-4 4v2"/><circle cx="12" cy="7" r="4"/>` },
    { href: '/admin/profile#tech-stack', label: 'Tech Stack', icon: `<path d="M3 3h8v8H3z" fill="currentColor" opacity="0.92"/><path d="M13 3h8v8h-8z" fill="currentColor" opacity="0.72"/><path d="M3 13h8v8H3z" fill="currentColor" opacity="0.72"/><path d="M13 13h8v8h-8z" fill="currentColor" opacity="0.92"/>` },
    { href: '/admin/portfolios', label: 'Portfolio', icon: `<rect x="2" y="3" width="20" height="14" rx="2"/><path d="M8 21h8M12 17v4"/>` },
    { href: '/admin/articles', label: 'Artikel', icon: `<path d="M14 2H6a2 2 0 00-2 2v16a2 2 0 002 2h12a2 2 0 002-2V8z"/><polyline points="14 2 14 8 20 8"/><line x1="16" y1="13" x2="8" y2="13"/><line x1="16" y1="17" x2="8" y2="17"/>` },
  ];

  async function handleLogout() {
    await logout();
    goto('/admin/login');
  }
</script>

{#if isLogin || checking}
  <slot />
{:else if $auth.isAuthenticated}
<div class="admin-layout">
  <!-- Sidebar -->
  <aside class="sidebar">
    <div class="sidebar-logo">
      <div class="logo-dot"></div>
      <span>Admin Panel</span>
    </div>

    <nav class="sidebar-nav">
      {#each navItems as item}
        <a href={item.href} class="nav-item" class:active={$page.url.pathname === item.href}>
          <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
            {@html item.icon}
          </svg>
          {item.label}
        </a>
      {/each}
    </nav>

    <div class="sidebar-footer">
      <a href="/" target="_blank" class="nav-item">
        <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
          <path d="M18 13v6a2 2 0 01-2 2H5a2 2 0 01-2-2V8a2 2 0 012-2h6"/><polyline points="15 3 21 3 21 9"/><line x1="10" y1="14" x2="21" y2="3"/>
        </svg>
        Lihat Site
      </a>
      <button class="nav-item logout-btn" on:click={handleLogout}>
        <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
          <path d="M9 21H5a2 2 0 01-2-2V5a2 2 0 012-2h4"/><polyline points="16 17 21 12 16 7"/><line x1="21" y1="12" x2="9" y2="12"/>
        </svg>
        Logout
      </button>
    </div>
  </aside>

  <!-- Main content -->
  <main class="admin-main">
    <div class="admin-topbar">
      <div class="topbar-left">
        <h2 class="topbar-page">
          {navItems.find(n => n.href === $page.url.pathname)?.label || 'Admin'}
        </h2>
      </div>
      <div class="topbar-right">
        <div class="user-badge">
          <div class="user-avatar">{$auth.user?.username?.[0]?.toUpperCase()}</div>
          <span>{$auth.user?.username}</span>
        </div>
      </div>
    </div>

    <div class="admin-content">
      <slot />
    </div>
  </main>
</div>
{/if}

<style>
  .admin-layout {
    display: grid;
    grid-template-columns: 240px 1fr;
    min-height: 100vh;
  }

  .sidebar {
    background: var(--bg-card);
    border-right: 1px solid var(--border);
    display: flex;
    flex-direction: column;
    padding: 24px 16px;
    position: sticky;
    top: 0;
    height: 100vh;
  }

  .sidebar-logo {
    display: flex;
    align-items: center;
    gap: 8px;
    font-family: var(--font-display);
    font-weight: 700;
    font-size: 18px;
    padding: 8px 12px;
    margin-bottom: 32px;
  }

  .logo-dot {
    width: 8px; height: 8px;
    background: var(--accent);
    border-radius: 50%;
    box-shadow: 0 0 8px var(--accent);
  }

  .sidebar-nav {
    display: flex;
    flex-direction: column;
    gap: 4px;
    flex: 1;
  }

  .nav-item {
    display: flex;
    align-items: center;
    gap: 10px;
    padding: 10px 12px;
    border-radius: var(--radius);
    font-size: 14px;
    font-weight: 500;
    color: var(--text-muted);
    transition: var(--transition);
    background: none;
    border: none;
    width: 100%;
    text-align: left;
    cursor: pointer;
  }

  .nav-item:hover { background: var(--bg-elevated); color: var(--text); }

  .nav-item.active {
    background: var(--accent-glow);
    color: var(--accent);
    border: 1px solid var(--border);
  }

  .sidebar-footer {
    display: flex;
    flex-direction: column;
    gap: 4px;
    border-top: 1px solid var(--border);
    padding-top: 16px;
  }

  .logout-btn { color: #ff6b6b !important; }
  .logout-btn:hover { background: rgba(255, 80, 80, 0.1) !important; }

  .admin-main {
    display: flex;
    flex-direction: column;
    min-height: 100vh;
    overflow-x: hidden;
  }

  .admin-topbar {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 16px 32px;
    border-bottom: 1px solid var(--border);
    background: rgba(255, 255, 255, 0.85);
    backdrop-filter: blur(10px);
    position: sticky;
    top: 0;
    z-index: 10;
  }

  .topbar-page {
    font-size: 1.1rem;
    font-weight: 600;
  }

  .user-badge {
    display: flex;
    align-items: center;
    gap: 8px;
    font-size: 13px;
    color: var(--text-muted);
  }

  .user-avatar {
    width: 28px; height: 28px;
    border-radius: 50%;
    background: var(--accent-glow);
    border: 1px solid var(--accent);
    display: flex;
    align-items: center;
    justify-content: center;
    font-size: 12px;
    font-weight: 700;
    color: var(--accent);
  }

  .admin-content { padding: 32px; flex: 1; }
</style>
