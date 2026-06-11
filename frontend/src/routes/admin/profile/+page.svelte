<script lang="ts">
  import { onMount } from 'svelte';
  import { profileApi } from '$lib/api';

  let profile: any = {};
  let loading = true;
  let saving = false;
  let toast = { show: false, msg: '', type: '' };
  let avatarFile: FileList | null = null;
  let cvFile: FileList | null = null;
  let skills = '';
  let techStack = '';
  let experiences: any[] = [];

  onMount(async () => {
    const res = await profileApi.get();
    profile = res.data || {};
    skills = profile.skills ? JSON.parse(profile.skills).join(', ') : '';
    techStack = profile.tech_stack ? JSON.parse(profile.tech_stack).join(', ') : '';
    experiences = profile.experiences ? JSON.parse(profile.experiences) : [];
    loading = false;
  });

  const suggestedStacks = [
    'HTML5', 'CSS3', 'JavaScript', 'TypeScript', 'Python', 'Golang', 'Java', 'PHP', 'Ruby', 'Rust',
    'React', 'Next.js', 'Vue.js', 'Svelte', 'Angular', 'Node.js', 'Laravel', 'Django',
    'PostgreSQL', 'MySQL', 'MongoDB', 'Redis', 'Firebase', 'Supabase',
    'Docker', 'Kubernetes', 'AWS', 'Google Cloud', 'Vercel', 'Git', 'GitHub', 'Figma', 'Tailwind CSS'
  ];

  function toggleStack(stack: string) {
    let current = techStack.split(',').map(s => s.trim()).filter(Boolean);
    if (current.includes(stack)) {
      current = current.filter(s => s !== stack);
    } else {
      current.push(stack);
    }
    techStack = current.join(', ');
  }

  function addExp() {
    experiences = [...experiences, { year: '', role: '', company: '', desc: '' }];
  }

  function removeExp(index: number) {
    experiences = experiences.filter((_, i) => i !== index);
  }

  function showToast(msg: string, type = 'success') {
    toast = { show: true, msg, type };
    setTimeout(() => toast = { show: false, msg: '', type: '' }, 3000);
  }

  async function saveProfile() {
    saving = true;
    try {
      const skillsArr = skills.split(',').map(s => s.trim()).filter(Boolean);
      const tsArr = techStack.split(',').map(s => s.trim()).filter(Boolean);
      await profileApi.update({
        ...profile,
        skills: JSON.stringify(skillsArr),
        tech_stack: JSON.stringify(tsArr),
        experiences: JSON.stringify(experiences)
      });
      showToast('Profil berhasil disimpan!');
    } catch (e: any) {
      showToast(e.message, 'error');
    } finally {
      saving = false;
    }
  }

  async function uploadAvatar() {
    if (!avatarFile?.[0]) return;
    try {
      const res = await profileApi.uploadAvatar(avatarFile[0]);
      profile.avatar_url = res.avatar_url;
      showToast('Foto profil diupload!');
    } catch (e: any) {
      showToast(e.message, 'error');
    }
  }

  async function uploadCV() {
    if (!cvFile?.[0]) return;
    try {
      const res = await profileApi.uploadCV(cvFile[0]);
      profile.cv_file = res.cv_file;
      showToast('CV berhasil diupload!');
    } catch (e: any) {
      showToast(e.message, 'error');
    }
  }
</script>

<svelte:head><title>Admin — Profil</title></svelte:head>

