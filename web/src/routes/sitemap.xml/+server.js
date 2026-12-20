import { origin } from '#lib/seo.js';
import { services } from '#lib/services.js';
import projects from '#lib/work.json';

export const prerender = true;
export const trailingSlash = 'never';

export function GET() {
  const paths = [
    '/', '/cotizar/', '/privacidad/',
    ...services.map(service => '/servicios/' + service.slug + '/'),
    ...projects.map(project => '/proyectos/' + project.slug + '/')
  ];
  const urls = paths.map(path => '<url><loc>' + origin + path + '</loc></url>').join('\n');
  return new Response(`<?xml version="1.0" encoding="UTF-8"?>
<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">
${urls}
</urlset>`, { headers: { 'Content-Type': 'application/xml' } });
}
