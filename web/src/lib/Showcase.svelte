<script>
  import projects from './work.json';
  import Arrow from './Arrow.svelte';

  let gallery = $state();
  let category = $state('Todos');
  let expanded = $state(false);
  let atStart = $state(true);
  let atEnd = $state(false);
  const categories = ['Todos', ...new Set(projects.map(item => item.kind))];
  let visible = $derived(projects.filter(item => expanded ? category === 'Todos' || item.kind === category : item.image));

  function measure() {
    atStart = gallery.scrollLeft < 2;
    atEnd = gallery.scrollLeft + gallery.clientWidth >= gallery.scrollWidth - 2;
  }

  function toggleGallery() {
    expanded = !expanded;
    category = 'Todos';
    atStart = true;
    atEnd = false;
    gallery.scrollLeft = 0;
  }

  function advance(direction) {
    gallery.scrollBy({ left: direction * (gallery.children[1].offsetLeft - gallery.children[0].offsetLeft) });
  }
</script>

<section id="proyectos" class="shell pb-16 text-ink">
  <div class="mb-6 flex flex-wrap items-center justify-between gap-4">
    <h2 class="display text-3xl sm:text-4xl md:text-5xl">Proyectos</h2>
    <div class="flex items-center gap-2">
      <button class="min-h-11 rounded-md px-2 text-sm hover:underline" onclick={toggleGallery} aria-expanded={expanded}>
        {expanded ? 'Ver selección' : 'Ver los ' + projects.length}
      </button>
      {#if !expanded}
        <button class="direction rotate-180" disabled={atStart} aria-label="Proyectos anteriores" onclick={() => advance(-1)}><Arrow /></button>
        <button class="direction" disabled={atEnd} aria-label="Proyectos siguientes" onclick={() => advance(1)}><Arrow /></button>
      {/if}
    </div>
  </div>
  {#if expanded}
    <div class="mb-6 flex flex-wrap gap-2">
      {#each categories as kind}
        <button class="filter" aria-pressed={kind === category} onclick={() => category = kind}>{kind}</button>
      {/each}
    </div>
  {/if}
  <div class={["gallery", { expanded }]} bind:this={gallery} onscroll={measure} bind:clientWidth={() => null, () => gallery && measure()}>
    {#each visible as item, i (item.slug)}
      <a class="work" href={'https://lucas.santillan.pro/proyectos/' + item.slug}>
        {#if item.image}
        <div class="preview">
          <img class={item.slug === 'leasy-ops' ? 'road' : ''} src={item.image} alt="" loading={i < 4 ? 'eager' : 'lazy'} />
        </div>
        {:else}
          <p class="border-t border-white/25 pt-5 text-sm text-[#77f3ce]">{item.kind}</p>
        {/if}
        <h3 class="mt-4 flex items-center gap-2 text-xl font-medium">{item.name} <Arrow external /></h3>
        <p class="mt-1 text-sm leading-relaxed text-[#b7cadc]">{item.description}</p>
      </a>
    {/each}
  </div>
</section>

<style>
  .gallery { display: grid; gap: 32px 20px; grid-template-columns: repeat(4, minmax(0,1fr)); }
  .gallery:not(.expanded) {
    display: flex;
    overflow: auto;
    scroll-snap-type: x mandatory;
    scrollbar-width: none;
  }
  .work { flex: 0 0 calc((100% - 60px)/4); scroll-snap-align: start; }
  .preview { overflow: hidden; border-radius: 12px; aspect-ratio: 1.55; background: #192c3a; }
  img { height: 100%; width: 100%; object-fit: cover; object-position: top; }

  .direction, .filter {
    display: grid;
    place-items: center;
    min-height: 44px;
    min-width: 44px;
    border: 1px solid #ffffff52;
    border-radius: 50%;
  }
  .direction:disabled { cursor: default; opacity: .4; }
  .filter { border-radius: 8px; padding-inline: 16px; }
  button:is(:hover,:focus-visible):enabled, .filter[aria-pressed=true] { background: #77f3ce; color: #080f18; }
  .road { object-position: center; }
  @media (max-width: 960px) {
    .gallery { grid-template-columns: repeat(2,minmax(0,1fr)); }
    .work { flex-basis: calc(50% - 10px); }
  }
  @media (max-width: 370px) { .direction { display: none; } }
  @media (max-width: 580px) {
    .work { flex-basis: 86%; }
    .gallery { grid-template-columns: 1fr; }
  }
  @media (prefers-reduced-motion: no-preference) {
    .gallery { scroll-behavior: smooth; }
    img { transition: transform .6s ease-out; }
    .work:is(:hover,:focus-visible) img { transform: scale(1.05); }
    .work { animation: appear .45s ease-out; }
    @keyframes appear { from { opacity: 0; transform: translateY(16px); } }
  }
</style>
