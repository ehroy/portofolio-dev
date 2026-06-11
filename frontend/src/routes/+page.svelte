<script lang="ts">
  import { onMount } from 'svelte';
  import { profileApi, portfolioApi, articleApi } from '$lib/api';

  let profile: any = null;
  let portfolios: any[] = [];
  let articles: any[] = [];
  let loading = true;

  onMount(async () => {
    try {
      const [profileRes, portRes, artRes] = await Promise.all([
        profileApi.get(),
        portfolioApi.list({ featured: true }),
        articleApi.list()
      ]);
      profile = profileRes.data;
      portfolios = portRes.data?.slice(0, 3) || [];
      articles = artRes.data?.slice(0, 3) || [];
    } finally {
      loading = false;
    }
  });

  function parseSkills(skills: string): string[] {
    try { return JSON.parse(skills || '[]'); } catch { return []; }
  }

  function parseExperiences(expStr: string) {
    try { return JSON.parse(expStr || '[]'); } catch { return []; }
  }

  function parseTechStack(tsStr: string) {
    try { return JSON.parse(tsStr || '[]'); } catch { return []; }
  }

  const slugMap: Record<string, string> = {
    'nodejs': 'nodedotjs', 'node.js': 'nodedotjs', 'node': 'nodedotjs',
    'nextjs': 'nextdotjs', 'next.js': 'nextdotjs',
    'reactjs': 'react', 'react.js': 'react',
    'vuejs': 'vuedotjs', 'vue': 'vuedotjs', 'vue.js': 'vuedotjs',
    'go': 'go', 'golang': 'go',
    'postgres': 'postgresql', 'postgresql': 'postgresql',
    'tailwind': 'tailwindcss', 'tailwindcss': 'tailwindcss',
    'aws': 'amazonaws', 'amazon web services': 'amazonaws',
    'gcp': 'googlecloud', 'google cloud': 'googlecloud',
    'css': 'css3', 'html': 'html5',
    'c#': 'csharp', 'c++': 'cplusplus'
  };

  function getSlug(name: string) {
    const clean = name.toLowerCase().trim();
    if (slugMap[clean]) return slugMap[clean];
    // fallback generic slug generator
    return clean.replace(/[^a-z0-9]/g, '');
  }
</script>

<svelte:head>
  <title>{profile?.name || 'Portfolio'} — Developer</title>
</svelte:head>

