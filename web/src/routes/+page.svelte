<script>
  import Brand from '#lib/Brand.svelte';
  import Arrow from '#lib/Arrow.svelte';

  const projects = [
    { name: 'Nexode', kind: 'Infraestructura', benefit: 'Publicar y operar aplicaciones', description: 'Una plataforma de despliegue con una app móvil para seguir servicios y trabajar con agentes.', url: 'https://nexode.app/' },
    { name: 'Harkai', kind: 'Comunidad', benefit: 'Conocer lo que pasa cerca', description: 'Reportes vecinales en un mapa, con alertas por zona y confirmación de la comunidad.', url: 'https://harkai.lat/' },
    { name: 'Save the Date', kind: 'Eventos', benefit: 'Organizar una boda desde la invitación', description: 'Invitaciones digitales personalizadas con gestión de invitados y confirmación de asistencia.', url: 'https://save.thedate.now/' },
    { name: 'Mapora', kind: 'Datos geográficos', benefit: 'Incorporar búsquedas y mapas en una app', description: 'Una API para buscar direcciones, resolver enlaces de mapas y mostrar ubicaciones en tu producto.', url: 'https://mapora.dev/' }
  ];
</script>

<svelte:head>
  <title>Santillán — Diseño y desarrollo de software</title>
  <meta name="description" content="Diseñamos y desarrollamos apps, plataformas web y herramientas internas para equipos que están lanzando un producto o quieren simplificar su operación." />
  <meta property="og:title" content="Santillán — Diseño y desarrollo de software" />
  <meta property="og:description" content="Diseño y desarrollo de aplicaciones, plataformas web y herramientas internas." />
  <meta property="og:type" content="website" />
  <meta property="og:url" content="https://santillan.pro/" />
  <meta property="og:image" content="https://santillan.pro/ensamble-1120.webp" />
  <link rel="canonical" href="https://santillan.pro/" />
</svelte:head>

<header class="shell">
  <div class="flex min-h-20 items-center justify-between gap-3 border-b border-line">
    <Brand />
    <nav class="flex items-center gap-3 sm:gap-7" aria-label="Principal">
      <a class="hidden min-h-11 items-center rounded-sm px-1 text-sm text-copy hover:text-wine focus-visible:bg-tint sm:inline-flex" href="#servicios">Servicios</a>
      <a class="inline-flex min-h-11 items-center rounded-sm px-1 text-sm text-copy hover:text-wine focus-visible:bg-tint" href="#proyectos">Proyectos</a>
      <a class="inline-flex min-h-11 items-center rounded-lg border border-line px-3 text-sm font-semibold hover:bg-tint focus-visible:bg-tint sm:px-4" href="/acceso/">Acceder</a>
    </nav>
  </div>
</header>

<main id="contenido" class="shell">
  <section class="grid items-center gap-9 pt-10 pb-16 md:grid-cols-[1fr_1.04fr] md:gap-10 md:pt-12 md:pb-24 lg:gap-16" aria-labelledby="portada">
    <div class="grid content-center gap-6 lg:gap-7">
      <p class="eyebrow flex items-center gap-2"><span class="h-1 w-4 bg-wine" aria-hidden="true"></span> Desarrollo de software a medida</p>
      <h1 id="portada" class="display max-w-[13ch] text-[clamp(3.25rem,6.5vw,6.5rem)]">Hacemos software que tu equipo puede usar</h1>
      <p class="copy max-w-[41ch]">Diseñamos apps, plataformas web y herramientas internas para lanzar un producto o simplificar el trabajo de todos los días.</p>
      <div class="flex flex-wrap items-center gap-x-5 gap-y-3">
        <a class="button" href="/registro/">Cuéntanos tu proyecto <Arrow /></a>
        <a class="text-link px-1" href="#proyectos">Ver proyectos</a>
      </div>
    </div>
    <figure class="m-0">
      <img class="aspect-[1.1] w-full rounded-[14px] bg-[#22241d] object-cover object-center md:aspect-[.94] lg:aspect-[1.04]" src="/ensamble-640.webp" srcset="/ensamble-640.webp 640w, /ensamble-1120.webp 1120w" sizes="(min-width: 1280px) 560px, (min-width: 768px) 45vw, 92vw" width="1120" height="1400" alt="" fetchpriority="high" />
    </figure>
  </section>

  <section id="servicios" class="grid gap-8 border-t border-line pt-9 pb-16 md:grid-cols-[.8fr_1.2fr] md:gap-14 md:pb-24">
    <div class="grid content-start gap-3">
      <p class="eyebrow">Servicios</p>
      <h2 class="display max-w-[16ch] text-5xl lg:text-6xl">¿Qué necesitas construir?</h2>
    </div>
    <dl class="grid gap-4">
      <div class="grid gap-2 border-b border-line pb-4 sm:grid-cols-[.8fr_1.2fr] sm:gap-6">
        <dt class="text-lg font-semibold">Aplicaciones móviles</dt>
        <dd class="text-copy">Valida tu idea con una primera versión para iOS y Android.</dd>
      </div>
      <div class="grid gap-2 border-b border-line pb-4 sm:grid-cols-[.8fr_1.2fr] sm:gap-6">
        <dt class="text-lg font-semibold">Plataformas web</dt>
        <dd class="text-copy">Dale a tus clientes un espacio para contratar, gestionar o seguir lo que necesitan.</dd>
      </div>
      <div class="grid gap-2 border-b border-line pb-4 sm:grid-cols-[.8fr_1.2fr] sm:gap-6">
        <dt class="text-lg font-semibold">Herramientas internas</dt>
        <dd class="text-copy">Reúne en un solo flujo el trabajo que hoy pasa por planillas y mensajes.</dd>
      </div>
    </dl>
  </section>

  <section id="proyectos" class="grid gap-8 border-t border-line pt-9 pb-16 md:pb-24">
    <div class="grid gap-3">
      <p class="eyebrow">Proyectos seleccionados</p>
      <h2 class="display text-5xl lg:text-6xl">Software en uso</h2>
      <p class="copy">Productos desarrollados por Lucas Santillán.</p>
    </div>
    <div class="grid gap-4 md:grid-cols-2">
      {#each projects as project (project.name)}
        <article class="flex flex-col gap-3 rounded-xl border border-line bg-panel p-5 sm:p-7">
          <p class="eyebrow">{project.kind}</p>
          <h3 class="text-[1.65rem] leading-tight">{project.benefit}</h3>
          <p class="max-w-[45ch] text-copy">{project.description}</p>
          <a class="text-link mt-auto self-start" href={project.url} aria-label={'Explorar ' + project.name}>{project.name} <Arrow external /></a>
        </article>
      {/each}
    </div>
  </section>

  <section class="mb-12 grid items-center gap-6 rounded-[14px] bg-tint p-6 sm:p-10 md:mb-16 md:grid-cols-[1fr_auto] lg:p-12">
    <div class="grid gap-3">
      <h2 class="display text-5xl">Hablemos de tu proyecto</h2>
      <p class="copy">Cuéntanos qué quieres resolver y consulta su avance desde tu panel.</p>
    </div>
    <a class="button" href="/registro/">Crear una solicitud <Arrow /></a>
  </section>
</main>

<footer class="shell">
  <div class="flex flex-wrap items-center justify-between gap-x-6 gap-y-3 border-t border-line py-6">
    <Brand />
    <div class="flex flex-wrap gap-x-5 text-sm">
      <a class="text-link" href="https://lucas.santillan.pro/">Lucas Santillán <Arrow external /></a>
      <a class="text-link" href="/privacidad/">Privacidad</a>
    </div>
  </div>
</footer>
