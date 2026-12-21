<script>
  import { t, english } from '#lib/i18n.js';
  import { MapPin } from '@lucide/svelte';
  import Arrow from './Arrow.svelte';
  import ProjectLink from './ProjectLink.svelte';
  import { projectsFor } from './projects.js';
  const projects = projectsFor(english());
</script>

<div class="cascade grid gap-6">
  <div class="grid items-center gap-6 sm:grid-cols-[34%_1fr]">
    <div class="portrait w-fit overflow-hidden rounded-2xl">
      <img src="/lucas.webp" width="540" height="540" class="w-full max-sm:w-36" alt={t('Caricatura de Lucas Santillan', 'Illustration of Lucas Santillan')} />
    </div>
    <div class="grid justify-items-start gap-4">
      <div>
        <h3 class="display text-3xl">Lucas Santillan</h3>
        <p class="mt-3 flex items-center gap-2 text-sm text-mint"><MapPin size={16} /> {t('Lima, Perú', 'Lima, Peru')}</p>
      </div>
      <p class="leading-relaxed text-copy">{t('Fundé Santillan para unir el desarrollo de software con el soporte técnico. Trabajo con AWS, Google Cloud y servidores Linux. También preparo y mantengo equipos para empresas.', 'I founded Santillan to bring software development and IT support together. I work with AWS, Google Cloud and Linux servers. I also set up and maintain computers for businesses.')}</p>
      <a class="text-link" href={t('https://lucas.santillan.pro/', 'https://lucas.santillan.pro/en')}>{t('Ver mi trayectoria', 'View my experience')} <Arrow external /></a>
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
