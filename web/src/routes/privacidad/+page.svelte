<script>
  import Language from '#lib/Language.svelte';
  import { t } from '#lib/i18n.js';
  import ContactEmail from '#lib/ContactEmail.svelte';
  import Seo from '#lib/Seo.svelte';
  import Brand from '#lib/Brand.svelte';
</script>

<Seo title={t('Privacidad y uso de datos | Santillan', 'Privacy and data use | Santillan')} description={t('Conoce qué datos usamos para responder cotizaciones, cómo vinculamos tu cuenta y cómo solicitar la eliminación de tu información.', 'Learn what data we use to respond to quote requests, how we link your account and how to request deletion of your information.')} />
<header class="shell flex items-center justify-between gap-3 py-4"><Brand />
    <Language /></header>
<main id="contenido" class="shell py-12">
  <section class="cascade grid max-w-xl gap-6">
    <h1 class="display text-5xl">{t('Privacidad', 'Privacy')}</h1>
    <p class="copy">{t('Si pides una cotización, guardamos tu nombre, correo, teléfono y mensaje para responderte y hacer seguimiento a tu consulta. Solo el equipo administrador tiene acceso desde el panel. Enviar el formulario no crea una cuenta. Una cookie de 24 horas permite vincular tu cotización si accedes al panel con el mismo correo desde este navegador.', 'When you request a quote, we store your name, email, phone number and message so we can respond and follow up. Only administrators have access through the dashboard. Submitting the form does not create an account. A 24-hour cookie lets us link your quote when you sign in with the same email in this browser.')}</p>
    <p class="copy">{t('Usamos tu correo para identificar tu cuenta y los datos que escribes para revisar y dar seguimiento a tu solicitud. La cookie de sesión mantiene tu acceso al panel.', 'We use your email to identify your account and the information you provide to review and follow up on your request. A session cookie keeps you signed in to your dashboard.')}</p>
    <p class="copy">{t('Evita adjuntar contraseñas o información sensible en la descripción. Para consultar, corregir o pedir que se eliminen los datos de tu cuenta, escríbenos por correo.', 'Please leave passwords and sensitive information out of your description. To access, correct or request deletion of your account data, email us.')}</p>
    <ContactEmail subject={t('Consulta de privacidad', 'Privacy inquiry')} />
  </section>
</main>
