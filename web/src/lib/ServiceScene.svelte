<script>
  import { t, link } from '#lib/i18n.js';
  import ProjectArt from './ProjectArt.svelte';
  import Owl from './Owl.svelte';
  let { project } = $props();
</script>

<div class="scene">
  {#if project}
    <a class="case" href={link('/proyectos/' + project.slug + '/')} aria-label={t('Ver el caso de ', 'View the case study for ') + project.name}>
      <div class="overflow-hidden">
        <img src={project.thumbnail ?? project.image} alt="" loading="lazy" class="size-full object-cover" />
      </div>
      <ProjectArt slug={project.slug} compact />
    </a>
  {:else}
    <svg aria-hidden="true" class="size-full" viewBox="0 0 440 144" fill="none" stroke-linecap="round" stroke-linejoin="round">
      <path stroke="#3a6577" d="M14 120h412"/>
      {#each [34, 156, 278] as x}
        <g transform="translate({x} 31)">
          <path d="M39 89h30M54 73v14" stroke="#7796ae" stroke-width="5"/>
          <rect width="108" height="72" rx="6" fill="#20384c" stroke="#7392ad" stroke-width="2"/>
          <rect x="5" y="5" width="98" height="54" rx="2" fill="#071929"/>
          <path stroke="#456477" stroke-width="3" d="M14 17h34M14 26h22M14 35h29M14 44h15"/>
          <circle cx="76" cy="32" r="15" fill="#123e42"/>
          <path class="tick" stroke="#77f3ce" stroke-width="3" d="m69 32 5 5 9-10" pathLength="1"/>
          <circle cx="98" cy="65" r="2" fill="#77f3ce"/>
        </g>
      {/each}
    </svg>
  {/if}
  <div class="guide"><Owl /></div>
</div>

<style>
  .scene {
    position:relative; overflow:hidden; border-radius:12px; aspect-ratio:3;
    background:radial-gradient(ellipse at bottom,#19464d,transparent 80%),#102438;
  }
  .case { display:grid; grid-template-columns:64% 36%; height:100%; }
  .case:focus-visible { filter:brightness(1.2); }
  .case + .guide { right:11%; width:14%; }
  .guide { pointer-events:none; position:absolute; width:17%; right:1%; bottom:3%; filter:drop-shadow(0 3px 5px #03142180); }
  @media (prefers-reduced-motion:no-preference) {
    .case img { animation:pan 12s ease-in-out infinite alternate; }
    .case { animation:arrive .5s ease-out; }
    @keyframes pan { from { transform:scale(1); } to { transform:scale(1.07) translateY(-1%); } }
    @keyframes arrive { from { opacity:0; translate:3% 0; } }
    .guide { animation:greet .65s ease-out; }
    .tick { stroke-dasharray:1; animation:check 5s ease-in-out infinite; }
    g:nth-of-type(2) .tick { animation-delay:.35s; }
    g:nth-of-type(3) .tick { animation-delay:.7s; }
    @keyframes greet { from { translate:0 100%; } 62% { translate:0 -8%; rotate:-8deg; } }
    @keyframes check { 0%,100% { stroke-dashoffset:1; } 12%,88% { stroke-dashoffset:0; } }
  }
</style>
