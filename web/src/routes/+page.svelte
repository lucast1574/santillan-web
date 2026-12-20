<script>
  import Brand from '#lib/Brand.svelte';
  import Arrow from '#lib/Arrow.svelte';

  import Services from '#lib/Services.svelte';
  import { Plus } from '@lucide/svelte';
  import Welcome from '#lib/Welcome.svelte';
  import Founder from '#lib/Founder.svelte';
  import Desktop from '#lib/Desktop.svelte';
  import Showcase from '#lib/Showcase.svelte';

  const steps = [
    ['Cuéntanos tu idea', 'Describe el problema, quién lo tiene y cómo lo resuelves hoy. Puedes empezar sin cuenta.'],
    ['Revisa la propuesta', 'Definimos qué incluye la primera versión, el precio y los plazos. Con una cuenta podrás consultar la cotización en tu panel.'],
    ['Sigue el desarrollo', 'Cuando empecemos, revisa las etapas y las actualizaciones del proyecto hasta la entrega.']
  ];
  const questions = [
    ['¿Qué necesito para pedir una propuesta?', 'Cuéntanos quién usará el producto, qué tarea necesita resolver y cómo la hace hoy. Si ya tienes diseños o referencias, puedes incluir enlaces en la solicitud.'],
    ['¿Pueden conectar las herramientas que ya uso?', 'Sí. Indica qué sistemas usas y qué datos deberían compartir. Con eso podemos revisar qué integraciones permiten sus APIs.'],
    ['¿Necesito una cuenta para cotizar?', 'No. Envíanos tu nombre, correo, teléfono y una breve descripción del proyecto. Te contactaremos para revisar tu idea.'],
    ['¿Dónde veo el avance de un proyecto con cuenta?', 'Entra a tu cuenta y abre Mis proyectos. Al elegir una solicitud verás su estado, la última actualización del equipo y tu mensaje original.']
  ];
</script>

<svelte:head>
  <title>Santillan — Diseño y desarrollo de software</title>
  <meta name="description" content="Diseñamos y desarrollamos apps, plataformas web y herramientas internas para equipos que están lanzando un producto o quieren simplificar su operación." />
  <meta property="og:title" content="Santillan — Diseño y desarrollo de software" />
  <meta property="og:description" content="Diseño y desarrollo de aplicaciones, plataformas web y herramientas internas." />
  <meta property="og:type" content="website" />
  <meta property="og:url" content="https://santillan.pro/" />
  <meta property="og:image" content="https://santillan.pro/aurora.webp" />
  <link rel="canonical" href="https://santillan.pro/" />
</svelte:head>

<Welcome />
<main id="contenido">
  <Desktop />
  <Showcase />
  <div class="shell pt-16 md:pt-24">
  <section id="servicios" class="mb-16 md:mb-24">
    <Services />
  </section>

  <section class="mb-16 grid gap-8 md:mb-24">
    <h2 class="display text-4xl lg:text-5xl">De la idea a la entrega</h2>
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
    <h2 class="display text-4xl lg:text-5xl">Detrás de Santillan</h2>
    <Founder />
  </section>

  <section class="mb-16 grid items-start gap-6 md:mb-24 md:grid-cols-[.8fr_1.2fr] md:gap-14">
    <h2 class="display text-4xl lg:text-5xl">Antes de empezar</h2>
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
      <h2 class="display text-5xl">Hablemos de tu proyecto</h2>
      <p class="copy">Cuéntanos qué quieres resolver y consulta su avance desde tu panel.</p>
    </div>
    <a class="button" href="/cotizar/">Pedir cotización <Arrow /></a>
  </section>
  </div>
</main>

<footer class="shell">
  <div class="flex flex-wrap items-center justify-between gap-x-6 gap-y-3 border-t border-line py-6">
    <Brand />
    <div class="flex flex-wrap gap-x-5 text-sm">
      <a class="text-link" href="https://lucas.santillan.pro/">Lucas Santillan <Arrow external /></a>
      <a class="text-link" href="/privacidad/">Privacidad</a>
    </div>
  </div>
</footer>
