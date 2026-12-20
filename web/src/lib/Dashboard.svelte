<script>
  import { onMount, tick } from 'svelte';
  import { goto } from '$app/navigation';
  import PortalHeader from '#lib/PortalHeader.svelte';
  import RequestCard from '#lib/RequestCard.svelte';
  import Landscape from './Landscape.svelte';
  import { stages } from './stages.js';
  import { api } from '#lib/api';

  let { admin = false } = $props();
  let account = $state(null);
  let projects = $state([]);
  let page = $state(1);
  let selectedId = $state(null);
  let selected = $derived(projects.find(item => item.id === selectedId) ?? projects[0]);
  let more = $state(false);
  let loading = $state(true);
  let loadError = $state('');
  let success = $state('');
  let creating = $state(false);
  let title = $state('');
  let description = $state('');
  let titleInput = $state();
  let saving = $state(false);
  let createError = $state('');

  onMount(() => { load(); });

  async function load(next = page) {
    loading = true;
    loadError = '';
    try {
      if (!account) {
        const user = await api('session');
        if (!user.admin && !admin) await api('leads/claim', { method: 'POST' });
        account = user;
      }
      if (account.admin !== admin) {
        await goto(account.admin ? '/admin/' : '/panel/', { replaceState: true });
        return;
      }
      const result = await api('requests?page=' + next);
      if (page !== next) selectedId = null;
      projects = result.projects;
      more = result.more;
      page = next;
    } catch (failure) {
      if (failure.status === 401) {
        await goto('/acceso/', { replaceState: true });
        return;
      }
      loadError = failure.message;
    } finally {
      loading = false;
    }
  }

  async function newRequest() {
    success = '';
    creating = true;
    await tick();
    titleInput?.focus();
  }

  async function submit(event) {
    event.preventDefault();
    saving = true;
    createError = '';
    try {
      await api('requests', { method: 'POST', data: { title, description } });
      selectedId = null;
      title = description = '';
      creating = false;
      success = 'Recibimos tu solicitud. Aquí podrás consultar las novedades.';
      await load(1);
    } catch (failure) {
      createError = failure.message;
    } finally {
      saving = false;
    }
  }

  async function saved() {
    success = 'Actualización guardada. El cliente ya puede verla en su panel.';
    await load(1);
  }
</script>

<svelte:head>
  <title>{admin ? 'Solicitudes' : 'Mis proyectos'} · Santillan</title>
  <meta name="robots" content="noindex" />
</svelte:head>

<div class="relative isolate overflow-hidden text-ink">
  <Landscape compact />
  <PortalHeader {account} />
  <div class="shell py-10 md:py-14">
    <header class="flex flex-wrap items-end justify-between gap-4">
      <div class="cascade grid gap-2">
        <p class="text-sm font-semibold text-[#77f3ce]">{admin ? 'Administración' : 'Portal de clientes'}</p>
        <h1 class="display text-5xl sm:text-6xl">{admin ? 'Solicitudes' : 'Mis proyectos'}</h1>
        <p class="max-w-[42ch] text-[#e4f0fa]">{admin ? 'Revisa lo que llega y comparte el avance con cada cliente.' : 'Consulta tus solicitudes y la última actualización de cada proyecto.'}</p>
      </div>
      {#if account && !admin && !creating && !loading && !loadError}
        <button class="button" onclick={newRequest}>Nueva solicitud</button>
      {/if}
    </header>

    </div>
</div>
<main id="contenido" class="shell py-8 md:py-12">
  <div class="grid gap-6">
    {#if success}<p class="notice" role="status">{success}</p>{/if}
    {#if creating}
      <section class="reveal mx-auto w-full max-w-2xl rounded-xl border border-line bg-panel p-5 sm:p-7">
        <h2 class="text-xl font-semibold">Cuéntanos qué necesitas</h2>
        <form method="post" class="mt-5 grid gap-5" onsubmit={submit}>
          <label class="field">Nombre del proyecto
            <input name="title" maxlength="100" bind:this={titleInput} bind:value={title} required />
          </label>
          <div class="field">
            <label for="description">¿Qué quieres resolver?</label>
            <textarea id="description" aria-describedby="description-help" name="description" rows="5" maxlength="3000" bind:value={description} required></textarea>
            <small id="description-help">Cuéntanos quién lo va a usar y qué debería poder hacer.</small>
          </div>
          {#if createError}<p class="error" role="alert">{createError}</p>{/if}
          <div class="flex flex-wrap gap-3">
            <button class="button" disabled={saving}>{saving ? 'Enviando…' : 'Enviar solicitud'}</button>
            <button class="button secondary" type="button" disabled={saving} onclick={() => (creating = false)}>Cancelar</button>
          </div>
        </form>
      </section>
    {/if}
    {#if loading}
      <p class="notice" role="status">Cargando solicitudes…</p>
    {:else if loadError}
      <div class="grid gap-3">
        <p class="error" role="alert">{loadError}</p>
        <button class="button secondary" onclick={() => load()}>Reintentar</button>
      </div>
    {:else if projects.length}
      <div class="grid items-start gap-6 lg:grid-cols-[minmax(260px,1fr)_2fr]">
        <nav class="cascade flex gap-2 overflow-x-auto lg:grid lg:max-h-[65vh] lg:overflow-y-auto" aria-label="Elegir proyecto">
          {#each projects as project (project.id)}
            <button class="choice" aria-current={selected.id === project.id ? 'true' : undefined} onclick={() => { selectedId = project.id; success = ''; }}>
              <span class="block truncate font-semibold">{project.title}</span>
              <span class="block truncate text-sm">{admin ? project.email : stages[project.status]}</span>
              {#if admin}<span class="mt-2 block text-sm font-medium">{stages[project.status]}</span>{/if}
            </button>
          {/each}
        </nav>
        {#key selected.id}
          <RequestCard project={selected} {admin} onSaved={saved} />
        {/key}
      </div>
    {:else if !creating && page === 1}
      <section class="reveal grid max-w-2xl gap-3 border-l-2 border-mint py-3 pl-6">
        <h2 class="text-lg font-semibold">{admin ? 'Aún no hay solicitudes' : 'Tus solicitudes aparecerán aquí'}</h2>
        <p class="text-copy">{admin ? 'Cuando un cliente envíe una solicitud, podrás revisarla desde esta página.' : 'Cuando envíes tu primera solicitud, podrás ver su estado y las novedades desde aquí.'}</p>
      </section>
    {/if}
    {#if !loading && !loadError && (page > 1 || more)}
      <nav class="flex flex-wrap items-center gap-3" aria-label="Páginas de solicitudes">
        {#if page > 1}<button class="button secondary" onclick={() => load(page - 1)}>Anterior</button>{/if}
        <span class="text-sm text-copy">Página {page}</span>
        {#if more}<button class="button secondary" onclick={() => load(page + 1)}>Siguiente</button>{/if}
      </nav>
    {/if}
  </div>
</main>

<style>
  .choice {
    flex: 0 0 min(80%, 320px);
    min-width: 0;
    padding: 16px 20px;
    background: var(--color-panel);
    border-radius: 12px;
    text-align: left;
  }
  .choice:is(:hover,:focus-visible) { background: var(--color-tint); }
  .choice[aria-current] { color: var(--color-paper); background: var(--color-mint); }
</style>
