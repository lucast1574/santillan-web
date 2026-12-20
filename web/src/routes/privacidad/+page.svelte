<script>
  import ContactEmail from '#lib/ContactEmail.svelte';
  import Seo from '#lib/Seo.svelte';
  import Brand from '#lib/Brand.svelte';
</script>

<Seo title="Privacidad y uso de datos | Santillan" description="Conoce qué datos usamos para responder cotizaciones, cómo vinculamos tu cuenta y cómo solicitar la eliminación de tu información." />
<header class="shell py-4"><Brand /></header>
<main id="contenido" class="shell py-12">
  <section class="cascade grid max-w-xl gap-6">
    <h1 class="display text-5xl">Privacidad</h1>
    <p class="copy">Si pides una cotización, guardamos tu nombre, correo, teléfono y mensaje para responderte y hacer seguimiento a tu consulta. Solo el equipo administrador tiene acceso desde el panel. Enviar el formulario no crea una cuenta. Una cookie de 24 horas permite vincular tu cotización si accedes al panel con el mismo correo desde este navegador.</p>
    <p class="copy">Usamos tu correo para identificar tu cuenta y los datos que escribes para revisar y dar seguimiento a tu solicitud. La cookie de sesión mantiene tu acceso al panel.</p>
    <p class="copy">Evita adjuntar contraseñas o información sensible en la descripción. Para consultar, corregir o pedir que se eliminen los datos de tu cuenta, escríbenos por correo.</p>
    <ContactEmail subject="Consulta de privacidad" />
  </section>
</main>
