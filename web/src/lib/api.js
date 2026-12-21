import { t } from './i18n.js';
import messages from './en/errors.json';

export class ApiError extends Error {
  constructor(status, message) {
    super(message);
    this.status = status;
  }
}

export async function api(path, options = {}) {
  let response;
  try {
    response = await fetch('/api/' + path, {
      method: options.method ?? 'GET',
      ...(options.data && {
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(options.data)
      })
    });
  } catch {
    throw new ApiError(0, t('Revisa tu conexión e inténtalo de nuevo', 'Check your connection and try again.'));
  }
  if (response.status === 204) return null;
  const payload = await response.json().catch(() => null);
  if (!response.ok) {
    const fallback = 'No pudimos completar la acción. Intenta de nuevo';
    const message = payload?.error ?? fallback;
    throw new ApiError(response.status, t(message, messages[message] ?? messages[fallback]));
  }
  return payload;
}
