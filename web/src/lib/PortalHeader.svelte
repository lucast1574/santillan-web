<script>
  import Brand from '#lib/Brand.svelte';
  let { account, current = 'panel' } = $props();
</script>

<header class="shell">
  <div class="flex min-h-20 flex-wrap items-center justify-between gap-x-5 gap-y-1 border-b border-white/25 py-2">
    <Brand />
    {#if account}
      <nav class="flex flex-wrap gap-x-3 gap-y-1 sm:gap-x-6" aria-label="Portal">
        <a class="text-link px-1 text-ink focus-visible:bg-tint aria-[current=page]:underline aria-[current=page]:underline-offset-4" aria-current={current === 'panel' ? 'page' : undefined} href={account.admin ? '/admin/' : '/panel/'}>{account.admin ? 'Solicitudes' : 'Mis proyectos'}</a>
        {#if account.admin}
          <a class="text-link px-1 text-ink aria-[current=page]:underline" aria-current={current === 'leads' ? 'page' : undefined} href="/admin/leads/">Leads</a>
        {/if}
        <a class="text-link px-1 text-ink focus-visible:bg-tint aria-[current=page]:underline aria-[current=page]:underline-offset-4" aria-current={current === 'account' ? 'page' : undefined} href="/cuenta/">Mi cuenta</a>
      </nav>
    {/if}
  </div>
</header>
