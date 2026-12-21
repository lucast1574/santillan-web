<script>
  import { t } from '#lib/i18n.js';
  import '@fontsource-variable/dm-sans';
  import '../app.css';
  import { onNavigate } from '$app/navigation';
  import { prefersReducedMotion } from 'svelte/motion';

  let { children } = $props();

  onNavigate(({ from, to, complete }) => {
    if (!document.startViewTransition || prefersReducedMotion.current || from?.url.pathname === to?.url.pathname) return;

    // Let the router update the page only after the old frame is captured.
    return new Promise(resolve => {
      document.startViewTransition(async () => {
        resolve();
        await complete;
      });
    });
  });
</script>

<a class="skip" href="#contenido">{t('Saltar al contenido', 'Skip to content')}</a>
{@render children()}
