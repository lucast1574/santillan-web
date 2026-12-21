<script>
  import Language from '#lib/Language.svelte';
  import { t, link } from '#lib/i18n.js';
  import ContactEmail from '#lib/ContactEmail.svelte';
  import { ArrowLeft } from '@lucide/svelte';
  import Seo from '#lib/Seo.svelte';
  import { company } from '#lib/seo.js';
  import Brand from '#lib/Brand.svelte';
  import Arrow from '#lib/Arrow.svelte';
  import ServiceScene from '#lib/ServiceScene.svelte';

  let { data } = $props();
</script>

<Seo title={data.title + t(' en Perú | Santillan', ' in Peru | Santillan')} description={data.summary}
  entity={{ '@type': 'Service', name: data.title, description: data.summary, provider: company, areaServed: 'PE' }} />

<header class="shell flex flex-wrap items-center justify-between gap-3 py-5">
  <Brand />
    <Language />
  <a class="inline-flex min-h-11 items-center gap-2 hover:underline" href={link('/#servicios')}><ArrowLeft size={18} /> {t('Servicios', 'Services')}</a>
</header>
<main id="contenido" class="shell grid gap-12 pt-8 pb-16 lg:grid-cols-2 lg:gap-16 lg:pt-16">
  <div class="cascade grid content-start justify-items-start gap-6">
    <p class="eyebrow">{data.area}</p>
    <h1 class="display text-4xl sm:text-5xl lg:text-6xl">{data.title}</h1>
    <p class="copy">{data.summary}</p>
    <div class="flex flex-wrap items-center gap-5">
      <a class="button" href={link('/cotizar/?servicio=' + data.id)}>{t('Pedir cotización', 'Request a quote')} <Arrow /></a>
      <ContactEmail subject={data.title} />
    </div>
    <div class="mt-4 grid w-full gap-4">
      <ServiceScene project={data.project} />
      {#if data.project}
        <p class="leading-relaxed text-copy">{data.detail}</p>
        <a class="text-link" href={link('/proyectos/' + data.project.slug + '/')}>{t('Ver el caso de', 'View the case study for')} {data.project.name} <Arrow /></a>
      {/if}
    </div>
  </div>
  <div class="grid content-start gap-10">
    <section class="grid gap-6">
      <h2 class="display text-3xl">{t('Qué incluye el servicio', 'What’s included')}</h2>
      <ol class="cascade grid gap-6">
        {#each data.steps as [name, detail], i}
          <li class="flex items-baseline gap-5 border-t border-line pt-4">
            <span class="font-mono text-sm text-mint" aria-hidden="true">0{i+1}</span>
            <div class="grid gap-2">
              <h3 class="text-xl font-medium">{name}</h3>
              <p class="leading-relaxed text-copy">{detail}</p>
            </div>
          </li>
        {/each}
      </ol>
    </section>
    <section class="grid gap-4 rounded-xl bg-panel p-6">
      <h2 class="text-xl font-medium">{data.question}</h2>
      <p class="leading-relaxed text-copy">{data.answer}</p>
    </section>
  </div>
</main>
