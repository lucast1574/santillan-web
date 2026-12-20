<script>
  import Brand from '#lib/Brand.svelte';
  import Arrow from '#lib/Arrow.svelte';

  import Desktop from '#lib/Desktop.svelte';
  import Showcase from '#lib/Showcase.svelte';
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

<main id="contenido">
  <Desktop />
  <Showcase />
  <div class="shell pt-16 md:pt-24">
  <section id="servicios" class="grid gap-8 pb-16 md:grid-cols-[.8fr_1.2fr] md:gap-14 md:pb-24">
    <div class="scroll-in grid content-start gap-3">
      <p class="eyebrow">Servicios</p>
      <h2 class="display max-w-[16ch] text-5xl lg:text-6xl">¿Qué necesitas construir?</h2>
    </div>
    <dl class="grid gap-4">
      <div class="scroll-in grid gap-2 border-b border-line pb-4 sm:grid-cols-[.8fr_1.2fr] sm:gap-6">
        <dt class="text-lg font-semibold">Aplicaciones móviles</dt>
        <dd class="text-copy">Valida tu idea con una primera versión para iOS y Android.</dd>
      </div>
      <div class="scroll-in grid gap-2 border-b border-line pb-4 sm:grid-cols-[.8fr_1.2fr] sm:gap-6">
        <dt class="text-lg font-semibold">Plataformas web</dt>
        <dd class="text-copy">Dale a tus clientes un espacio para contratar, gestionar o seguir lo que necesitan.</dd>
      </div>
      <div class="scroll-in grid gap-2 border-b border-line pb-4 sm:grid-cols-[.8fr_1.2fr] sm:gap-6">
        <dt class="text-lg font-semibold">Herramientas internas</dt>
        <dd class="text-copy">Reúne en un solo flujo el trabajo que hoy pasa por planillas y mensajes.</dd>
      </div>
    </dl>
  </section>

  <section class="scroll-in mb-12 grid items-center gap-6 rounded-[14px] bg-tint p-6 sm:p-10 md:mb-16 md:grid-cols-[1fr_auto] lg:p-12">
    <div class="grid gap-3">
      <h2 class="display text-5xl">Hablemos de tu proyecto</h2>
      <p class="copy">Cuéntanos qué quieres resolver y consulta su avance desde tu panel.</p>
    </div>
    <a class="button" href="/registro/">Crear una solicitud <Arrow /></a>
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
