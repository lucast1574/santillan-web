<script>
  import Language from '#lib/Language.svelte';
  import { t, link } from '#lib/i18n.js';
  import { origin, company } from '#lib/seo.js';
  import Seo from '#lib/Seo.svelte';
  import { ArrowLeft, ArrowRight } from '@lucide/svelte';
  import Arrow from '#lib/Arrow.svelte';
  import Brand from '#lib/Brand.svelte';
  import Landscape from '#lib/Landscape.svelte';

  let { data } = $props();
  let { project, detail, next } = $derived(data);
  let headline = $derived(project.name + ' · ' + detail.title);
</script>

<Seo title={headline + ' | Santillan'} description={detail.what}
  image={project.image} alt={detail.alt ?? t('Vista de ', 'Preview of ') + project.name}
  entity={{ '@type': 'Article', name: project.name, headline,
    author: company, image: origin + project.image, description: detail.what, keywords: detail.tech }} />

{#key project.slug}
<main id="contenido">
  <div class="relative isolate overflow-hidden">
    <Landscape />
    <div class="absolute inset-0 -z-1 bg-paper/50 md:hidden" aria-hidden="true"></div>
    <header class="shell flex flex-wrap items-center justify-between gap-3 py-5">
      <Brand />
    <Language />
      <a class="inline-flex min-h-11 items-center gap-2 hover:underline" href={link('/#proyectos')}><ArrowLeft size={18} /> {t('Proyectos', 'Projects')}</a>
    </header>
    <div class="shell grid items-center gap-8 pt-10 pb-12 md:grid-cols-[.93fr_1.07fr] md:py-20 lg:gap-14">
      <div class="cascade grid justify-items-start gap-5">
        <p class="eyebrow">{project.kind}</p>
        <h1 class="display text-[clamp(2.5rem,5.3vw,4.75rem)]">{project.name}</h1>
        <p class="max-w-[35ch] text-xl leading-snug text-white sm:text-2xl">{project.description}</p>
        <a class="button mt-2" href={detail.url} target="_blank" rel="noopener noreferrer">
          {detail.linkLabel ?? t('Visitar sitio', 'Visit website')} <Arrow external />
        </a>
      </div>
      <picture class="grid min-w-0 place-items-center">
        {#if project.mobileImage}
          <source media="(width < 48rem)" srcset={project.mobileImage} />
        {/if}
        <img fetchpriority="high" class="cover max-h-[460px] w-auto max-w-full rounded-xl"
          src={project.image} alt={detail.alt ?? t('Vista de ', 'Preview of ') + project.name} />
      </picture>
    </div>
  </div>
  <div class="shell grid gap-10 py-10 md:grid-cols-[1.2fr_1fr] md:gap-20 md:py-16">
    <div class="grid content-start gap-8">
      <section class="scroll-in">
        <h2>{t('Qué hicimos', 'What we built')}</h2>
        <p class="copy">{detail.what}</p>
      </section>
      <section class="scroll-in">
        <h2>{t('Cómo lo hicimos', 'How we built it')}</h2>
        <p class="copy">{detail.how}</p>
        <p class="mt-5 text-sm leading-7 font-medium text-mint">{detail.tech.join(' · ')}</p>
      </section>
    </div>
    <section class="scroll-in">
      <h2>{t('Funciones principales', 'Key features')}</h2>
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
  <nav aria-label={t('Más proyectos', 'More projects')} class="shell flex flex-wrap items-center justify-between gap-8 pb-16">
    <a class="button" href={link('/cotizar/')}>{t('Pedir cotización', 'Request a quote')} <Arrow /></a>
    <a class="group grid gap-2 hover:text-mint" href={link('/proyectos/' + next.slug + '/')}>
      <span class="text-sm text-muted">{t('Siguiente proyecto', 'Next project')}</span>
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
