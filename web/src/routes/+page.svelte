<script>
  import { t, link, english } from '#lib/i18n.js';
  import ContactEmail from '#lib/ContactEmail.svelte';
  import Seo from '#lib/Seo.svelte';
  import { company } from '#lib/seo.js';
  import { servicesFor } from '#lib/services.js';
  import Brand from '#lib/Brand.svelte';
  import Arrow from '#lib/Arrow.svelte';

  import Services from '#lib/Services.svelte';
  import { Plus } from '@lucide/svelte';
  import Welcome from '#lib/Welcome.svelte';
  import Founder from '#lib/Founder.svelte';
  import Desktop from '#lib/Desktop.svelte';
  import Showcase from '#lib/Showcase.svelte';

  const services = servicesFor(english());
  const steps = english() ? [
    ['Tell us what you need', 'Describe the problem, who it affects and how you handle it today. You can start without an account.'],
    ['Review the proposal', 'We outline the work, price and timeline. With an account, you can review the quote in your dashboard.'],
    ['Track progress', 'Once work starts, follow milestones and project updates through delivery.']
  ] : [
    [t('Cuéntanos qué necesitas', 'Tell us what you need'), 'Describe el problema, quién lo tiene y cómo lo resuelves hoy. Puedes empezar sin cuenta.'],
    ['Revisa la propuesta', 'Definimos el alcance del trabajo, el precio y los plazos. Con una cuenta podrás consultar la cotización en tu panel.'],
    ['Sigue el avance', 'Cuando empecemos, revisa las etapas y las actualizaciones del proyecto hasta la entrega.']
  ];
  const questions = english() ? [
    ['How do I request a quote for business PC support?', 'Tell us how many desktops and laptops you have, which systems they run and which teams need support. We can then suggest a maintenance or replacement plan in stages.'],
    ['Can you work with my current server?', 'Yes. Tell us what it hosts and what you want to fix or change. We can review the setup, deployment or a move to the cloud. Leave out passwords and access keys.'],
    ['What do you need to prepare a proposal?', 'Describe the project, server or equipment and the problem you want to solve. You can include links to designs or examples.'],
    ['Can you connect the tools I already use?', 'Yes. Tell us which systems you use and what data they need to share. We can check which integrations their APIs support.'],
    ['Do I need an account to request a quote?', 'No. Send your name, email, phone number and a short description of what you need. We will contact you to discuss it.'],
    ['Where do I check the progress of my project?', 'Sign in and open My projects. Select a request to see its status, the latest team update and your original message.']
  ] : [
    ['¿Cómo cotizo el soporte para las PCs de mi empresa?', 'Indica cuántas computadoras y laptops usan, qué sistemas tienen y qué áreas necesitan atención. Con esos datos podemos proponer un plan de mantenimiento o renovación por etapas.'],
    ['¿Pueden trabajar con mi servidor actual?', 'Sí. Cuéntanos qué tienes alojado y qué falla o quieres cambiar. Podemos revisar la configuración, el despliegue o una migración a la nube. No incluyas contraseñas ni claves de acceso.'],
    ['¿Qué necesito para pedir una propuesta?', 'Describe el proyecto, servidor o equipo y qué necesitas resolver. Si tienes diseños o referencias, puedes incluir enlaces en la solicitud.'],
    ['¿Pueden conectar las herramientas que ya uso?', 'Sí. Indica qué sistemas usas y qué datos deberían compartir. Con eso podemos revisar qué integraciones permiten sus APIs.'],
    ['¿Necesito una cuenta para cotizar?', 'No. Envíanos tu nombre, correo, teléfono y una breve descripción de lo que necesitas. Te contactaremos para revisar tu idea.'],
    ['¿Dónde veo el avance de un proyecto con cuenta?', 'Entra a tu cuenta y abre Mis proyectos. Al elegir una solicitud verás su estado, la última actualización del equipo y tu mensaje original.']
  ];
</script>