{#if loading}
  <div class="loading-screen">
    <div class="spinner"></div>
  </div>
{:else}
<!-- Hero Section -->
<section class="hero">
  <div class="hero-bg">
    <div class="hero-orb orb-1"></div>
    <div class="hero-orb orb-2"></div>
  </div>
  <div class="container hero-content">
    <div class="hero-text">
      <div class="section-tag">Available for work</div>
      <h1 class="hero-title">
        Hi, Saya <br/>
        <span class="gradient-text">{profile?.name || 'Developer'}</span>
      </h1>
      <p class="hero-subtitle">{profile?.title || 'Full Stack Developer'}</p>
      <p class="hero-bio">{profile?.bio || 'Seorang developer yang passionate dalam membangun produk digital yang berdampak.'}</p>

      <div class="hero-skills">
        {#each parseSkills(profile?.skills) as skill}
          <span class="badge badge-accent">{skill}</span>
        {/each}
      </div>

      <div class="hero-actions">
        <a href="/portfolio" class="btn btn-primary">Lihat Portfolio</a>
        <a href="/cv/download" class="btn btn-ghost" target="_blank">
          <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
            <path d="M21 15v4a2 2 0 01-2 2H5a2 2 0 01-2-2v-4M7 10l5 5 5-5M12 15V3"/>
          </svg>
          Download CV
        </a>
      </div>

      <div class="hero-socials">
        {#if profile?.github}
          <a href={profile.github} target="_blank" rel="noopener" class="social-link">
            <svg width="18" height="18" viewBox="0 0 24 24" fill="currentColor"><path d="M12 0C5.37 0 0 5.37 0 12c0 5.31 3.435 9.795 8.205 11.385.6.105.825-.255.825-.57 0-.285-.015-1.23-.015-2.235-3.015.555-3.795-.735-4.035-1.41-.135-.345-.72-1.41-1.23-1.695-.42-.225-1.02-.78-.015-.795.945-.015 1.62.87 1.845 1.23 1.08 1.815 2.805 1.305 3.495.99.105-.78.42-1.305.765-1.605-2.67-.3-5.46-1.335-5.46-5.925 0-1.305.465-2.385 1.23-3.225-.12-.3-.54-1.53.12-3.18 0 0 1.005-.315 3.3 1.23.96-.27 1.98-.405 3-.405s2.04.135 3 .405c2.295-1.56 3.3-1.23 3.3-1.23.66 1.65.24 2.88.12 3.18.765.84 1.23 1.905 1.23 3.225 0 4.605-2.805 5.625-5.475 5.925.435.375.81 1.095.81 2.22 0 1.605-.015 2.895-.015 3.3 0 .315.225.69.825.57A12.02 12.02 0 0024 12c0-6.63-5.37-12-12-12z"/></svg>
            GitHub
          </a>
        {/if}
        {#if profile?.linkedin}
          <a href={profile.linkedin} target="_blank" rel="noopener" class="social-link">
            <svg width="18" height="18" viewBox="0 0 24 24" fill="currentColor"><path d="M20.447 20.452h-3.554v-5.569c0-1.328-.027-3.037-1.852-3.037-1.853 0-2.136 1.445-2.136 2.939v5.667H9.351V9h3.414v1.561h.046c.477-.9 1.637-1.85 3.37-1.85 3.601 0 4.267 2.37 4.267 5.455v6.286zM5.337 7.433a2.062 2.062 0 01-2.063-2.065 2.064 2.064 0 112.063 2.065zm1.782 13.019H3.555V9h3.564v11.452zM22.225 0H1.771C.792 0 0 .774 0 1.729v20.542C0 23.227.792 24 1.771 24h20.451C23.2 24 24 23.227 24 22.271V1.729C24 .774 23.2 0 22.222 0h.003z"/></svg>
            LinkedIn
          </a>
        {/if}
        {#if profile?.email}
          <a href="mailto:{profile.email}" class="social-link">
            <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M4 4h16c1.1 0 2 .9 2 2v12c0 1.1-.9 2-2 2H4c-1.1 0-2-.9-2-2V6c0-1.1.9-2 2-2z"/><polyline points="22,6 12,13 2,6"/></svg>
            Email
          </a>
        {/if}
      </div>
    </div>

    <div class="hero-avatar">
      {#if profile?.avatar_url}
        <div class="avatar-wrapper">
          <img src={profile.avatar_url} alt={profile.name} class="avatar-img" />
          <div class="avatar-ring"></div>
        </div>
      {:else}
        <div class="avatar-placeholder">
          <svg width="80" height="80" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1">
            <path d="M20 21v-2a4 4 0 00-4-4H8a4 4 0 00-4 4v2M12 11a4 4 0 100-8 4 4 0 000 8z"/>
          </svg>
        </div>
      {/if}

      <div class="stats-card">
        <div class="stat"><span class="stat-num">{profile?.years_exp || 0}+</span><span class="stat-label">Tahun Exp</span></div>
        <div class="stat-divider"></div>
        <div class="stat"><span class="stat-num">{portfolios.length}+</span><span class="stat-label">Proyek</span></div>
        <div class="stat-divider"></div>
        <div class="stat"><span class="stat-num">{articles.length}+</span><span class="stat-label">Artikel</span></div>
      </div>
    </div>
  </div>
</section>

<!-- Tech Stack & Experience -->
<section class="section stack-exp-section" style="background: var(--bg-elevated);">
  <div class="container">
    <div class="grid-2">
      <!-- Experience -->
      <div>
        <div class="section-tag">Perjalanan Karir</div>
        <h2 class="section-title">Pengalaman Kerja</h2>
        <div class="timeline">
          {#each parseExperiences(profile?.experiences) as exp}
            <div class="timeline-item">
              <div class="timeline-dot"></div>
              <div class="timeline-content">
                <span class="timeline-year">{exp.year}</span>
                <h3 class="timeline-role">{exp.role}</h3>
                <span class="timeline-company">{exp.company}</span>
                <p class="timeline-desc">{exp.desc}</p>
              </div>
            </div>
          {/each}
          {#if parseExperiences(profile?.experiences).length === 0}
            <p class="text-muted">Belum ada pengalaman kerja yang ditambahkan.</p>
          {/if}
        </div>
      </div>

      <!-- Tech Stack -->
      <div>
        <div class="section-tag">Keahlian</div>
        <h2 class="section-title">Tech Stack</h2>
        <p class="stack-desc">Teknologi yang sering saya gunakan dalam keseharian untuk membangun produk digital.</p>
        <div class="stack-grid">
          {#each parseTechStack(profile?.tech_stack) as stackName}
            <div class="stack-card">
              <div class="icon-mask" style="--icon-url: url('https://cdn.simpleicons.org/{getSlug(stackName)}');"></div>
              <span>{stackName}</span>
            </div>
          {/each}
        </div>
      </div>
    </div>
  </div>
</section>

<!-- Featured Portfolio -->
{#if portfolios.length > 0}
<section class="section">
  <div class="container">
    <div class="section-header">
      <div>
        <div class="section-tag">Karya Terbaik</div>
        <h2 class="section-title">Portfolio Unggulan</h2>
      </div>
      <a href="/portfolio" class="btn btn-ghost">Lihat Semua →</a>
    </div>

    <div class="portfolio-grid">
      {#each portfolios as item}
        <div class="porto-card">
          <div class="porto-img">
            {#if item.image_url}
              <img src={item.image_url} alt={item.title} />
            {:else}
              <div class="porto-img-placeholder">
                <svg width="40" height="40" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5">
                  <rect x="3" y="3" width="18" height="18" rx="2"/><circle cx="8.5" cy="8.5" r="1.5"/>
                  <polyline points="21 15 16 10 5 21"/>
                </svg>
              </div>
            {/if}
            <div class="porto-overlay">
              <div class="porto-links">
                {#if item.project_url}<a href={item.project_url} target="_blank" class="btn btn-primary btn-sm">Live Demo</a>{/if}
                {#if item.github_url}<a href={item.github_url} target="_blank" class="btn btn-ghost btn-sm">GitHub</a>{/if}
              </div>
            </div>
          </div>
          <div class="porto-body">
            <span class="badge badge-accent">{item.category || 'Web'}</span>
            <h3 class="porto-title">{item.title}</h3>
            <p class="porto-desc">{item.description}</p>
          </div>
        </div>
      {/each}
    </div>
  </div>
</section>
{/if}

<!-- Latest Articles -->
{#if articles.length > 0}
<section class="section">
  <div class="container">
    <div class="section-header">
      <div>
        <div class="section-tag">Tulisan Terbaru</div>
        <h2 class="section-title">Artikel & Blog</h2>
      </div>
      <a href="/articles" class="btn btn-ghost">Lihat Semua →</a>
    </div>

    <div class="articles-grid">
      {#each articles as article}
        <a href="/articles/{article.slug}" class="article-card">
          {#if article.cover_image}
            <img src={article.cover_image} alt={article.title} class="article-cover" />
          {/if}
          <div class="article-body">
            <div class="article-meta">
              <span class="article-date">{new Date(article.created_at).toLocaleDateString('id-ID', { day: 'numeric', month: 'long', year: 'numeric' })}</span>
              <span class="article-views">👁 {article.view_count}</span>
            </div>
            <h3 class="article-title">{article.title}</h3>
            <p class="article-excerpt">{article.excerpt}</p>
          </div>
        </a>
      {/each}
    </div>
  </div>
</section>
{/if}
{/if}

<style>
  .loading-screen {
    display: flex;
    align-items: center;
    justify-content: center;
    min-height: 60vh;
  }

  /* Hero */
  .hero {
    position: relative;
    padding: 80px 0 60px;
    overflow: hidden;
  }

  .hero-bg {
    position: absolute;
    inset: 0;
    pointer-events: none;
  }

  .hero-orb {
    position: absolute;
    border-radius: 50%;
    filter: blur(80px);
    opacity: 0.15;
  }

  .orb-1 {
    width: 500px; height: 500px;
    background: var(--accent);
    top: -100px; left: -100px;
  }

  .orb-2 {
    width: 400px; height: 400px;
    background: var(--accent-2);
    bottom: -100px; right: -50px;
  }

  .hero-content {
    display: grid;
    grid-template-columns: 1fr 380px;
    gap: 60px;
    align-items: center;
    position: relative;
    z-index: 1;
  }

  .hero-title {
    font-size: clamp(2.5rem, 5vw, 4rem);
    margin-bottom: 12px;
    line-height: 1.1;
  }

  .gradient-text {
    background: linear-gradient(135deg, var(--accent), var(--accent-2));
    -webkit-background-clip: text;
    -webkit-text-fill-color: transparent;
    background-clip: text;
  }

  .hero-subtitle {
    font-size: 1.1rem;
    color: var(--text-muted);
    margin-bottom: 16px;
    font-weight: 500;
  }

  .hero-bio {
    color: var(--text-muted);
    max-width: 520px;
    margin-bottom: 24px;
    line-height: 1.7;
  }

  .hero-skills {
    display: flex;
    flex-wrap: wrap;
    gap: 8px;
    margin-bottom: 32px;
  }

  .hero-actions {
    display: flex;
    gap: 12px;
    margin-bottom: 32px;
    flex-wrap: wrap;
  }

  .hero-socials {
    display: flex;
    gap: 16px;
  }

  .social-link {
    display: flex;
    align-items: center;
    gap: 6px;
    font-size: 13px;
    color: var(--text-muted);
    transition: color var(--transition);
  }

  .social-link:hover { color: var(--accent); }

  /* Avatar */
  .hero-avatar {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 32px;
  }

  .avatar-wrapper {
    position: relative;
    width: 320px;
    height: 320px;
  }

  .avatar-img {
    width: 100%;
    height: 100%;
    object-fit: cover;
    border-radius: 40px;
    border: 3px solid var(--border);
    box-shadow: 0 16px 32px rgba(0,0,0,0.05);
  }

  .avatar-ring {
    position: absolute;
    inset: -12px;
    border-radius: 52px;
    border: 2px dashed var(--accent);
    opacity: 0.4;
    animation: spin 20s linear infinite;
  }

  @keyframes spin { to { transform: rotate(360deg); } }

  .avatar-placeholder {
    width: 320px; height: 320px;
    background: var(--bg-card);
    border: 3px solid var(--border);
    border-radius: 40px;
    display: flex;
    align-items: center;
    justify-content: center;
    color: var(--text-dim);
  }

  .stats-card {
    display: flex;
    gap: 20px;
    padding: 16px 24px;
    background: var(--bg-card);
    border: 1px solid var(--border);
    border-radius: 16px;
    width: 100%;
  }

  .stat { display: flex; flex-direction: column; align-items: center; flex: 1; }
  .stat-num { font-family: var(--font-display); font-size: 1.5rem; font-weight: 800; color: var(--accent); }
  .stat-label { font-size: 11px; color: var(--text-muted); margin-top: 2px; }
  .stat-divider { width: 1px; background: var(--border); }

  /* Sections */
  .section { padding: 60px 0; }

  .section-header {
    display: flex;
    align-items: flex-end;
    justify-content: space-between;
    margin-bottom: 40px;
  }

  .section-title {
    font-size: 2rem;
    margin-top: 8px;
    margin-bottom: 32px;
  }

  /* Timeline & Stack */
  .timeline {
    position: relative;
    padding-left: 16px;
  }

  .timeline::before {
    content: '';
    position: absolute;
    top: 6px;
    bottom: 0;
    left: 4px;
    width: 1px;
    background: var(--border);
  }

  .timeline-item {
    position: relative;
    margin-bottom: 24px;
  }

  .timeline-dot {
    position: absolute;
    left: -16px;
    top: 6px;
    width: 8px;
    height: 8px;
    border-radius: 50%;
    background: var(--bg-card);
    border: 2px solid var(--accent);
    transform: translateX(-50%);
  }

  .timeline-year {
    font-size: 11px;
    font-weight: 600;
    color: var(--accent);
    background: var(--accent-glow);
    padding: 2px 8px;
    border-radius: 4px;
    display: inline-block;
    margin-bottom: 6px;
  }

  .timeline-role {
    font-size: 1rem;
    margin-bottom: 2px;
  }

  .timeline-company {
    font-size: 13px;
    font-weight: 500;
    color: var(--text-dim);
    display: block;
    margin-bottom: 8px;
  }

  .timeline-desc {
    font-size: 14px;
    color: var(--text-muted);
    line-height: 1.6;
  }

  .stack-desc {
    font-size: 13px;
    color: var(--text-muted);
    margin-bottom: 16px;
    line-height: 1.6;
  }

  .stack-grid {
    display: flex;
    flex-wrap: wrap;
    gap: 10px;
  }

  .stack-card {
    display: inline-flex;
    align-items: center;
    gap: 8px;
    padding: 6px 14px;
    background: var(--bg-card);
    border: 1px solid var(--border);
    border-radius: 999px;
    transition: var(--transition);
  }

  .stack-card:hover {
    border-color: var(--accent);
    background: var(--bg-elevated);
    transform: translateY(-2px);
    box-shadow: 0 4px 12px rgba(0, 0, 0, 0.03);
  }

  .stack-card span {
    font-size: 12px;
    font-weight: 500;
  }

  .icon-mask {
    width: 16px;
    height: 16px;
    background-color: var(--text-muted);
    mask-image: var(--icon-url);
    mask-size: contain;
    mask-repeat: no-repeat;
    mask-position: center;
    -webkit-mask-image: var(--icon-url);
    -webkit-mask-size: contain;
    -webkit-mask-repeat: no-repeat;
    -webkit-mask-position: center;
    transition: background-color var(--transition);
  }

  .stack-card:hover .icon-mask {
    background-color: var(--accent);
  }

  /* Portfolio */
  .portfolio-grid {
    display: grid;
    grid-template-columns: repeat(3, 1fr);
    gap: 24px;
  }

  .porto-card {
    background: var(--bg-card);
    border: 1px solid var(--border);
    border-radius: var(--radius-lg);
    overflow: hidden;
    transition: transform var(--transition), border-color var(--transition);
  }

  .porto-card:hover {
    transform: translateY(-4px);
    border-color: var(--accent);
  }

  .porto-img {
    position: relative;
    aspect-ratio: 16/9;
    overflow: hidden;
    background: var(--bg-elevated);
  }

  .porto-img img { width: 100%; height: 100%; object-fit: cover; transition: transform 0.4s ease; }
  .porto-card:hover .porto-img img { transform: scale(1.05); }

  .porto-img-placeholder {
    width: 100%; height: 100%;
    display: flex;
    align-items: center;
    justify-content: center;
    color: var(--text-dim);
  }

  .porto-overlay {
    position: absolute;
    inset: 0;
    background: rgba(10, 10, 15, 0.8);
    display: flex;
    align-items: center;
    justify-content: center;
    opacity: 0;
    transition: opacity var(--transition);
  }

  .porto-card:hover .porto-overlay { opacity: 1; }

  .porto-links { display: flex; gap: 10px; }

  .porto-body { padding: 20px; }

  .porto-title {
    font-size: 1.1rem;
    margin: 10px 0 8px;
  }

  .porto-desc {
    font-size: 13px;
    color: var(--text-muted);
    line-height: 1.6;
    display: -webkit-box;
    -webkit-line-clamp: 2;
    -webkit-box-orient: vertical;
    overflow: hidden;
  }

  /* Articles */
  .articles-grid {
    display: grid;
    grid-template-columns: repeat(3, 1fr);
    gap: 24px;
  }

  .article-card {
    background: var(--bg-card);
    border: 1px solid var(--border);
    border-radius: var(--radius-lg);
    overflow: hidden;
    transition: transform var(--transition), border-color var(--transition);
    display: block;
  }

  .article-card:hover {
    transform: translateY(-4px);
    border-color: var(--accent);
  }

  .article-cover {
    width: 100%;
    aspect-ratio: 16/9;
    object-fit: cover;
  }

  .article-body { padding: 20px; }

  .article-meta {
    display: flex;
    justify-content: space-between;
    align-items: center;
    margin-bottom: 10px;
  }

  .article-date { font-size: 12px; color: var(--text-muted); }
  .article-views { font-size: 12px; color: var(--text-dim); }

  .article-title {
    font-size: 1rem;
    margin-bottom: 8px;
    transition: color var(--transition);
  }

  .article-card:hover .article-title { color: var(--accent); }

  .article-excerpt {
    font-size: 13px;
    color: var(--text-muted);
    line-height: 1.6;
    display: -webkit-box;
    -webkit-line-clamp: 2;
    -webkit-box-orient: vertical;
    overflow: hidden;
  }

  @media (max-width: 1024px) {
    .portfolio-grid, .articles-grid { grid-template-columns: repeat(2, 1fr); }
  }

  @media (max-width: 768px) {
    .hero-content { grid-template-columns: 1fr; }
    .hero-avatar { order: -1; }
    .avatar-wrapper, .avatar-placeholder { width: 200px; height: 200px; }
    .portfolio-grid, .articles-grid { grid-template-columns: 1fr; }
    .section-header { flex-direction: column; align-items: flex-start; gap: 16px; }
  }
</style>
