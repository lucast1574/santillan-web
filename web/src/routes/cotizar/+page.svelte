<script>
  import Language from '#lib/Language.svelte';
  import { t, link, english } from '#lib/i18n.js';
  import ContactEmail from '#lib/ContactEmail.svelte';
  import Seo from '#lib/Seo.svelte';
  import { CheckCircle, ArrowLeft } from '@lucide/svelte';
  import Brand from '#lib/Brand.svelte';
  import Arrow from '#lib/Arrow.svelte';
  import Landscape from '#lib/Landscape.svelte';
  import { page } from '$app/state';
  import { browser } from '$app/environment';
  import { servicesFor } from '#lib/services.js';
  const services = servicesFor(english());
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
        error = t('Describe brevemente qué necesitas.', 'Briefly describe what you need.');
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

<Seo title={t('Cotiza software, cloud y soporte empresarial | Santillan', 'Request a software, cloud or IT support quote | Santillan')} description={t('Solicita una cotización para tu app, plataforma web, servidor o equipos de oficina. Describe lo que necesitas sin crear una cuenta.', 'Request a quote for an app, web platform, server or office computers. Tell us what you need without creating an account.')} />
<div class="relative isolate min-h-svh overflow-hidden">
  <Landscape />
  <div class="absolute inset-0 -z-1 bg-paper/45" aria-hidden="true"></div>
  <header class="shell flex flex-wrap items-center justify-between gap-3 py-5">
    <Brand />
    <Language />
    <a class="inline-flex min-h-11 items-center gap-2 hover:underline" href={link('/')}><ArrowLeft size={18} /> {t('Inicio', 'Home')}</a>
  </header>
  <main id="contenido" class="shell grid items-center gap-8 py-8 md:grid-cols-[.85fr_1.15fr] md:gap-12 md:py-16">
    <div class="cascade grid gap-5">
      <p class="eyebrow">{t('Cotización sin registro', 'No account required')}</p>
      <h1 class="display text-5xl lg:text-7xl">{service ? service.name : t('Cuéntanos qué necesitas', 'Tell us what you need')}</h1>
      <p class="max-w-sm text-lg text-white">{t('Revisaremos tu consulta y te contactaremos por correo o teléfono para definir el alcance y preparar una propuesta.', 'We’ll review your request and contact you by email or phone to agree on the scope and prepare a proposal.')}</p>
      <ContactEmail subject={service?.title ?? t('Solicitud de cotización', 'Quote request')} />
    </div>
    {#if sent}
      <section class="reveal grid justify-items-start gap-5 rounded-2xl bg-panel p-7" role="status">
        <CheckCircle class="text-mint" size={36} />
        <h2 class="text-3xl">{t('Recibimos tu mensaje', 'We received your message')}</h2>
        <p class="copy">{t('Gracias por escribirnos. Ya tenemos tus datos para responderte.', 'Thanks for getting in touch. We have your contact details and will follow up.')}</p>
        {#if signedIn}
          <a class="button" href={link('/panel/')}>{t('Ver mi cotización', 'View my quote')} <Arrow /></a>
        {:else}
          <p class="text-copy">{t('¿Quieres ver la propuesta y seguir el avance? Crea una cuenta o inicia sesión con', 'Want to see the proposal and track progress? Create an account or sign in with')} <strong class="wrap-anywhere">{email}</strong> {t('en este navegador durante las próximas 24 horas.', 'in this browser within the next 24 hours.')}</p>
          <div class="flex flex-wrap items-center gap-4">
            <a class="button" href={link('/registro/')}>{t('Crear cuenta', 'Create account')} <Arrow /></a>
            <a class="text-link" href={link('/acceso/')}>{t('Ya tengo cuenta', 'I have an account')}</a>
          </div>
        {/if}
        <a class="text-link" href={link('/')}>{t('Volver al inicio', 'Back to home')}</a>
      </section>
    {:else}
      <form method="post" class="grid gap-5 rounded-2xl border border-line bg-panel p-5 sm:p-8" onsubmit={submit}>
        <label class="field">{t('Nombre', 'Name')}<input name="name" autocomplete="name" maxlength="100" required /></label>
        <label class="field">{t('Correo electrónico', 'Email address')}<input name="email" bind:value={email} type="email" autocomplete="email" maxlength="254" required /></label>
        <label class="field">{t('Teléfono', 'Phone')}<input name="phone" type="tel" autocomplete="tel" placeholder="+51 999 999 999" maxlength="32" required /></label>
        <label class="field">{t('¿En qué podemos ayudarte?', 'How can we help?')}
          <textarea name="message" rows="4" maxlength={3000 - prefix.length} placeholder={service?.prompt ?? t('Cuéntanos qué necesitas y qué problema quieres resolver.', 'Tell us what you need and what problem you want to solve.')} required></textarea>
        </label>
        <p class="text-sm text-copy">{t('Usaremos estos datos para responder a tu consulta.', 'We’ll use these details to respond to your inquiry.')} <a class="text-mint underline" href={link('/privacidad/')} target="_blank" rel="noopener">{t('Privacidad', 'Privacy')}</a></p>
        {#if error}<p class="error" role="alert">{error}</p>{/if}
        <button class="button" disabled={sending}>{sending ? t('Enviando…', 'Sending…') : t('Enviar mensaje', 'Send message')} <Arrow /></button>
      </form>
    {/if}
  </main>
</div>
