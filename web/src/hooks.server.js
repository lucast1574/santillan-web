import { isEnglish } from '#lib/paths.js';
export function handle({ event, resolve }) {
  if (!isEnglish(event.url.pathname)) return resolve(event);
  return resolve(event, {
    transformPageChunk: ({ html }) => html.replace('<html lang="es-PE">', '<html lang="en">')
  });
}
