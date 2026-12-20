<script>
  import { api } from '#lib/api';

  let { project, admin, onSaved } = $props();
  let status = $state('');
  let note = $state('');
  let editing = $state(false);
  let busy = $state(false);
  let error = $state('');

  const labels = {
    received: 'Recibida', review: 'En revisión', in_progress: 'En desarrollo',
    completed: 'Entregada', closed: 'Cerrada'
  };
  const dateFormat = new Intl.DateTimeFormat('es', { dateStyle: 'medium' });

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

<article class="grid gap-4 rounded-xl border border-line bg-panel p-5 sm:p-6">
  <header class="flex flex-wrap items-start justify-between gap-3">
    <div class="grid min-w-0 gap-1.5">
      <h2 class="text-xl font-semibold wrap-anywhere">{project.title}</h2>
      {#if admin}<p class="text-sm break-all text-muted">{project.email}</p>{/if}
    </div>
    <span class="w-fit rounded-md bg-tint px-2.5 py-1.5 text-sm font-semibold text-wine">{labels[project.status]}</span>
  </header>
  <p class="text-sm text-muted">Actualizada el <time datetime={project.updatedAt}>{dateFormat.format(new Date(project.updatedAt))}</time></p>
  {#if project.note}
    <div class="grid gap-1.5 border-l-2 border-wine bg-paper px-4 py-3">
      <p class="text-sm font-semibold">Última actualización</p>
      <p class="wrap-anywhere whitespace-pre-wrap text-copy">{project.note}</p>
    </div>
  {/if}
  <details class="group">
    <summary class="flex min-h-11 w-fit cursor-pointer list-none items-center gap-1.5 rounded-sm py-2.5 pr-2 text-sm font-semibold text-wine hover:underline focus-visible:bg-tint">
      <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round" class="group-open:rotate-90" aria-hidden="true"><path d="m9 6 6 6-6 6" /></svg>
      Ver la solicitud
    </summary>
    <p class="mt-1 wrap-anywhere whitespace-pre-wrap text-copy">{project.description}</p>
  </details>
  {#if admin && !editing}
    <button type="button" class="button secondary" onclick={edit}>Actualizar solicitud</button>
  {/if}
  {#if admin && editing}
    <form method="post" class="grid gap-4 border-t border-line pt-5" onsubmit={save}>
      <fieldset class="grid gap-3">
        <legend class="mb-2 text-sm font-semibold">Estado</legend>
        <div class="flex flex-wrap gap-2">
          {#each Object.entries(labels) as [key, label] (key)}
            <label class="cursor-pointer">
              <input class="peer sr-only" type="radio" value={key} bind:group={status} />
              <span class="inline-flex min-h-11 items-center rounded-lg border border-line px-3 text-sm peer-checked:border-wine peer-checked:bg-wine peer-checked:text-white peer-focus-visible:underline">{label}</span>
            </label>
          {/each}
        </div>
      </fieldset>
      <label class="field">Actualización para el cliente
        <textarea name="note" rows="3" maxlength="1500" bind:value={note}></textarea>
      </label>
      {#if error}<p class="error" role="alert">{error}</p>{/if}
      <div class="flex flex-wrap gap-3">
        <button class="button" disabled={busy}>{busy ? 'Guardando…' : 'Guardar cambios'}</button>
        <button class="button secondary" type="button" disabled={busy} onclick={() => (editing = false)}>Cancelar</button>
      </div>
    </form>
  {/if}
</article>
