const sections = {
  proyectos: 'projects', servicios: 'services', cotizar: 'quote', privacidad: 'privacy',
  acceso: 'login', registro: 'signup', cuenta: 'account', panel: 'dashboard', admin: 'admin'
};

export const serviceSlugs = {
  'apps-moviles': 'mobile-apps', 'plataformas-web': 'web-platforms',
  'herramientas-internas': 'internal-tools', 'integraciones-api': 'api-integrations',
  'infraestructura-cloud': 'cloud-infrastructure', 'servidores-linux': 'linux-servers',
  'despliegues-docker': 'docker-deployments', 'soporte-pcs-empresas': 'business-pc-support'
};

const reverse = map => Object.fromEntries(Object.entries(map).map(([es, en]) => [en, es]));
const spanishSections = reverse(sections);
export const spanishSlugs = reverse(serviceSlugs);

// Only route segments change. Keep project slugs, query strings and anchors intact.
function translate(path, routes, slugs) {
  const parts = path.split('/');
  parts[1] = routes[parts[1]] ?? parts[1];
  if (parts[1] === 'services' || parts[1] === 'servicios') {
    parts[2] = slugs[parts[2]] ?? parts[2];
  }
  return parts.join('/');
}

export const isEnglish = path => path.startsWith('/en/');
export const englishPath = path => '/en' + translate(path, sections, serviceSlugs);
export const spanishPath = path => translate(path.slice(3), spanishSections, spanishSlugs);
