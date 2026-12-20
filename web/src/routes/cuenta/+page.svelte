<script>
  import { onMount } from 'svelte';
  import { goto } from '$app/navigation';
  import PortalHeader from '#lib/PortalHeader.svelte';
  import { api } from '#lib/api';

  let account = $state(null);
  let error = $state('');
  let success = $state('');
  let current = $state('');
  let newPassword = $state('');
  let busy = $state(false);

  onMount(() => { load(); });

  async function load() {
    error = '';
    try {
      account = await api('session');
    } catch (failure) {
      if (failure.status === 401) await goto('/acceso/', { replaceState: true });
      else error = failure.message;
    }
  }

  async function changePassword(event) {
    event.preventDefault();
    busy = true;
    error = success = '';
    try {
      await api('password', { method: 'POST', data: { current, new: newPassword } });
      current = newPassword = '';
      success = 'Tu contraseña se actualizó.';
    } catch (failure) {
      error = failure.message;
    } finally {
      busy = false;
    }
  }

  async function logout() {
    busy = true;
    error = success = '';
    try {
      await api('logout', { method: 'POST' });
      await goto('/acceso/', { replaceState: true });
    } catch (failure) {
      error = failure.message;
    } finally {
      busy = false;
    }
  }
</script>

<svelte:head>
  <title>Mi cuenta · Santillan</title>
  <meta name="robots" content="noindex" />
</svelte:head>
<div class="bg-[#101d2c] text-paper"><PortalHeader {account} current="account" /></div>
<main id="contenido" class="shell py-8 md:py-12">
  <div class="cascade mx-auto grid max-w-xl gap-6">
    <h1 class="display text-5xl">Mi cuenta</h1>
    {#if error}<p class="error" role="alert">{error}</p>{/if}
    {#if success}<p class="notice" role="status">{success}</p>{/if}
    {#if account}
      <section class="grid gap-4 rounded-xl border border-line bg-panel p-6">
        <p class="break-all text-copy">{account.email}</p>
        <h2 class="text-xl font-semibold">Cambiar contraseña</h2>
        <form method="post" class="grid gap-4" onsubmit={changePassword}>
          <label class="field">Contraseña actual
            <input name="current" type="password" autocomplete="current-password" maxlength="72" bind:value={current} required />
          </label>
          <div class="field">
            <label for="new-password">Contraseña nueva</label>
            <input id="new-password" aria-describedby="new-password-help" name="new" type="password" autocomplete="new-password" minlength="12" maxlength="72" bind:value={newPassword} required />
            <small id="new-password-help">Usa al menos 12 caracteres.</small>
          </div>
          <button class="button" disabled={busy}>Guardar contraseña</button>
        </form>
      </section>
      <button class="button secondary" type="button" disabled={busy} onclick={logout}>Cerrar sesión</button>
    {:else if error}
      <button class="button secondary" onclick={load}>Reintentar</button>
    {:else}
      <p class="notice" role="status">Cargando cuenta…</p>
    {/if}
  </div>
</main>
