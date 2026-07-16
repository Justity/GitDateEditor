'use strict';

// api posts a JSON body to one of the app's local /api/* endpoints and
// returns the decoded response, throwing an Error (with the server's own
// message, when available) on failure.
export async function api(path, body) {
  const res = await fetch(path, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(body || {})
  });
  const data = await res.json();
  if (!res.ok || data.error) {
    throw new Error(data.error || ('HTTP ' + res.status));
  }
  return data;
}
