<script>
  import { t, link, english } from '#lib/i18n.js';
  import { onMount, tick } from 'svelte';
  import { goto } from '$app/navigation';
  import PortalHeader from '#lib/PortalHeader.svelte';
  import RequestCard from '#lib/RequestCard.svelte';
  import Landscape from './Landscape.svelte';
  import { stages as spanishStages, englishStages } from './stages.js';
  import { api } from '#lib/api';

  const stages = t(spanishStages, englishStages);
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
        await goto(link(account.admin ? '/admin/' : '/panel/'), { replaceState: true });
        return;
      }
      const result = await api('requests?page=' + next);
      if (page !== next) selectedId = null;
      projects = result.projects.map(project => {
        if (!english() || !project.quoteStage) return project;
        return { ...project, title: project.title.replace(/^Cotización #/, 'Quote #') };
      });
      more = result.more;
      page = next;
    } catch (failure) {
      if (failure.status === 401) {
        await goto(link('/acceso/'), { replaceState: true });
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
      success = t('Recibimos tu solicitud. Aquí podrás consultar las novedades.', 'We received your request. Updates will appear here.');
      await load(1);
    } catch (failure) {
      createError = failure.message;
    } finally {
      saving = false;
    }
  }

  async function saved() {
    success = t('Actualización guardada. El cliente ya puede verla en su panel.', 'Update saved. The client can now see it on their dashboard.');
    await load(1);
  }
</script>

<svelte:head>
  <title>{admin ? t('Solicitudes', 'Requests') : t('Mis proyectos', 'My projects')} · Santillan</title>
  <meta name="robots" content="noindex" />
</svelte:head>

<div class="relative isolate overflow-hidden text-ink">
  <Landscape compact />
  <PortalHeader {account} />
  <div class="shell py-10 md:py-14">
    <header class="flex flex-wrap items-end justify-between gap-4">
      <div class="cascade grid gap-2">
        <p class="text-sm font-semibold text-[#77f3ce]">{admin ? t('Administración', 'Administration') : t('Portal de clientes', 'Client portal')}</p>
        <h1 class="display text-5xl sm:text-6xl">{admin ? t('Solicitudes', 'Requests') : t('Mis proyectos', 'My projects')}</h1>
        <p class="max-w-[42ch] text-[#e4f0fa]">{admin ? t('Revisa lo que llega y comparte el avance con cada cliente.', 'Review incoming requests and share progress with each client.') : t('Consulta tus solicitudes y la última actualización de cada proyecto.', 'Review your requests and the latest update for each project.')}</p>
      </div>
      {#if account && !admin && !creating && !loading && !loadError}
        <button class="button" onclick={newRequest}>{t('Nueva solicitud', 'New request')}</button>
      {/if}
    </header>

    </div>
</div>
<main id="contenido" class="shell py-8 md:py-12">
  <div class="grid gap-6">
    {#if success}<p class="notice" role="status">{success}</p>{/if}
    {#if creating}
      <section class="reveal mx-auto w-full max-w-2xl rounded-xl border border-line bg-panel p-5 sm:p-7">
        <h2 class="text-xl font-semibold">{t('Cuéntanos qué necesitas', 'Tell us what you need')}</h2>
        <form method="post" class="mt-5 grid gap-5" onsubmit={submit}>
          <label class="field">{t('Nombre del proyecto', 'Project name')}
            <input name="title" maxlength="100" bind:this={titleInput} bind:value={title} required />
          </label>
          <div class="field">
            <label for="description">{t('¿Qué quieres resolver?', 'What problem do you want to solve?')}</label>
            <textarea id="description" aria-describedby="description-help" name="description" rows="5" maxlength="3000" bind:value={description} required></textarea>
            <small id="description-help">{t('Cuéntanos quién lo va a usar y qué debería poder hacer.', 'Tell us who will use it and what they need to do.')}</small>
          </div>
          {#if createError}<p class="error" role="alert">{createError}</p>{/if}
          <div class="flex flex-wrap gap-3">
            <button class="button" disabled={saving}>{saving ? t('Enviando…', 'Sending…') : t('Enviar solicitud', 'Submit request')}</button>
            <button class="button secondary" type="button" disabled={saving} onclick={() => (creating = false)}>{t('Cancelar', 'Cancel')}</button>
          </div>
        </form>
      </section>
    {/if}
    {#if loading}
      <p class="notice" role="status">{t('Cargando solicitudes…', 'Loading requests…')}</p>
    {:else if loadError}
      <div class="grid gap-3">
        <p class="error" role="alert">{loadError}</p>
        <button class="button secondary" onclick={() => load()}>{t('Reintentar', 'Try again')}</button>
      </div>
    {:else if projects.length}
      <div class="grid items-start gap-6 lg:grid-cols-[minmax(260px,1fr)_2fr]">
        <nav class="cascade flex gap-2 overflow-x-auto lg:grid lg:max-h-[65vh] lg:overflow-y-auto" aria-label={t('Elegir proyecto', 'Choose a project')}>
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
        <h2 class="text-lg font-semibold">{admin ? t('Aún no hay solicitudes', 'No requests yet') : t('Tus solicitudes aparecerán aquí', 'Your requests will appear here')}</h2>
        <p class="text-copy">{admin ? t('Cuando un cliente envíe una solicitud, podrás revisarla desde esta página.', 'When a client submits a request you can review it here.') : t('Cuando envíes tu primera solicitud, podrás ver su estado y las novedades desde aquí.', 'After your first request, you can check its status and updates here.')}</p>
      </section>
    {/if}
    {#if !loading && !loadError && (page > 1 || more)}
      <nav class="flex flex-wrap items-center gap-3" aria-label={t('Páginas de solicitudes', 'Request pages')}>
        {#if page > 1}<button class="button secondary" onclick={() => load(page - 1)}>{t('Anterior', 'Previous')}</button>{/if}
        <span class="text-sm text-copy">{t('Página', 'Page')} {page}</span>
        {#if more}<button class="button secondary" onclick={() => load(page + 1)}>{t('Siguiente', 'Next')}</button>{/if}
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
