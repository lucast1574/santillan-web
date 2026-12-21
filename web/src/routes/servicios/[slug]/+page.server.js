import { isEnglish } from '#lib/paths.js';
import translations from './guides.en.json';
import { error } from '@sveltejs/kit';
import { servicesFor } from '#lib/services.js';
import { projectsFor } from '#lib/projects.js';
import guides from './guides.json';

export const entries = () => servicesFor(false).map(({ slug }) => ({ slug }));

export function load({ params, url }) {
  const english = isEnglish(url.pathname);
  const service = servicesFor(english).find(item => item.slug === params.slug);
  if (!service) error(404, english ? 'Service not found' : 'Servicio no encontrado');
  const { title, id, area, project, detail, tasks } = service;
  const guide = (english ? translations : guides)[id];
  return {
    title, id, area, detail,
    summary: guide.summary,
    steps: tasks ?? guide.steps,
    question: guide.question,
    answer: guide.answer,
    project: projectsFor(english).find(item => item.slug === project)
  };
}
