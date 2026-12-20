<script>
  import { Check } from '@lucide/svelte';
  import Arrow from './Arrow.svelte';
  import projects from './work.json';
  import { services } from './services.js';

  let { compact = false } = $props();
  let selected = $state.raw(services[0]);
  let project = $derived(projects.find(item => item.slug === selected.project));
</script>

<div class={['grid items-center gap-6', !compact && 'lg:grid-cols-2 lg:gap-16']}>
  <div class="grid gap-6">
    <h2 class={['display', compact ? 'text-3xl' : 'text-3xl lg:text-5xl']}>¿Qué necesitas?</h2>
    <div class="grid grid-cols-2 gap-3" role="group" aria-label="Servicios">
      {#each services as service}
        <button class="flex min-w-0 items-center gap-3 rounded-xl bg-tint p-3 text-left text-sm font-medium hover:bg-line aria-pressed:bg-mint aria-pressed:text-paper max-sm:flex-col max-sm:items-start sm:p-4" aria-pressed={service === selected} onclick={() => selected = service}>
          <service.icon class="shrink-0" size={21} />{service.name}
        </button>
      {/each}
    </div>
  </div>
  <div class="grid gap-5">
    <div aria-live="polite" aria-atomic="true">
      {#key selected}
        <div class="cascade grid gap-4">
          {#if selected.tasks}
            <ul class="grid gap-4 rounded-xl bg-tint p-5">
              {#each selected.tasks as task}
                <li class="flex items-center gap-3"><Check class="shrink-0 text-mint" size={18} />{task}</li>
              {/each}
            </ul>
          {:else}
            <a class="group grid gap-4 rounded-lg focus-visible:text-mint" href={'/proyectos/' + project.slug + '/'}>
              <div class={['overflow-hidden rounded-xl', compact ? 'h-32' : 'aspect-[2/1]']}>
                <img src={project.image} alt="" loading="lazy" class={['size-full object-cover motion-safe:transition-transform motion-safe:duration-500 group-hover:scale-105', project.slug !== 'leasy-ops' && 'object-top']} />
              </div>
              <span class="flex items-center gap-2 font-semibold text-mint">Ver el caso de {project.name} <Arrow /></span>
            </a>
          {/if}
          <p class="leading-relaxed text-copy">{selected.detail}</p>
        </div>
      {/key}
    </div>
    <a class={['button', compact && 'max-sm:order-first']} href={'/cotizar/?servicio=' + selected.id}>Pedir cotización <Arrow /></a>
  </div>
</div>
