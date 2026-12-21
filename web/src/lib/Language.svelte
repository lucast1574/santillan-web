<script>
  import { Languages } from '@lucide/svelte';
  import { browser } from '$app/environment';
  import { page } from '$app/state';
  import { englishPath, spanishPath } from './paths.js';
  import { english, t } from './i18n.js';

  const target = $derived(english() ? spanishPath(page.url.pathname) : englishPath(page.url.pathname));
  const suffix = $derived(browser ? page.url.search + page.url.hash : '');
</script>

<a class="inline-flex min-h-11 min-w-11 items-center justify-center gap-1.5 rounded-lg px-1 text-sm font-medium text-mint hover:bg-tint focus-visible:bg-tint"
   href={target + suffix} data-sveltekit-reload hreflang={t('en','es')} lang={t('en','es')}
   aria-label={t('English', 'Español')}>
  <Languages size={17} aria-hidden="true" />{t('EN', 'ES')}
</a>
