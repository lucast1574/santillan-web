<script>
  import { ArrowLeft, ArrowRight } from '@lucide/svelte';
  import Arrow from '#lib/Arrow.svelte';
  import Brand from '#lib/Brand.svelte';
  import Landscape from '#lib/Landscape.svelte';

  let { data } = $props();
  let { project, detail, next } = $derived(data);
  let canonical = $derived('https://santillan.pro/proyectos/' + project.slug + '/');
</script>

<svelte:head>
  <title>{project.name} — Proyectos de Santillan</title>
  <meta name="description" content={detail.what} />
  <link rel="canonical" href={canonical} />
  <meta property="og:title" content={project.name + ' — Santillan'} />
  <meta property="og:description" content={detail.what} />
  <meta property="og:type" content="article" />
  <meta property="og:url" content={canonical} />
  <meta property="og:image" content={'https://santillan.pro' + project.image} />
</svelte:head>

{#key project.slug}
<main id="contenido">
  <div class="relative isolate overflow-hidden">
    <Landscape />
    <div class="absolute inset-0 -z-1 bg-paper/50 md:hidden" aria-hidden="true"></div>
    <header class="shell flex items-center justify-between gap-4 py-5">
      <Brand />
      <a class="inline-flex min-h-11 items-center gap-2 hover:underline" href="/#proyectos"><ArrowLeft size={18} /> Proyectos</a>
    </header>
    <div class="shell grid items-center gap-8 pt-10 pb-12 md:grid-cols-[.93fr_1.07fr] md:py-20 lg:gap-14">
      <div class="cascade grid justify-items-start gap-5">
        <p class="eyebrow">{project.kind}</p>
        <h1 class="display text-[clamp(2.5rem,5.3vw,4.75rem)]">{project.name}</h1>
        <p class="max-w-[35ch] text-xl leading-snug text-white sm:text-2xl">{project.description}</p>
        <a class="button mt-2" href={detail.url} target="_blank" rel="noopener noreferrer">
          {detail.linkLabel ?? 'Visitar sitio'} <Arrow external />
        </a>
      </div>
      <img class="cover max-h-[460px] w-auto max-w-full justify-self-center rounded-xl" src={project.image} alt={detail.alt ?? 'Vista de ' + project.name} />
    </div>
  </div>
  <div class="shell grid gap-10 py-10 md:grid-cols-[1.2fr_1fr] md:gap-20 md:py-16">
    <div class="grid content-start gap-8">
      <section class="scroll-in">
        <h2>Qué hicimos</h2>
        <p class="copy">{detail.what}</p>
      </section>
      <section class="scroll-in">
        <h2>Cómo lo hicimos</h2>
        <p class="copy">{detail.how}</p>
        <p class="mt-5 text-sm leading-7 font-medium text-mint">{detail.tech.join(' · ')}</p>
      </section>
    </div>
    <section class="scroll-in">
      <h2>Funciones principales</h2>
      <ul class="cascade">
        {#each detail.features as feature, i}
          <li class="copy flex items-baseline gap-5 border-b border-line py-5">
            <span class="font-mono text-sm text-mint" aria-hidden="true">0{i + 1}</span>
            {feature}
          </li>
        {/each}
      </ul>
    </section>
  </div>
  <nav aria-label="Más proyectos" class="shell flex flex-wrap items-center justify-between gap-8 pb-16">
    <a class="button" href="/registro/">Cuéntanos tu proyecto <Arrow /></a>
    <a class="group grid gap-2 hover:text-mint" href={'/proyectos/' + next.slug + '/'}>
      <span class="text-sm text-muted">Siguiente proyecto</span>
      <span class="flex items-center gap-4 text-2xl">{next.name} <ArrowRight class="motion-safe:transition-transform motion-safe:group-hover:translate-x-1" /></span>
    </a>
  </nav>
</main>
{/key}

<style>
  @media (prefers-reduced-motion: no-preference) {
    .cover { animation: unfold .8s cubic-bezier(.18,.78,.22,1); transition: scale .4s; }
    .cover:hover { scale:1.035; }
    @keyframes unfold { from { opacity:0; transform:perspective(900px) rotateY(-15deg) translateY(30px) scale(.88); } }
  }
  h2 { margin-bottom: 16px; font-size: 1.625rem; line-height: 1.15; font-weight: 500; }
</style>
