<script>
  import Language from '#lib/Language.svelte';
  import { t, link } from '#lib/i18n.js';
  import Brand from '#lib/Brand.svelte';
  let { account, current = 'panel' } = $props();
</script>

<header class="shell">
  <div class="flex min-h-20 flex-wrap items-center justify-between gap-x-5 gap-y-1 border-b border-white/25 py-2">
    <Brand />
    <Language />
    {#if account}
      <nav class="flex flex-wrap gap-x-3 gap-y-1 sm:gap-x-6" aria-label="Portal">
        <a class="text-link px-1 text-ink focus-visible:bg-tint aria-[current=page]:underline aria-[current=page]:underline-offset-4" aria-current={current === 'panel' ? 'page' : undefined} href={link(account.admin ? '/admin/' : '/panel/')}>{account.admin ? t('Solicitudes', 'Requests') : t('Mis proyectos', 'My projects')}</a>
        {#if account.admin}
          <a class="text-link px-1 text-ink aria-[current=page]:underline" aria-current={current === 'leads' ? 'page' : undefined} href={link('/admin/leads/')}>Leads</a>
        {/if}
        <a class="text-link px-1 text-ink focus-visible:bg-tint aria-[current=page]:underline aria-[current=page]:underline-offset-4" aria-current={current === 'account' ? 'page' : undefined} href={link('/cuenta/')}>{t('Mi cuenta', 'My account')}</a>
      </nav>
    {/if}
  </div>
</header>
