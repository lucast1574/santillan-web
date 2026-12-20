import { error } from '@sveltejs/kit';
import { services } from '#lib/services.js';
import projects from '#lib/work.json';
import guides from './guides.json';

export const entries = () => services.map(({ slug }) => ({ slug }));

export function load({ params }) {
  const service = services.find(item => item.slug === params.slug);
  if (!service) error(404, 'Servicio no encontrado');
  const { title, id, area, project, detail, tasks } = service;
  const guide = guides[id];
  return {
    title, id, area, detail,
    summary: guide.summary,
    steps: tasks ?? guide.steps,
    question: guide.question,
    answer: guide.answer,
    project: projects.find(item => item.slug === project)
  };
}
