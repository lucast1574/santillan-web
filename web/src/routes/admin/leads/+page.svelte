<script>
  import { t, link } from '#lib/i18n.js';
  import { onMount } from 'svelte';
  import { goto } from '$app/navigation';
  import { Mail, Phone, RefreshCw, X } from '@lucide/svelte';
  import { api } from '#lib/api';
  import PortalHeader from '#lib/PortalHeader.svelte';

  const stages = { new: t('Nuevo', 'New'), contacted: t('Contactado', 'Contacted'), quoted: t('Cotizado', 'Quoted'), won: t('Ganado', 'Won'), lost: t('Perdido', 'Lost') };
  const date = new Intl.DateTimeFormat(t('es-PE', 'en-US'), { day: 'numeric', month: 'short', year: 'numeric' });
  let account = $state(null);
  let leads = $state([]);
  let loading = $state(true);
  let more = $state(false);
  let saving = $state(false);
  let error = $state('');
  let dragged = $state(null);
  let selected = $state(null);
  let proposal = $state('');
  let dialog;
  let columns = $derived(Object.entries(stages).map(([key, label]) => ({
    key, label, items: leads.filter(lead => lead.stage === key)
  })));

  onMount(() => { load(); });

  async function load(append = false) {
    loading = true;
    error = '';
    try {
      account = await api('session');
      if (!account.admin) return goto(link('/panel/'), { replaceState: true });
      const cursor = append ? '?before=' + leads.at(-1).id : '';
      const result = await api('leads' + cursor);
      leads = append ? [...leads, ...result.leads] : result.leads;
      more = result.more;
    } catch (failure) {
      handleError(failure);
    } finally {
      loading = false;
    }
  }

  function handleError(failure) {
    if (failure.status === 401 || failure.status === 403) {
      leads = [];
      goto(link('/acceso/'), { replaceState: true });
    } else {
      error = failure.message;
    }
  }

  async function move(lead, stage, text) {
    dragged = null;
    if (!lead || saving || loading || (lead.stage === stage && text === undefined)) return;
    saving = true;
    error = '';
    try {
      const result = await api('leads/' + lead.id, {
        method: 'PATCH', data: { stage, updatedAt: lead.updatedAt, proposal: text }
      });
      if (text !== undefined) lead.proposal = text.trim();
      lead.stage = stage;
      lead.updatedAt = result.updatedAt;
      dialog.close();
    } catch (failure) {
      handleError(failure);
    } finally {
      saving = false;
    }
  }
</script>

