<script>
  import { page } from '$app/state';
  import { company, home, origin } from './seo.js';

  const cover = '/santillan-social.jpg';
  let { title, description, image = cover, alt = 'Santillan — Software, cloud y soporte TI', entity } = $props();
  let canonical = $derived(origin + page.url.pathname);
  let graph = $derived.by(() => {
    const website = { '@type': 'WebSite', '@id': home + '#web', name: company.name, url: home, inLanguage: 'es-PE', publisher: company };
    const webPage = {
      '@type': 'WebPage', name: title, description, url: canonical, inLanguage: 'es-PE',
      image: origin + image, isPartOf: website, mainEntity: entity
    };
    if (canonical !== home) {
      webPage.breadcrumb = {
        '@type': 'BreadcrumbList',
        itemListElement: [
          { '@type': 'ListItem', position: 1, name: 'Santillan', item: home },
          { '@type': 'ListItem', position: 2, name: entity?.name ?? title, item: canonical }
        ]
      };
    }
    return { '@context': 'https://schema.org', ...webPage };
  });
</script>

<svelte:head>
  <title>{title}</title>
  <meta name="description" content={description} />
  <link rel="canonical" href={canonical} />
  <meta name="robots" content="index,follow,max-image-preview:large" />
  <meta property="og:site_name" content={company.name} />
  <meta property="og:locale" content="es_PE" />
  <meta property="og:type" content={entity?.['@type'] === 'Article' ? 'article' : 'website'} />
  <meta property="og:url" content={canonical} />
  <meta property="og:title" content={title} />
  <meta property="og:description" content={description} />
  <meta property="og:image" content={origin + image} />
  {#if image === cover}
    <meta property="og:image:type" content="image/jpeg" />
    <meta property="og:image:width" content="1200" />
    <meta property="og:image:height" content="630" />
  {/if}
  <meta property="og:image:alt" content={alt} />
  <meta name="twitter:card" content="summary_large_image" />
  <meta name="twitter:title" content={title} />
  <meta name="twitter:description" content={description} />
  <meta name="twitter:image" content={origin + image} />
  <meta name="twitter:image:alt" content={alt} />
  {@html '<script type="application/ld+json">' + JSON.stringify(graph).replaceAll('<', '\\u003c') + '</script>'}
</svelte:head>
