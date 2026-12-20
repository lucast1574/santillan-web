<script>
  import { onMount, tick } from 'svelte';
  import { goto } from '$app/navigation';
  import PortalHeader from '#lib/PortalHeader.svelte';
  import RequestCard from '#lib/RequestCard.svelte';
  import { api } from '#lib/api';

  let { admin = false } = $props();
  let account = $state(null);
  let projects = $state([]);
  let page = $state(1);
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
      account ??= await api('session');
      if (account.admin !== admin) {
        await goto(account.admin ? '/admin/' : '/panel/', { replaceState: true });
        return;
      }
      const result = await api('requests?page=' + next);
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
  <title>{admin ? 'Solicitudes' : 'Mis proyectos'} · Santillán</title>
  <meta name="robots" content="noindex" />
</svelte:head>

<PortalHeader {account} />
<main id="contenido" class="shell py-8 md:py-12">
  <div class="mx-auto grid max-w-3xl gap-6">
    <header class="flex flex-wrap items-end justify-between gap-4">
      <div class="grid gap-2">
        <p class="eyebrow">{admin ? 'Administración' : 'Portal de clientes'}</p>
        <h1 class="display text-5xl sm:text-6xl">{admin ? 'Solicitudes' : 'Mis proyectos'}</h1>
        <p class="text-copy">{admin ? 'Revisa lo que llega y comparte el avance con cada cliente.' : 'Consulta tus solicitudes y la última actualización de cada proyecto.'}</p>
      </div>
      {#if account && !admin && !creating && !loading && !loadError}
        <button class="button" onclick={newRequest}>Nueva solicitud</button>
      {/if}
    </header>

    {#if success}<p class="notice" role="status">{success}</p>{/if}
    {#if creating}
      <section class="rounded-xl border border-line bg-panel p-5 sm:p-7">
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
      <div class="grid gap-4">
        {#each projects as project (project.id)}
          <RequestCard {project} {admin} onSaved={saved} />
        {/each}
      </div>
    {:else if !creating && page === 1}
      <section class="grid gap-2 rounded-xl border border-line bg-panel p-6">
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
