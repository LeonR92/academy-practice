// Thin client for the Go backend. All routes live under /api/academy.
const BASE = '/api/academy'

async function request(method, path, body) {
  const res = await fetch(BASE + path, {
    method,
    headers: { 'Content-Type': 'application/json' },
    body: body === undefined ? undefined : JSON.stringify(body),
  })
  if (!res.ok) {
    const text = (await res.text()).trim()
    throw new Error(`${res.status} ${text || res.statusText}`)
  }
  return res.status === 204 ? null : res.json()
}

export const users = {
  list: () => request('GET', '/users'),
  create: (u) => request('POST', '/users', u),
  update: (id, patch) => request('PATCH', `/users/${id}`, patch),
  remove: (id) => request('DELETE', `/users/${id}`),
}
