<script>
  import EmblaCarousel from 'embla-carousel';
  import { ChevronLeft, ChevronRight } from '@lucide/svelte';
  import { flip } from 'svelte/animate';
  import { prefersReducedMotion } from 'svelte/motion';
  import ProjectArt from './ProjectArt.svelte';
  import projects from './work.json';
  import Arrow from './Arrow.svelte';

  const categories = ['Todos', ...new Set(projects.map(item => item.kind))];
  let category = $state('Todos');
  let expanded = $state(false);
  let visible = $derived(projects.filter(item => category === 'Todos' || item.kind === category));
  let viewport = $state();
  let carousel;

  $effect(() => {
    if (!viewport) return;
    const root = viewport;
    const reduced = prefersReducedMotion.current;
    const api = EmblaCarousel(root, { loop: true, align: 'start', duration: reduced ? 0 : 32 });
    carousel = api;
    if (reduced) return () => api.destroy();

    let timer;
    let inView = false;
    function stop() {
      clearTimeout(timer);
    }
    function schedule() {
      stop();
      if (inView && !document.hidden && !root.matches(':focus-within')) {
        timer = setTimeout(() => api.scrollNext(), 4500);
      }
    }

    const observer = new IntersectionObserver(([entry]) => {
      inView = entry.intersectionRatio >= .35;
      schedule();
    }, { threshold: .35 });
    observer.observe(root);
    api.on('pointerDown', stop).on('pointerUp', schedule).on('select', schedule);
    root.addEventListener('focusin', stop);
    root.addEventListener('focusout', schedule);
    document.addEventListener('visibilitychange', schedule);

    return () => {
      stop();
      observer.disconnect();
      document.removeEventListener('visibilitychange', schedule);
      root.removeEventListener('focusin', stop);
      root.removeEventListener('focusout', schedule);
      api.destroy();
    };
  });

  function toggleGallery() {
    expanded = !expanded;
    category = 'Todos';
  }
</script>

<section id="proyectos" class="shell pb-16 text-ink" aria-labelledby="projects-heading">
  <div class="mb-6 flex flex-wrap items-center justify-between gap-4 max-[380px]:flex-col max-[380px]:items-start">
    <h2 id="projects-heading" class="display text-3xl sm:text-4xl md:text-5xl">Proyectos</h2>
    <div class="flex items-center gap-2 max-[380px]:w-full">
      <button class="mr-auto min-h-11 rounded-md px-2 text-sm hover:underline" onclick={toggleGallery} aria-expanded={expanded}>
        {expanded ? 'Ver carrusel' : 'Ver los ' + projects.length}
      </button>
      {#if !expanded}
        <button class="direction" aria-label="Proyectos anteriores" onclick={() => carousel.scrollPrev()}><ChevronLeft size={21} /></button>
        <button class="direction" aria-label="Proyectos siguientes" onclick={() => carousel.scrollNext()}><ChevronRight size={21} /></button>
      {/if}
    </div>
  </div>
  {#if expanded}
    <div class="cascade mb-6 flex flex-wrap gap-2">
      {#each categories as kind}
        <button class="filter" aria-pressed={kind === category} onclick={() => category = kind}>{kind}</button>
      {/each}
    </div>
    <div class="gallery">
      {#each visible as item, i (item.slug)}
        <div animate:flip={{ duration: prefersReducedMotion.current ? 0 : 360 }}>
          {@render card(item, i)}
        </div>
      {/each}
    </div>
  {:else}
    <div bind:this={viewport} class="overflow-hidden" role="group" aria-roledescription="carrusel" aria-label="Proyectos">
      <div class="track">
        {#each projects as item, i (item.slug)}
          {@render card(item, i)}
        {/each}
      </div>
    </div>
  {/if}
</section>

{#snippet card(item, i)}
  <a class="work" href={'/proyectos/' + item.slug + '/'}>
    <ProjectArt slug={item.slug} eager={i < 4} />
    <h3 class="mt-4 flex items-center gap-2 text-xl font-medium">{item.name} <Arrow /></h3>
    <p class="mt-1 text-sm leading-relaxed text-[#b7cadc]">{item.description}</p>
  </a>
{/snippet}

<style>
  .gallery { display: grid; gap: 32px 20px; grid-template-columns: repeat(4, minmax(0,1fr)); }
  .track { display:flex; touch-action:pan-y pinch-zoom; }
  .work { display:block; min-width:0; }
  .track .work { flex:0 0 calc((100% - 60px)/4); margin-right:20px; }
  .direction, .filter {
    display: grid;
    place-items: center;
    min-height: 44px;
    min-width: 44px;
    border: 1px solid #ffffff52;
    border-radius: 50%;
  }
  .filter { border-radius: 8px; padding-inline: 16px; }
  button:is(:hover,:focus-visible):enabled, .filter[aria-pressed=true] { background: #77f3ce; color: #080f18; }

  @media (max-width: 960px) {
    .gallery { grid-template-columns: repeat(2,minmax(0,1fr)); }
    .track .work { flex-basis: calc(50% - 10px); }
  }
  @media (max-width: 580px) {
    .track .work { flex-basis: 86%; }
    .gallery { grid-template-columns: 1fr; }
  }
  @media (prefers-reduced-motion: no-preference) {
    .gallery .work { animation: appear .45s ease-out; }
    .work h3 { transition: color .2s; }
    .work h3 :global(svg) { transition: translate .25s; }
    .work:is(:hover,:focus-visible) h3 { color:var(--color-mint); }
    .work:is(:hover,:focus-visible) h3 :global(svg) { translate:5px 0; }
    @keyframes appear { from { opacity: 0; transform: translateY(16px); } }
  }
</style>
