<script>
  import ContactEmail from '#lib/ContactEmail.svelte';
  import Seo from '#lib/Seo.svelte';
  import { CheckCircle, ArrowLeft } from '@lucide/svelte';
  import Brand from '#lib/Brand.svelte';
  import Arrow from '#lib/Arrow.svelte';
  import Landscape from '#lib/Landscape.svelte';
  import { page } from '$app/state';
  import { browser } from '$app/environment';
  import { services } from '#lib/services.js';
  import { api } from '#lib/api';

  let serviceId = $derived(browser ? page.url.searchParams.get('servicio') : null);
  let service = $derived(services.find(item => item.id === serviceId));
  let prefix = $derived(service ? service.name + '\n\n' : '');
  let email = $state('');
  let signedIn = $state(false);
  let sending = $state(false);
  let sent = $state(false);
  let error = $state('');

  async function submit(event) {
    event.preventDefault();
    if (sending) return;
    sending = true;
    error = '';
    try {
      const data = Object.fromEntries(new FormData(event.currentTarget));
      const message = data.message.trim();
      if (!message) {
        error = 'Describe brevemente qué necesitas.';
        return;
      }
      data.message = prefix + message;
      const result = await api('leads', { method: 'POST', data });
      signedIn = result.signedIn;
      sent = true;
    } catch (failure) {
      error = failure.message;
    } finally {
      sending = false;
    }
  }
</script>

<Seo title="Cotiza software, cloud y soporte empresarial | Santillan" description="Solicita una cotización para tu app, plataforma web, servidor o equipos de oficina. Describe lo que necesitas sin crear una cuenta." />
<div class="relative isolate min-h-svh overflow-hidden">
  <Landscape />
  <div class="absolute inset-0 -z-1 bg-paper/45" aria-hidden="true"></div>
  <header class="shell flex items-center justify-between gap-4 py-5">
    <Brand />
    <a class="inline-flex min-h-11 items-center gap-2 hover:underline" href="/"><ArrowLeft size={18} /> Inicio</a>
  </header>
  <main id="contenido" class="shell grid items-center gap-8 py-8 md:grid-cols-[.85fr_1.15fr] md:gap-12 md:py-16">
    <div class="cascade grid gap-5">
      <p class="eyebrow">Cotización sin registro</p>
      <h1 class="display text-5xl lg:text-7xl">{service ? service.name : 'Cuéntanos qué necesitas'}</h1>
      <p class="max-w-sm text-lg text-white">Revisaremos tu consulta y te contactaremos por correo o teléfono para definir el alcance y preparar una propuesta.</p>
      <ContactEmail subject={service?.title ?? 'Solicitud de cotización'} />
    </div>
    {#if sent}
      <section class="reveal grid justify-items-start gap-5 rounded-2xl bg-panel p-7" role="status">
        <CheckCircle class="text-mint" size={36} />
        <h2 class="text-3xl">Recibimos tu mensaje</h2>
        <p class="copy">Gracias por escribirnos. Ya tenemos tus datos para responderte.</p>
        {#if signedIn}
          <a class="button" href="/panel/">Ver mi cotización <Arrow /></a>
        {:else}
          <p class="text-copy">¿Quieres ver la propuesta y seguir el avance? Crea una cuenta o inicia sesión con <strong class="wrap-anywhere">{email}</strong> en este navegador durante las próximas 24 horas.</p>
          <div class="flex flex-wrap items-center gap-4">
            <a class="button" href="/registro/">Crear cuenta <Arrow /></a>
            <a class="text-link" href="/acceso/">Ya tengo cuenta</a>
          </div>
        {/if}
        <a class="text-link" href="/">Volver al inicio</a>
      </section>
    {:else}
      <form method="post" class="grid gap-5 rounded-2xl border border-line bg-panel p-5 sm:p-8" onsubmit={submit}>
        <label class="field">Nombre<input name="name" autocomplete="name" maxlength="100" required /></label>
        <label class="field">Correo electrónico<input name="email" bind:value={email} type="email" autocomplete="email" maxlength="254" required /></label>
        <label class="field">Teléfono<input name="phone" type="tel" autocomplete="tel" placeholder="+51 999 999 999" maxlength="32" required /></label>
        <label class="field">¿En qué podemos ayudarte?
          <textarea name="message" rows="4" maxlength={3000 - prefix.length} placeholder={service?.prompt ?? 'Cuéntanos qué necesitas y qué problema quieres resolver.'} required></textarea>
        </label>
        <p class="text-sm text-copy">Usaremos estos datos para responder a tu consulta. <a class="text-mint underline" href="/privacidad/" target="_blank" rel="noopener">Privacidad</a></p>
        {#if error}<p class="error" role="alert">{error}</p>{/if}
        <button class="button" disabled={sending}>{sending ? 'Enviando…' : 'Enviar mensaje'} <Arrow /></button>
      </form>
    {/if}
  </main>
</div>
