<script>
  import { t, link, english } from '#lib/i18n.js';
  import EmblaCarousel from 'embla-carousel';
  import AutoScroll from 'embla-carousel-auto-scroll';
  import { ChevronLeft, ChevronRight } from '@lucide/svelte';
  import { flip } from 'svelte/animate';
  import { prefersReducedMotion } from 'svelte/motion';
  import ProjectArt from './ProjectArt.svelte';
  import { projectsFor } from './projects.js';
  import Arrow from './Arrow.svelte';

  const projects = projectsFor(english());
  const all = t('Todos', 'All');
  const categories = [all, ...new Set(projects.map(item => item.kind))];
  let category = $state(all);
  let expanded = $state(false);
  let visible = $derived(projects.filter(item => category === all || item.kind === category));
  let viewport = $state();
  let advance;

  function animateEdges(root, slides) {
    const observer = new IntersectionObserver(entries => {
      for (const { target, boundingClientRect, rootBounds, intersectionRatio } of entries) {
        const side = boundingClientRect.left < rootBounds.left ? -1 : 1;
        const edge = (1 - intersectionRatio) ** 2;
        target.style.setProperty('--edge', edge);
        target.style.setProperty('--turn', side * edge * 28 + 'deg');
      }
    }, { root, threshold: Array.from({ length: 61 }, (_, i) => i / 60) });
    slides.forEach(slide => observer.observe(slide));
    return observer;
  }

  $effect(() => {
    if (!viewport) return;
    const root = viewport;
    const reduced = prefersReducedMotion.current;
    const motion = AutoScroll({ speed: 2, startDelay: 0, playOnInit: false });
    const api = EmblaCarousel(root, { loop: true, align: 'start', duration: reduced ? 0 : 22 }, reduced ? [] : [motion]);
    let inView = false;

    function sync(delay = 0) {
      if (reduced) return;
      if (inView && !document.hidden && !root.querySelector(':focus-visible')) motion.play(delay);
      else motion.stop();
    }

    advance = direction => {
      if (!reduced) motion.stop();
      if (direction > 0) api.scrollNext();
      else api.scrollPrev();
      sync(1100);
    };
    if (reduced) return () => api.destroy();

    const refresh = () => sync();

    const observer = new IntersectionObserver(([entry]) => {
      inView = entry.isIntersecting;
      sync();
    });
    observer.observe(root);
    const edges = animateEdges(root, api.slideNodes());
    api.on('pointerUp', () => sync(1100)).on('reInit', refresh);
    root.addEventListener('focusin', refresh);
    root.addEventListener('focusout', refresh);
    document.addEventListener('visibilitychange', refresh);

    return () => {
      edges.disconnect();
      observer.disconnect();
      document.removeEventListener('visibilitychange', refresh);
      root.removeEventListener('focusin', refresh);
      root.removeEventListener('focusout', refresh);
      api.destroy();
    };
  });

  function toggleGallery() {
    expanded = !expanded;
    category = all;
  }
</script>

<section id="proyectos" class="shell pb-16 text-ink" aria-labelledby="projects-heading">
  <div class="mb-6 flex flex-wrap items-center justify-between gap-4 max-[380px]:flex-col max-[380px]:items-start">
    <h2 id="projects-heading" class="display text-3xl sm:text-4xl md:text-5xl">{t('Proyectos', 'Projects')}</h2>
    <div class="flex items-center gap-2 max-[380px]:w-full">
      <button class="mr-auto min-h-11 rounded-md px-2 text-sm hover:underline" onclick={toggleGallery} aria-expanded={expanded}>
        {expanded ? t('Ver carrusel', 'Show carousel') : t('Ver los ', 'View all ') + projects.length}
      </button>
      {#if !expanded}
        <button class="direction" aria-label={t('Proyectos anteriores', 'Previous projects')} onclick={() => advance(-1)}><ChevronLeft size={21} /></button>
        <button class="direction" aria-label={t('Proyectos siguientes', 'Next projects')} onclick={() => advance(1)}><ChevronRight size={21} /></button>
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
    <div bind:this={viewport} class="viewport overflow-hidden" role="group" aria-roledescription={t('carrusel', 'carousel')} aria-label={t('Proyectos', 'Projects')}>
      <div class="track">
        {#each projects as item, i (item.slug)}
          {@render card(item, i)}
        {/each}
      </div>
    </div>
  {/if}
</section>

{#snippet card(item, i)}
  <a class="work" href={link('/proyectos/' + item.slug + '/')}>
    <div class="art"><ProjectArt slug={item.slug} eager={i < 4} /></div>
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
    .viewport:not(:focus-within) { mask-image:linear-gradient(to right, transparent, black 6%, black 94%, transparent); }
    .track .work { opacity:calc(1 - var(--edge, 0) * .94); transition:opacity .12s linear; }
    .track .art {
      transform:perspective(740px) rotateY(var(--turn, 0deg)) scale(calc(1 - var(--edge, 0) * .16));
      transition:transform .12s linear;
    }
    .gallery .work { animation: appear .45s ease-out; }
    .work h3 { transition: color .2s; }
    .work h3 :global(svg) { transition: translate .25s; }
    .work:is(:hover,:focus-visible) h3 { color:var(--color-mint); }
    .work:is(:hover,:focus-visible) h3 :global(svg) { translate:5px 0; }
    @keyframes appear { from { opacity: 0; transform: translateY(16px); } }
  }
</style>