<Seo title={t('Desarrollo de software a medida en Perú | Santillan', 'Custom software development in Peru | Santillan')}
  description={t('Creamos aplicaciones móviles y plataformas web en Lima, Perú. Gestionamos servidores Linux, AWS y Google Cloud y damos soporte a PCs empresariales.', 'We build mobile apps and web platforms in Lima, Peru. We manage Linux servers, AWS and Google Cloud and provide IT support for businesses.')}
  entity={company} />

<Welcome />
<main id="contenido">
  <Desktop />
  <Showcase />
  <div class="shell pt-16 md:pt-24">
  <section id="servicios" class="mb-16 md:mb-24">
    <Services />
  </section>

  <section class="mb-16 grid gap-8 md:mb-24">
    <h2 class="display text-4xl lg:text-5xl">{t('De la idea a la entrega', 'From idea to delivery')}</h2>
    <ol class="grid gap-6 md:grid-cols-3">
      {#each steps as [title, text], index}
        <li class="scroll-in grid content-start gap-3 border-t border-line pt-5">
          <span class="font-mono text-mint">0{index+1}</span>
          <h3 class="text-2xl">{title}</h3>
          <p class="leading-relaxed text-copy">{text}</p>
        </li>
      {/each}
    </ol>
  </section>

  <section class="mb-16 grid items-start gap-8 md:mb-24 md:grid-cols-[.8fr_1.2fr]">
    <h2 class="display text-4xl lg:text-5xl">{t('Detrás de Santillan', 'Behind Santillan')}</h2>
    <Founder />
  </section>

  <section class="mb-16 grid items-start gap-6 md:mb-24 md:grid-cols-[.8fr_1.2fr] md:gap-14">
    <h2 class="display text-4xl lg:text-5xl">{t('Antes de empezar', 'Before we start')}</h2>
    <div class="grid gap-4">
      {#each questions as [question, answer]}
        <details class="group border-b border-line pb-3">
          <summary class="flex min-h-12 cursor-pointer list-none items-center justify-between gap-5 font-medium hover:text-mint sm:text-lg">
            {question}
            <Plus size={20} class="shrink-0 text-mint motion-safe:transition-transform group-open:rotate-45" />
          </summary>
          <p class="reveal py-3 leading-relaxed text-copy">{answer}</p>
        </details>
      {/each}
    </div>
  </section>

  <section class="scroll-in mb-12 grid items-center gap-6 rounded-[14px] bg-tint p-6 sm:p-10 md:mb-16 md:grid-cols-[1fr_auto] lg:p-12">
    <div class="grid gap-3">
      <h2 class="display text-5xl">{t('Hablemos de lo que necesitas', 'Let’s discuss your project')}</h2>
      <p class="copy">{t('Cuéntanos qué quieres resolver y consulta su avance desde tu panel.', 'Tell us what you need and follow the progress in your dashboard.')}</p>
    </div>
    <a class="button" href={link('/cotizar/')}>{t('Pedir cotización', 'Request a quote')} <Arrow /></a>
  </section>
  </div>
</main>

<footer class="shell">
  <nav aria-label={t('Servicios de Santillan', 'Santillan services')} class="mb-8 grid gap-5">
    <h2 class="text-xl font-medium">{t('Servicios para empresas', 'Services for businesses')}</h2>
    <div class="grid grid-cols-2 gap-x-6 gap-y-4 text-sm text-copy md:grid-cols-4">
      {#each services as service}
        <a class="hover:text-mint focus-visible:text-mint" href={link('/servicios/' + service.slug + '/')}>{service.title}</a>
      {/each}
    </div>
  </nav>
  <div class="flex flex-wrap items-center justify-between gap-x-6 gap-y-3 border-t border-line py-6">
    <Brand />
    <div class="flex flex-wrap gap-x-5 text-sm">
      <ContactEmail />
      <a class="text-link" href={t('https://lucas.santillan.pro/', 'https://lucas.santillan.pro/en')}>Lucas Santillan <Arrow external /></a>
      <a class="text-link" href={link('/privacidad/')}>{t('Privacidad', 'Privacy')}</a>
    </div>
  </div>
</footer>
