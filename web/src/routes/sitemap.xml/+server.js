import { englishPath } from '#lib/paths.js';
import { origin } from '#lib/seo.js';
import { servicesFor } from '#lib/services.js';
import projects from '#lib/work.json';

export const prerender = true;
export const trailingSlash = 'never';

export function GET() {
  const paths = [
    '/', '/cotizar/', '/privacidad/',
    ...servicesFor(false).map(service => '/servicios/' + service.slug + '/'),
    ...projects.map(project => '/proyectos/' + project.slug + '/')
  ];
  const urls = paths.flatMap(path => [path, englishPath(path)]).map(path => '<url><loc>' + origin + path + '</loc></url>').join('\n');
  return new Response(`<?xml version="1.0" encoding="UTF-8"?>
<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">
${urls}
</urlset>`, { headers: { 'Content-Type': 'application/xml' } });
}
