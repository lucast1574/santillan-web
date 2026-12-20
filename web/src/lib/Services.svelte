<script>
  import { Smartphone, PanelsTopLeft, Workflow, Cable } from '@lucide/svelte';
  import Owl from './Owl.svelte';
  import Arrow from './Arrow.svelte';
  import projects from './work.json';

  let { compact = false } = $props();
  const services = [
    { icon: Smartphone, name: 'App móvil', slug: 'harkai', detail: 'De la primera pantalla a la publicación en iOS y Android. En Harkai, los vecinos reportan incidentes en un mapa y reciben alertas de su zona.' },
    { icon: PanelsTopLeft, name: 'Plataforma web', slug: 'bespire', detail: 'Un portal donde tus clientes pueden contratar y seguir un servicio. En Bespire, las marcas organizan sus pedidos creativos y gestionan sus créditos.' },
    { icon: Workflow, name: 'Herramienta interna', slug: 'leasy-ops', detail: 'Reunimos las tareas del equipo en un panel. En Leasy Ops, cada visita registrada en el teléfono se puede supervisar desde la web.' },
    { icon: Cable, name: 'Integraciones', slug: 'mapora', detail: 'Conectamos las herramientas que ya usas. Con Mapora, una app puede convertir una dirección o un enlace de Google Maps en coordenadas.' }
  ];
  let selected = $state.raw(services[0]);
  let project = $derived(projects.find(item => item.slug === selected.slug));
</script>

<div class={['grid items-center gap-6', !compact && 'md:grid-cols-2 md:gap-16']}>
  <div class="grid gap-6">
    <div class="flex items-center gap-4">
      <div class="w-16 shrink-0"><Owl /></div>
      <h2 class={['display', compact ? 'text-3xl' : 'text-3xl lg:text-5xl']}>¿Qué necesitas construir?</h2>
    </div>
    <div class="grid grid-cols-2 gap-3" role="group" aria-label="Tipo de solución">
      {#each services as service}
        <button class="flex min-w-0 items-center gap-3 rounded-xl bg-tint p-3 text-left text-sm font-medium hover:bg-line aria-pressed:bg-mint aria-pressed:text-paper max-sm:flex-col max-sm:items-start sm:p-4" aria-pressed={service === selected} onclick={() => selected = service}>
          <service.icon class="shrink-0" size={21} />{service.name}
        </button>
      {/each}
    </div>
    {#if !compact}<a class="text-link w-fit" href="/registro/">Cuéntanos tu idea <Arrow /></a>{/if}
  </div>
  <div aria-live="polite" aria-atomic="true">
    {#key selected}
      <div class="cascade grid gap-4">
        <a class="group grid gap-4 rounded-lg focus-visible:text-mint" href={'/proyectos/' + project.slug + '/'}>
          <div class={['overflow-hidden rounded-xl', compact ? 'h-36' : 'aspect-[2/1]']}>
            <img src={project.image} alt="" loading="lazy" class={['size-full object-cover motion-safe:transition-transform motion-safe:duration-500 group-hover:scale-105', project.slug !== 'leasy-ops' && 'object-top']} />
          </div>
          <span class="flex items-center gap-2 font-semibold text-mint">Ver el caso de {project.name} <Arrow /></span>
        </a>
        <p class="leading-relaxed text-copy">{selected.detail}</p>
      </div>
    {/key}
  </div>
  {#if compact}<a class="button" href="/registro/">Crear solicitud <Arrow /></a>{/if}
</div>
