<script>
  import { MapPin } from '@lucide/svelte';
  import Arrow from './Arrow.svelte';
  import ProjectLink from './ProjectLink.svelte';
  import projects from './work.json';
</script>

<div class="cascade grid gap-6">
  <div class="grid items-center gap-6 sm:grid-cols-[42%_1fr]">
    <div class="portrait overflow-hidden rounded-2xl">
      <img src="/lucas.webp" width="680" height="680" class="w-full object-cover object-top max-sm:max-h-60" alt="Lucas ilustrado con el búho de Santillan" />
    </div>
    <div class="grid justify-items-start gap-4">
      <div>
        <h3 class="display text-3xl">Lucas Santillan</h3>
        <p class="mt-3 flex items-center gap-2 text-sm text-mint"><MapPin size={16} /> Lima, Perú</p>
      </div>
      <p class="leading-relaxed text-copy">Soy desarrollador de software. En Nexode trabajé en despliegues en la nube y en Leasy Ops conecté las visitas de campo con el panel de operaciones.</p>
      <a class="text-link" href="https://lucas.santillan.pro/">Ver mi trayectoria <Arrow external /></a>
    </div>
  </div>
  <div class="grid gap-3 sm:grid-cols-2">
    {#each projects.filter(p => ['nexode', 'leasy-ops'].includes(p.slug)) as project}
      <ProjectLink {project} />
    {/each}
  </div>
</div>

<style>
  @media (prefers-reduced-motion:no-preference) {
    .portrait img { animation:portrait .85s cubic-bezier(.18,.78,.22,1); transition:scale .4s; }
    .portrait:hover img { scale:1.04; }
    @keyframes portrait { from { transform:scale(1.14); opacity:0; } }
  }
</style>
