<script>
  import Language from '#lib/Language.svelte';
  import { t, link } from '#lib/i18n.js';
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
      await goto(link(user.admin ? '/admin/' : '/panel/'));
    } catch (failure) {
      error = failure.message;
    } finally {
      busy = false;
    }
  }
</script>

<svelte:head>
  <title>{signup ? t('Crea tu cuenta', 'Create your account') : t('Accede a tu cuenta', 'Sign in to your account')} · Santillan</title>
  <meta name="robots" content="noindex" />
</svelte:head>

<div class="relative isolate min-h-svh overflow-hidden">
<Landscape compact />
<header class="shell flex items-center justify-between gap-3 py-4 text-ink"><Brand />
    <Language /></header>

<main id="contenido" class="shell grid min-h-[72vh] items-center justify-items-start py-8">
  <section class="cascade w-full max-w-md rounded-xl border border-line bg-panel p-6 md:p-9">
    <h1 class="display text-5xl">{signup ? t('Crea tu cuenta', 'Create your account') : t('Accede a tu cuenta', 'Sign in to your account')}</h1>
    <p class="mt-3 text-copy">{signup ? t('Envía una solicitud y consulta cómo avanza.', 'Submit a request and follow its progress.') : t('Revisa tus solicitudes y las novedades de tu proyecto.', 'Review your requests and project updates.')}</p>
    <form method="post" onsubmit={submit} class="mt-6 grid gap-5">
      <label class="field">
        {t('Correo', 'Email')}
        <input type="email" name="email" autocomplete="username" maxlength="254" bind:value={email} required />
      </label>
      <div class="field">
        <label for="password">{t('Contraseña', 'Password')}</label>
        <input id="password" type="password" name="password" autocomplete={signup ? 'new-password' : 'current-password'} minlength={signup ? 12 : undefined} maxlength="72" bind:value={password} aria-describedby={signup ? 'password-help' : undefined} required />
        {#if signup}<small id="password-help">{t('Usa al menos 12 caracteres.', 'Use at least 12 characters.')}</small>{/if}
      </div>
      {#if signup}<p class="text-sm text-copy">{t('Consulta cómo usamos tus datos en la', 'Learn how we use your data in our')} <a class="rounded-sm font-semibold text-mint underline focus-visible:bg-tint" href={link('/privacidad/')}>{t('política de privacidad', 'privacy policy')}</a>.</p>{/if}
      {#if error}<p class="error" role="alert">{error}</p>{/if}
      <button class="button" disabled={busy}>{busy ? t('Un momento…', 'Please wait…') : signup ? t('Crear cuenta', 'Create account') : t('Entrar', 'Sign in')} <Arrow /></button>
    </form>
    <p class="mt-4 text-sm text-copy">
      {#if signup}{t('¿Ya tienes cuenta?', 'Already have an account?')} <a class="text-link px-1" href={link('/acceso/')}>{t('Acceder', 'Sign in')}</a>
      {:else}{t('¿Aún no tienes cuenta?', 'New here?')} <a class="text-link px-1" href={link('/registro/')}>{t('Crear cuenta', 'Create account')}</a>{/if}
    </p>
  </section>
</main>
</div>