<svelte:head><title>Leads · Santillan</title><meta name="robots" content="noindex" /></svelte:head>
<PortalHeader {account} current="leads" />
<main id="contenido" class="shell grid gap-6 py-10">
  <header class="flex flex-wrap items-center justify-between gap-4">
    <div class="grid gap-3">
      <h1 class="display text-5xl">Leads</h1>
      <p class="text-copy">{t('Abre una consulta para publicar una propuesta o cambiar su etapa.', 'Open an inquiry to publish a proposal or change its stage.')}</p>
    </div>
    <button class="button secondary" disabled={loading || saving} onclick={() => load()}><RefreshCw size={17} /> {t('Actualizar', 'Refresh')}</button>
  </header>
  {#if error}<p class="error" role="alert">{error}</p>{/if}
  {#if loading}<p role="status">{t('Cargando consultas…', 'Loading inquiries…')}</p>{/if}
  {#if account?.admin}
    <div class="board">
      {#each columns as { key, label, items } (key)}
        <section aria-label={label} class="lane"
          ondragover={event => { if (dragged) event.preventDefault(); }}
          ondrop={event => { event.preventDefault(); move(dragged, key); }}>
          <h2 class="mb-4 flex items-center justify-between font-semibold">
            {label}<span class="font-mono text-sm text-muted">{items.length}</span>
          </h2>
          <div class="grid gap-4">
            {#each items as lead (lead.id)}
              <button class="reveal grid min-w-0 gap-3 rounded-xl border border-line bg-panel p-4 text-left wrap-anywhere hover:bg-tint focus-visible:bg-tint"
                disabled={saving || loading} draggable="true"
                ondragstart={event => { dragged = lead; event.dataTransfer.setData('text/plain', String(lead.id)); }}
                ondragend={() => dragged = null}
                onclick={() => { error = ''; selected = lead; proposal = lead.proposal; dialog.showModal(); }}>
                <strong class="font-semibold">{lead.name}</strong>
                <span class="line-clamp-3 text-sm text-copy">{lead.message}</span>
                <time class="text-xs text-muted" datetime={lead.createdAt}>{date.format(new Date(lead.createdAt))}</time>
              </button>
            {:else}
              <p class="py-4 text-sm text-muted">{t('Sin consultas', 'No inquiries')}</p>
            {/each}
          </div>
        </section>
      {/each}
    </div>
    {#if more}<button class="button secondary" disabled={saving || loading} onclick={() => load(true)}>{t('Cargar consultas anteriores', 'Load older inquiries')}</button>{/if}
  {/if}
</main>

<dialog bind:this={dialog} aria-labelledby="lead-name" closedby="any" onclose={() => selected = null}
  class="m-auto max-h-[90svh] w-[min(92vw,520px)] rounded-2xl border border-line bg-panel text-ink backdrop:bg-paper/80">
  {#if selected}
    <div class="reveal grid min-w-0 gap-6 p-5 wrap-anywhere sm:p-8">
      <header class="flex items-center justify-between gap-4">
        <h2 class="text-2xl font-semibold" id="lead-name">{selected.name}</h2>
        <button class="grid size-11 shrink-0 place-items-center rounded-lg hover:bg-tint focus-visible:bg-tint" aria-label={t('Cerrar', 'Close')} onclick={() => dialog.close()}><X /></button>
      </header>
      <div class="grid justify-items-start">
        <a class="text-link" href={'mailto:' + encodeURIComponent(selected.email).replace('%40','@')}><Mail class="shrink-0" size={18} />{selected.email}</a>
        <a class="text-link" href={'tel:' + selected.phone}><Phone size={18} />{selected.phone}</a>
      </div>
      <p class="whitespace-pre-wrap text-copy">{selected.message}</p>
      <form class="grid gap-4" onsubmit={event => {
        event.preventDefault();
        move(selected, ['new', 'contacted'].includes(selected.stage) ? 'quoted' : selected.stage, proposal);
      }}>
        <label class="field">{t('Propuesta para el cliente', 'Client proposal')}
          <textarea rows="4" bind:value={proposal} maxlength="3000" required placeholder={t('Alcance, precio, moneda y plazo estimado', 'Scope, price, currency and estimated timeline')}></textarea>
          <small>{t('Se mostrará en el panel cuando el cliente vincule su cuenta. No se envía por correo.', 'The proposal will appear in the dashboard when the client links their account. It will not be emailed.')}</small>
        </label>
        {#if error}<p class="error" role="alert">{error}</p>{/if}
        <button class="button" disabled={saving || !proposal.trim() || proposal.trim() === selected.proposal}>{t('Publicar propuesta', 'Publish proposal')}</button>
      </form>
      <fieldset disabled={saving || proposal.trim() !== selected.proposal}>
        <legend class="mb-3 font-semibold">{t('Mover a otra etapa', 'Move to another stage')}</legend>
        <div class="flex flex-wrap gap-2">
          {#each Object.entries(stages) as [stage, label]}
            <button class={['button px-3 text-sm', selected.stage !== stage && 'secondary']} aria-pressed={selected.stage === stage} onclick={() => move(selected, stage)}>{label}</button>
          {/each}
        </div>
      </fieldset>
    </div>
  {/if}
</dialog>

<style>
  .board { display:grid; grid-template-columns:repeat(5,minmax(205px,1fr)); gap:16px; overflow-x:auto; padding-bottom:16px; scroll-snap-type:x proximity; }
  .lane { padding:14px; min-height:40vh; background:#0c1623; border-top:3px solid #8cc8ff; border-radius:10px; scroll-snap-align:start; }
  .lane button:enabled { cursor:grab; }
  .lane button:active { cursor:grabbing; }
  .lane:nth-child(2) { border-color:#b5adff; }
  .lane:nth-child(3) { border-color:#ffcc92; }
  .lane:nth-child(4) { border-color:var(--color-mint); }
  .lane:nth-child(5) { border-color:var(--color-muted); }
  @media (max-width:640px) { .board { grid-template-columns:repeat(5,85%); } }
</style>
