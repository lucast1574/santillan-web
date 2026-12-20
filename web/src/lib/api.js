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
    throw new ApiError(0, 'Revisa tu conexión e inténtalo de nuevo');
  }
  if (response.status === 204) return null;
  const payload = await response.json().catch(() => null);
  if (!response.ok) {
    throw new ApiError(response.status, payload?.error ?? 'No pudimos completar la acción. Intenta de nuevo');
  }
  return payload;
}
