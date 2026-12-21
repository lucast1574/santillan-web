<script>
  import { link } from '#lib/i18n.js';
  import Arrow from './Arrow.svelte';
  let { project } = $props();
</script>

<a href={link('/proyectos/' + project.slug + '/')} class="group flex min-w-0 items-center gap-3 rounded-xl bg-paper/60 p-3 hover:bg-tint focus-visible:bg-tint motion-safe:transition-colors">
  <img class="size-10 shrink-0 rounded-xl bg-ink motion-safe:transition-transform motion-safe:group-hover:-rotate-6" src={'/iconos/' + project.slug + '.png'} alt="" />
  <span class="grid gap-1 leading-tight">
    <strong class="font-medium">{project.name}</strong>
    <span class="text-xs text-muted">{project.kind}</span>
  </span>
  <span class="ml-auto text-mint motion-safe:transition-transform motion-safe:group-hover:translate-x-1"><Arrow /></span>
</a>
