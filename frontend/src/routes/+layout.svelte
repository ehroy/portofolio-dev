<script lang="ts">
  import '../app.css';
  import { page } from '$app/stores';
  import { auth } from '$lib/stores/auth';
  import { goto } from '$app/navigation';

  let menuOpen = false;

  $: isAdmin = $page.url.pathname.startsWith('/admin');

  function toggleMenu() { menuOpen = !menuOpen; }

  const navLinks = [
    { href: '/', label: 'Home' },
    { href: '/portfolio', label: 'Portfolio' },
    { href: '/articles', label: 'Artikel' },
  ];
</script>

{#if !isAdmin}
<header class="navbar">
  <div class="container nav-inner">
    <a href="/" class="logo">
      <span class="logo-dot"></span>
      <span class="logo-text">Porto.</span>
    </a>

    <nav class="nav-links" class:open={menuOpen}>
      {#each navLinks as link}
        <a href={link.href} class:active={$page.url.pathname === link.href} on:click={() => menuOpen = false}>
          {link.label}
        </a>
      {/each}
      {#if $auth.isAuthenticated}
        <a href="/admin" class="nav-admin" on:click={() => menuOpen = false}>Dashboard</a>
      {/if}
    </nav>

    <div class="nav-right">
      <a href="/cv/download" class="btn btn-ghost btn-sm" target="_blank">
        <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
          <path d="M21 15v4a2 2 0 01-2 2H5a2 2 0 01-2-2v-4M7 10l5 5 5-5M12 15V3"/>
        </svg>
        CV
      </a>
      <button class="hamburger" on:click={toggleMenu} aria-label="Menu">
        <span></span><span></span><span></span>
      </button>
    </div>
  </div>
</header>
{/if}

<slot />

{#if !isAdmin}
<footer class="footer">
  <div class="container footer-inner">
    <p class="footer-copy">© {new Date().getFullYear()} Portfolio. Dibuat dengan ❤️ menggunakan Golang & Svelte</p>
    <a href="/admin/login" class="footer-admin">Admin</a>
  </div>
</footer>
{/if}

<style>
  .navbar {
    position: sticky;
    top: 0;
    z-index: 100;
    background: rgba(255, 255, 255, 0.85);
    backdrop-filter: blur(20px);
    border-bottom: 1px solid var(--border);
  }

  .nav-inner {
    display: flex;
    align-items: center;
    justify-content: space-between;
    height: 64px;
  }

  .logo {
    display: flex;
    align-items: center;
    gap: 8px;
    font-family: var(--font-display);
    font-size: 22px;
    font-weight: 800;
  }

  .logo-dot {
    width: 8px;
    height: 8px;
    background: var(--accent);
    border-radius: 50%;
    box-shadow: 0 0 10px var(--accent);
  }

  .nav-links {
    display: flex;
    align-items: center;
    gap: 32px;
  }

  .nav-links a {
    font-size: 14px;
    font-weight: 500;
    color: var(--text-muted);
    transition: color var(--transition);
    position: relative;
  }

  .nav-links a:hover, .nav-links a.active {
    color: var(--text);
  }

  .nav-links a.active::after {
    content: '';
    position: absolute;
    bottom: -4px;
    left: 0; right: 0;
    height: 2px;
    background: var(--accent);
    border-radius: 1px;
  }

  .nav-admin {
    background: var(--accent-glow) !important;
    color: var(--accent) !important;
    padding: 6px 14px;
    border-radius: 8px;
    border: 1px solid var(--border);
  }

  .nav-right {
    display: flex;
    align-items: center;
    gap: 12px;
  }

  .btn-sm {
    padding: 6px 14px;
    font-size: 13px;
  }

  .hamburger {
    display: none;
    flex-direction: column;
    gap: 5px;
    background: none;
    border: none;
    padding: 4px;
    cursor: pointer;
  }

  .hamburger span {
    display: block;
    width: 22px;
    height: 2px;
    background: var(--text);
    border-radius: 1px;
    transition: var(--transition);
  }

  .footer {
    border-top: 1px solid var(--border);
    margin-top: 80px;
    padding: 24px 0;
  }

  .footer-inner {
    display: flex;
    align-items: center;
    justify-content: space-between;
  }

  .footer-copy {
    font-size: 13px;
    color: var(--text-muted);
  }

  .footer-admin {
    font-size: 12px;
    color: var(--text-dim);
    transition: color var(--transition);
  }

  .footer-admin:hover { color: var(--text-muted); }

  @media (max-width: 768px) {
    .hamburger { display: flex; }

    .nav-links {
      display: none;
      position: absolute;
      top: 64px;
      left: 0; right: 0;
      background: var(--bg-card);
      border-bottom: 1px solid var(--border);
      flex-direction: column;
      padding: 20px 24px;
      gap: 20px;
      align-items: flex-start;
    }

    .nav-links.open { display: flex; }
  }
</style>
