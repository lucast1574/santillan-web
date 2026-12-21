<script>
  import { t, link } from '#lib/i18n.js';
  import { api } from '#lib/api';

  let { project, admin, onSaved } = $props();
  let status = $state('');
  let note = $state('');
  let editing = $state(false);
  let busy = $state(false);
  let error = $state('');

  import { stages, englishStages, milestones } from './stages.js';
  const labels = t(stages, englishStages);
  const quoteLabels = { new: t('Recibida', 'Received'), contacted: t('En conversación', 'In discussion'), quoted: t('Cotizada', 'Quoted'), won: t('Aceptada', 'Accepted'), lost: t('Cerrada', 'Closed') };
  const dateFormat = new Intl.DateTimeFormat(t('es-PE', 'en-US'), { dateStyle: 'medium' });

  function edit() {
    status = project.status;
    note = project.note;
    error = '';
    editing = true;
  }

  async function save(event) {
    event.preventDefault();
    busy = true;
    error = '';
    try {
      await api('requests/' + project.id, {
        method: 'PATCH', data: { status, note, updatedAt: project.updatedAt }
      });
      editing = false;
      await onSaved();
    } catch (failure) {
      error = failure.message;
    } finally {
      busy = false;
    }
  }
</script>

<article class="reveal grid min-w-0 gap-5 rounded-xl border border-line bg-panel p-5 sm:p-6">
  <header class="flex flex-wrap items-start justify-between gap-3">
    <div class="grid min-w-0 gap-1.5">
      <h2 class="text-2xl font-semibold wrap-anywhere">{project.title}</h2>
      {#if admin}<p class="text-sm break-all text-muted">{project.email}</p>{/if}
    </div>
    <span class="w-fit rounded-md bg-tint px-2.5 py-1.5 text-sm font-semibold text-mint">{labels[project.status]}</span>
  </header>
  <p class="text-sm text-muted">{t('Actualizada el', 'Updated on')} <time datetime={project.updatedAt}>{dateFormat.format(new Date(project.updatedAt))}</time></p>
  {#if project.status !== 'closed'}
    <ol class="grid grid-cols-2 gap-3 sm:grid-cols-4" aria-label={t('Avance del proyecto', 'Project progress')}>
      {#each milestones as key, i}
        <li class={["step", { reached: i <= milestones.indexOf(project.status) }]} aria-current={key === project.status ? 'step' : undefined}>
          {labels[key]}
        </li>
      {/each}
    </ol>
  {/if}
  {#if project.quoteStage}
    <section class="grid gap-3 rounded-xl bg-paper p-4">
      <h3 class="font-semibold text-mint">{t('Cotización ·', 'Quote ·')} {quoteLabels[project.quoteStage]}</h3>
      <p class="whitespace-pre-wrap text-copy wrap-anywhere">{project.proposal || (project.quoteStage === 'lost' ? t('Consulta cerrada.', 'Inquiry closed.') : t('Recibimos tu consulta. Aquí podrás ver la propuesta cuando esté disponible.', 'We received your inquiry. Your proposal will appear here when it is ready.'))}</p>
      {#if admin}<a class="text-link w-fit" href={link('/admin/leads/')}>{t('Gestionar en Leads', 'Manage in Leads')}</a>{/if}
    </section>
  {/if}
  {#if project.note}
    <div class="grid gap-1.5 border-l-2 border-mint bg-paper px-4 py-3">
      <p class="text-sm font-semibold">{t('Última actualización', 'Latest update')}</p>
      <p class="wrap-anywhere whitespace-pre-wrap text-copy">{project.note}</p>
    </div>
  {/if}
  <details class="group" open={admin || !project.note}>
    <summary class="flex min-h-11 w-fit cursor-pointer list-none items-center gap-1.5 rounded-sm py-2.5 pr-2 text-sm font-semibold text-mint hover:underline focus-visible:bg-tint">
      <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round" class="group-open:rotate-90" aria-hidden="true"><path d="m9 6 6 6-6 6" /></svg>
      {t('Solicitud original', 'Original request')}
    </summary>
    <p class="mt-1 wrap-anywhere whitespace-pre-wrap text-copy">{project.description}</p>
  </details>
  {#if admin && !editing}
    <button type="button" class="button secondary" onclick={edit}>{t('Actualizar solicitud', 'Update request')}</button>
  {/if}
  {#if admin && editing}
    <form method="post" class="grid gap-4 border-t border-line pt-5" onsubmit={save}>
      <fieldset class="grid gap-3">
        <legend class="mb-2 text-sm font-semibold">{t('Estado', 'Status')}</legend>
        <div class="flex flex-wrap gap-2">
          {#each Object.entries(labels) as [key, label] (key)}
            <label class="cursor-pointer">
              <input class="peer sr-only" type="radio" value={key} bind:group={status} />
              <span class="inline-flex min-h-11 items-center rounded-lg border border-line px-3 text-sm peer-checked:border-mint peer-checked:bg-mint peer-checked:text-paper peer-focus-visible:underline">{label}</span>
            </label>
          {/each}
        </div>
      </fieldset>
      <label class="field">{t('Actualización para el cliente', 'Update for the client')}
        <textarea name="note" rows="3" maxlength="1500" bind:value={note}></textarea>
      </label>
      {#if error}<p class="error" role="alert">{error}</p>{/if}
      <div class="flex flex-wrap gap-3">
        <button class="button" disabled={busy}>{busy ? t('Guardando…', 'Saving…') : t('Guardar cambios', 'Save changes')}</button>
        <button class="button secondary" type="button" disabled={busy} onclick={() => (editing = false)}>{t('Cancelar', 'Cancel')}</button>
      </div>
    </form>
  {/if}
</article>

<style>
  .step { font-size: .8125rem; color: var(--color-muted); text-wrap: balance; }
  .step::before {
    content: "";
    display: block;
    height: 5px;
    border-radius: 4px;
    margin-bottom: 10px;
    background: var(--color-tint);
  }
  .reached { color: var(--color-mint); font-weight: 600; }
  .reached::before { background: currentColor; }
  @media (prefers-reduced-motion: no-preference) {
    .reached::before { transform-origin: left; animation: fill .35s ease-out backwards; }
    .reached:nth-child(2)::before { animation-delay:.12s; }
    .reached:nth-child(3)::before { animation-delay:.24s; }
    .reached:nth-child(4)::before { animation-delay:.36s; }
    summary svg { transition:rotate .25s; }
    details[open] p { animation:reveal .3s ease-out; }
    @keyframes fill { from { transform: scaleX(0); } }
  }
</style>
