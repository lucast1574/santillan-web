import projects from './work.json';
import descriptions from './en/projects.json';

const kinds = { Aplicaciones: 'Apps', Plataformas: 'Platforms', 'Sitios web': 'Websites', APIs: 'APIs' };

const englishProjects = projects.map(project => ({
  ...project,
  kind: kinds[project.kind],
  description: descriptions[project.slug]
}));

export const projectsFor = english => english ? englishProjects : projects;
