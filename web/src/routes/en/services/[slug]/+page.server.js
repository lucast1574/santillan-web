import { serviceSlugs, spanishSlugs } from '#lib/paths.js';
import { load as loadService } from '../../../servicios/[slug]/+page.server.js';

export const entries = () => Object.values(serviceSlugs).map(slug => ({ slug }));

export function load({ params, url }) {
  return loadService({ url, params: { slug: spanishSlugs[params.slug] } });
}