{#if loading}
  <div class="loading"><div class="spinner"></div></div>
{:else}
<div class="profile-admin">
  <!-- Avatar & CV Section -->
  <div class="top-grid">
    <div class="card">
      <h3 class="card-title">Foto Profil</h3>
      <div class="avatar-preview">
        {#if profile.avatar_url}
          <img src={profile.avatar_url} alt="avatar" />
        {:else}
          <div class="avatar-empty">
            <svg width="40" height="40" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1">
              <path d="M20 21v-2a4 4 0 00-4-4H8a4 4 0 00-4 4v2M12 11a4 4 0 100-8 4 4 0 000 8z"/>
            </svg>
          </div>
        {/if}
      </div>
      <div class="upload-wrap">
        <input type="file" id="avatar-input" accept="image/*" bind:files={avatarFile} style="display:none" on:change={uploadAvatar} />
        <label for="avatar-input" class="btn btn-ghost" style="cursor:pointer">
          <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
            <path d="M21 15v4a2 2 0 01-2 2H5a2 2 0 01-2-2v-4M17 8l-5-5-5 5M12 3v12"/>
          </svg>
          Upload Foto
        </label>
      </div>
    </div>

    <div class="card">
      <h3 class="card-title">Curriculum Vitae</h3>
      <div class="cv-preview">
        {#if profile.cv_file}
          <div class="cv-info">
            <svg width="32" height="32" viewBox="0 0 24 24" fill="none" stroke="var(--accent)" stroke-width="1.5">
              <path d="M14 2H6a2 2 0 00-2 2v16a2 2 0 002 2h12a2 2 0 002-2V8z"/>
              <polyline points="14 2 14 8 20 8"/>
            </svg>
            <span class="cv-name">CV tersedia</span>
            <a href="/cv/download" target="_blank" class="btn btn-ghost btn-sm">Preview</a>
          </div>
        {:else}
          <div class="cv-empty">Belum ada CV yang diupload</div>
        {/if}
      </div>
      <div class="upload-wrap">
        <input type="file" id="cv-input" accept=".pdf" bind:files={cvFile} style="display:none" on:change={uploadCV} />
        <label for="cv-input" class="btn btn-ghost" style="cursor:pointer">
          <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
            <path d="M21 15v4a2 2 0 01-2 2H5a2 2 0 01-2-2v-4M17 8l-5-5-5 5M12 3v12"/>
          </svg>
          Upload CV (PDF)
        </label>
      </div>
    </div>
  </div>

  <!-- Profile Form -->
  <div class="card">
    <h3 class="card-title">Informasi Profil</h3>
    <div class="form-grid">
      <div class="form-group">
        <label for="name">Nama Lengkap</label>
        <input id="name" class="form-control" bind:value={profile.name} placeholder="John Doe" />
      </div>
      <div class="form-group">
        <label for="title">Title / Jabatan</label>
        <input id="title" class="form-control" bind:value={profile.title} placeholder="Full Stack Developer" />
      </div>
      <div class="form-group">
        <label for="email">Email</label>
        <input id="email" type="email" class="form-control" bind:value={profile.email} placeholder="john@example.com" />
      </div>
      <div class="form-group">
        <label for="phone">Nomor Telepon</label>
        <input id="phone" class="form-control" bind:value={profile.phone} placeholder="+62 812 3456 7890" />
      </div>
      <div class="form-group">
        <label for="location">Lokasi</label>
        <input id="location" class="form-control" bind:value={profile.location} placeholder="Jakarta, Indonesia" />
      </div>
      <div class="form-group">
        <label for="years_exp">Pengalaman (tahun)</label>
        <input id="years_exp" type="number" class="form-control" bind:value={profile.years_exp} min="0" />
      </div>
      <div class="form-group">
        <label for="github">GitHub URL</label>
        <input id="github" class="form-control" bind:value={profile.github} placeholder="https://github.com/username" />
      </div>
      <div class="form-group">
        <label for="linkedin">LinkedIn URL</label>
        <input id="linkedin" class="form-control" bind:value={profile.linkedin} placeholder="https://linkedin.com/in/username" />
      </div>
      <div class="form-group span-2">
        <label for="website">Website</label>
        <input id="website" class="form-control" bind:value={profile.website} placeholder="https://yoursite.com" />
      </div>
      <div class="form-group span-2">
        <label for="bio">Bio / Tentang Saya</label>
        <textarea id="bio" class="form-control" bind:value={profile.bio} placeholder="Ceritakan tentang diri Anda..." rows="4"></textarea>
      </div>
      <div class="form-group span-2">
        <label for="skills">Skills (pisahkan dengan koma)</label>
        <input id="skills" class="form-control" bind:value={skills} placeholder="Golang, Svelte, PostgreSQL..." />
      </div>
      <div class="form-group span-2" id="tech-stack">
        <label for="tech_stack">Tech Stack (pisahkan dengan koma)</label>
        <input id="tech_stack" class="form-control" bind:value={techStack} placeholder="React, Node.js, TypeScript..." />
        <small class="hint">Atau pilih dari saran di bawah ini:</small>
        <div class="suggested-stacks">
          {#each suggestedStacks as stack}
            <button type="button" class="stack-chip" class:active={techStack.includes(stack)} on:click={() => toggleStack(stack)}>
              {stack}
            </button>
          {/each}
        </div>
      </div>
    </div>

    <!-- Experiences -->
    <div class="form-group" style="margin-top: 32px;">
      <div style="display:flex; justify-content:space-between; align-items:center; margin-bottom: 16px;">
        <span style="font-weight: 500; font-size: 13px; color: var(--text-muted); font-family: var(--font-display);">Pengalaman Kerja</span>
        <button type="button" class="btn btn-ghost btn-sm" on:click={addExp}>+ Tambah</button>
      </div>
      <div class="exp-list">
        {#each experiences as exp, i}
          <div class="exp-card">
            <div style="display:flex; justify-content:flex-end;">
              <button type="button" class="btn btn-danger btn-sm" on:click={() => removeExp(i)}>Hapus</button>
            </div>
            <div class="form-grid" style="margin-top: 12px;">
              <div class="form-group">
                <label for="exp-year-{i}">Tahun</label>
                <input id="exp-year-{i}" class="form-control" bind:value={exp.year} placeholder="2020 - 2022" />
              </div>
              <div class="form-group">
                <label for="exp-role-{i}">Role</label>
                <input id="exp-role-{i}" class="form-control" bind:value={exp.role} placeholder="Frontend Developer" />
              </div>
              <div class="form-group span-2">
                <label for="exp-company-{i}">Perusahaan</label>
                <input id="exp-company-{i}" class="form-control" bind:value={exp.company} placeholder="Digital Agency" />
              </div>
              <div class="form-group span-2">
                <label for="exp-desc-{i}">Deskripsi</label>
                <textarea id="exp-desc-{i}" class="form-control" bind:value={exp.desc} placeholder="Deskripsi pekerjaan" rows="2"></textarea>
              </div>
            </div>
          </div>
        {/each}
      </div>
    </div>

    <div class="form-actions">
      <button class="btn btn-primary" on:click={saveProfile} disabled={saving}>
        {#if saving}<div class="spinner" style="width:16px;height:16px;border-width:2px"></div>{/if}
        {saving ? 'Menyimpan...' : 'Simpan Profil'}
      </button>
    </div>
  </div>
</div>
{/if}

{#if toast.show}
  <div class="toast {toast.type === 'error' ? 'toast-error' : 'toast-success'}">{toast.msg}</div>
{/if}

<style>
  .loading { display: flex; justify-content: center; padding: 80px; }

  .profile-admin { max-width: 900px; display: flex; flex-direction: column; gap: 24px; }

  .top-grid { display: grid; grid-template-columns: 1fr 1fr; gap: 24px; }

  .card-title { font-size: 1rem; font-weight: 700; margin-bottom: 20px; font-family: var(--font-display); }

  .avatar-preview {
    width: 120px; height: 120px;
    border-radius: 20px;
    overflow: hidden;
    border: 1px solid var(--border);
    margin: 0 auto 16px;
  }

  .avatar-preview img { width: 100%; height: 100%; object-fit: cover; }

  .avatar-empty {
    width: 100%; height: 100%;
    background: var(--bg-elevated);
    display: flex; align-items: center; justify-content: center;
    color: var(--text-dim);
  }

  .upload-wrap { display: flex; justify-content: center; }

  .cv-preview { margin-bottom: 16px; }
  .cv-info { display: flex; align-items: center; gap: 12px; padding: 16px; background: var(--bg-elevated); border-radius: var(--radius); border: 1px solid var(--border); }
  .cv-name { flex: 1; font-size: 14px; color: var(--text-muted); }
  .cv-empty { padding: 20px; text-align: center; color: var(--text-dim); font-size: 13px; background: var(--bg-elevated); border-radius: var(--radius); }

  .btn-sm { padding: 6px 12px; font-size: 12px; }

  .form-grid { display: grid; grid-template-columns: repeat(2, 1fr); gap: 16px; }
  .span-2 { grid-column: span 2; }

  .hint { font-size: 12px; color: var(--text-dim); margin-top: 4px; }

  .form-actions { display: flex; justify-content: flex-end; margin-top: 24px; padding-top: 24px; border-top: 1px solid var(--border); }

  .exp-list { display: flex; flex-direction: column; gap: 16px; }
  .exp-card { background: var(--bg-elevated); padding: 16px; border: 1px solid var(--border); border-radius: var(--radius); }

  .suggested-stacks {
    display: flex;
    flex-wrap: wrap;
    gap: 8px;
    margin-top: 8px;
  }

  .stack-chip {
    padding: 4px 10px;
    font-size: 12px;
    border-radius: 999px;
    background: var(--bg-elevated);
    border: 1px solid var(--border);
    color: var(--text-muted);
    cursor: pointer;
    transition: var(--transition);
  }

  .stack-chip:hover {
    border-color: var(--text-dim);
    color: var(--text);
  }

  .stack-chip.active {
    background: var(--accent-glow);
    border-color: var(--accent);
    color: var(--accent);
  }

  @media (max-width: 768px) {
    .top-grid, .form-grid { grid-template-columns: 1fr; }
    .span-2 { grid-column: span 1; }
  }
</style>
