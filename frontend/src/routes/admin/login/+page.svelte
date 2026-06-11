<script lang="ts">
  import { login } from '$lib/stores/auth';
  import { goto } from '$app/navigation';

  let username = '';
  let password = '';
  let loading = false;
  let error = '';

  async function handleLogin() {
    if (!username || !password) { error = 'Isi username dan password'; return; }
    loading = true; error = '';
    try {
      await login(username, password);
      goto('/admin');
    } catch (e: any) {
      error = e.message;
    } finally {
      loading = false;
    }
  }
</script>

<svelte:head><title>Admin Login</title></svelte:head>

<div class="login-page">
  <div class="login-bg">
  </div>

  <div class="login-card">
    <div class="login-logo">
      <div class="logo-dot"></div>
      <span>Admin Panel</span>
    </div>
    <h1 class="login-title">Selamat Datang</h1>
    <p class="login-sub">Masuk ke dashboard admin portfolio</p>

    {#if error}
      <div class="alert-error">{error}</div>
    {/if}

    <div class="form-group">
      <label for="username">Username</label>
      <input id="username" class="form-control" bind:value={username} placeholder="admin" on:keydown={(e) => e.key === 'Enter' && handleLogin()} />
    </div>

    <div class="form-group" style="margin-top: 16px">
      <label for="password">Password</label>
      <input id="password" type="password" class="form-control" bind:value={password} placeholder="••••••••" on:keydown={(e) => e.key === 'Enter' && handleLogin()} />
    </div>

    <button class="btn btn-primary login-btn" on:click={handleLogin} disabled={loading}>
      {#if loading}<div class="spinner" style="width:16px;height:16px;border-width:2px"></div>{/if}
      {loading ? 'Masuk...' : 'Masuk'}
    </button>

    <a href="/" class="back-home">← Kembali ke Beranda</a>
  </div>
</div>

<style>
  .login-page {
    min-height: 100vh;
    display: flex;
    align-items: center;
    justify-content: center;
    position: relative;
    overflow: hidden;
  }

  .login-bg { position: absolute; inset: 0; pointer-events: none; background: var(--bg); }

  .login-card {
    background: var(--bg-card);
    border: 1px solid var(--border);
    border-radius: 24px;
    padding: 40px;
    width: 100%;
    max-width: 400px;
    position: relative;
    z-index: 1;
  }

  .login-logo {
    display: flex;
    align-items: center;
    gap: 8px;
    font-family: var(--font-display);
    font-weight: 700;
    font-size: 18px;
    margin-bottom: 24px;
  }

  .logo-dot {
    width: 8px; height: 8px;
    background: var(--accent);
    border-radius: 50%;
    box-shadow: 0 0 10px var(--accent);
  }

  .login-title { font-size: 2rem; margin-bottom: 8px; }
  .login-sub { color: var(--text-muted); font-size: 14px; margin-bottom: 28px; }

  .alert-error {
    background: rgba(255, 80, 80, 0.1);
    border: 1px solid rgba(255, 80, 80, 0.2);
    color: #ff6b6b;
    padding: 10px 14px;
    border-radius: var(--radius);
    font-size: 13px;
    margin-bottom: 16px;
  }

  .login-btn {
    width: 100%;
    justify-content: center;
    height: 44px;
    font-size: 15px;
    margin-top: 24px;
  }

  .login-btn:disabled { opacity: 0.7; cursor: not-allowed; }

  .back-home {
    display: block;
    text-align: center;
    margin-top: 16px;
    font-size: 13px;
    color: var(--text-muted);
    transition: color var(--transition);
  }

  .back-home:hover { color: var(--accent); }
</style>
