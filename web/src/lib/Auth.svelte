<script>
  import { goto } from '$app/navigation';
  import { api } from '#lib/api';
  import Landscape from './Landscape.svelte';
  import Brand from '#lib/Brand.svelte';
  import Arrow from '#lib/Arrow.svelte';

  let { signup = false } = $props();
  let email = $state('');
  let password = $state('');
  let busy = $state(false);
  let error = $state('');

  async function submit(event) {
    event.preventDefault();
    busy = true;
    error = '';
    try {
      const user = await api(signup ? 'signup' : 'login', {
        method: 'POST', data: { email, password }
      });
      await goto(user.admin ? '/admin/' : '/panel/');
    } catch (failure) {
      error = failure.message;
    } finally {
      busy = false;
    }
  }
</script>

<svelte:head>
  <title>{signup ? 'Crea tu cuenta' : 'Accede a tu cuenta'} · Santillan</title>
  <meta name="robots" content="noindex" />
</svelte:head>

<div class="relative isolate min-h-svh overflow-hidden">
<Landscape compact />
<header class="shell py-4 text-ink"><Brand /></header>

<main id="contenido" class="shell grid min-h-[72vh] items-center justify-items-start py-8">
  <section class="cascade w-full max-w-md rounded-xl border border-line bg-panel p-6 md:p-9">
    <h1 class="display text-5xl">{signup ? 'Crea tu cuenta' : 'Accede a tu cuenta'}</h1>
    <p class="mt-3 text-copy">{signup ? 'Envía una solicitud y consulta cómo avanza.' : 'Revisa tus solicitudes y las novedades de tu proyecto.'}</p>
    <form method="post" onsubmit={submit} class="mt-6 grid gap-5">
      <label class="field">
        Correo
        <input type="email" name="email" autocomplete="username" maxlength="254" bind:value={email} required />
      </label>
      <div class="field">
        <label for="password">Contraseña</label>
        <input id="password" type="password" name="password" autocomplete={signup ? 'new-password' : 'current-password'} minlength={signup ? 12 : undefined} maxlength="72" bind:value={password} aria-describedby={signup ? 'password-help' : undefined} required />
        {#if signup}<small id="password-help">Usa al menos 12 caracteres.</small>{/if}
      </div>
      {#if signup}<p class="text-sm text-copy">Consulta cómo usamos tus datos en la <a class="rounded-sm font-semibold text-mint underline focus-visible:bg-tint" href="/privacidad/">política de privacidad</a>.</p>{/if}
      {#if error}<p class="error" role="alert">{error}</p>{/if}
      <button class="button" disabled={busy}>{busy ? 'Un momento…' : signup ? 'Crear cuenta' : 'Entrar'} <Arrow /></button>
    </form>
    <p class="mt-4 text-sm text-copy">
      {#if signup}¿Ya tienes cuenta? <a class="text-link px-1" href="/acceso/">Acceder</a>
      {:else}¿Aún no tienes cuenta? <a class="text-link px-1" href="/registro/">Crear cuenta</a>{/if}
    </p>
  </section>
</main>
</div>
