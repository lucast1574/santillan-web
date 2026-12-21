import { isEnglish } from '#lib/paths.js';
import { projectsFor } from '#lib/projects.js';
import translations from './details.en.json';
import { error } from '@sveltejs/kit';
import details from './details.json';

export const entries = () => projectsFor(false).map(({ slug }) => ({ slug }));

export function load({ params, url }) {
  const english = isEnglish(url.pathname);
  const projects = projectsFor(english);
  const index = projects.findIndex(project => project.slug === params.slug);
  if (index < 0) error(404, english ? 'Project not found' : 'Proyecto no encontrado');

  return {
    project: projects[index],
    detail: { ...details[params.slug], ...(english && translations[params.slug]) },
    next: projects[(index + 1) % projects.length]
  };
}
