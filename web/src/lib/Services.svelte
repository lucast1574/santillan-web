<script>
  import { t, link, english } from '#lib/i18n.js';
  import ContactEmail from '#lib/ContactEmail.svelte';
  import { tick } from 'svelte';
  import { prefersReducedMotion } from 'svelte/motion';
  import { Check } from '@lucide/svelte';
  import Arrow from './Arrow.svelte';
  import ServiceScene from './ServiceScene.svelte';
  import { projectsFor } from './projects.js';
  import { servicesFor } from './services.js';

  const projects = projectsFor(english());
  const services = servicesFor(english());

  let { compact = false } = $props();
  const groups = Object.entries(Object.groupBy(services, service => service.area));
  let selected = $state.raw(services[0]);
  let project = $derived(projects.find(item => item.slug === selected.project));
  let details;

  async function selectService(service) {
    selected = service;
    await tick();
    details.scrollIntoView({
      block: 'nearest',
      behavior: prefersReducedMotion.current ? 'instant' : 'smooth'
    });
  }
</script>

<div class={['grid items-start gap-6', !compact && 'lg:grid-cols-[.9fr_1.1fr] lg:gap-16']}>
  <div class="grid gap-6">
    <h2 class={['display text-3xl', !compact && 'lg:text-5xl']}>{t('¿Qué necesitas?', 'What do you need?')}</h2>
    {#each groups as [area, items]}
      <fieldset class="min-w-0">
        <legend class="mb-3 font-medium text-copy">{area}</legend>
        <div class="grid grid-cols-2 gap-2">
          {#each items as service}
            <button class={[compact ? 'bg-paper' : 'bg-panel', 'flex min-h-12 items-center gap-3 rounded-lg px-4 py-2 text-left text-sm font-medium hover:bg-tint aria-pressed:bg-tint aria-pressed:text-mint odd:last:col-span-2 max-sm:gap-2 max-sm:px-2']}
              aria-pressed={service === selected} onclick={() => selectService(service)}>
              <service.icon class="shrink-0 text-mint" size={18} />{service.name}
            </button>
          {/each}
        </div>
      </fieldset>
    {/each}
  </div>
  <div bind:this={details} class="grid scroll-mt-20 gap-5">
    <div aria-live="polite" aria-atomic="true">
      {#key selected}
        <div class="grid gap-5">
          <ServiceScene {project} />
          <div class="grid gap-3">
            <h3 class="text-2xl font-medium">{selected.name}</h3>
            <p class="leading-relaxed text-copy">{selected.detail}</p>
          </div>
          {#if selected.tasks}
            <ul class="grid gap-4">
              {#each selected.tasks as [title, description]}
                <li class="flex items-start gap-3 text-sm leading-relaxed text-copy">
                  <Check class="mt-1 shrink-0 text-mint" size={16} />
                  <div><strong class="font-medium text-ink">{title}</strong><br />{description}</div>
                </li>
              {/each}
            </ul>
          {/if}
        </div>
      {/key}
    </div>
    <div class="flex flex-wrap items-center gap-5">
      <a class="button" href={link('/cotizar/?servicio=' + selected.id)}>{t('Pedir cotización', 'Request a quote')} <Arrow /></a>
      <a class="text-link" href={link('/servicios/' + selected.slug + '/')}>{t('Ver qué incluye', 'See what’s included')} <Arrow /></a>
      <ContactEmail subject={selected.title} />
    </div>
  </div>
</div>
