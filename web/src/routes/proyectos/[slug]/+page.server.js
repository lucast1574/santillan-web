import { error } from '@sveltejs/kit';
import projects from '#lib/work.json';
import details from './details.json';

export const entries = () => projects.map(({ slug }) => ({ slug }));

export function load({ params }) {
  const index = projects.findIndex(project => project.slug === params.slug);
  if (index < 0) error(404, 'Proyecto no encontrado');

  return {
    project: projects[index],
    detail: details[params.slug],
    next: projects[(index + 1) % projects.length]
  };
}
