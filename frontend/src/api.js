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

const resource = (path) => ({
  list: () => request('GET', path),
  create: (body) => request('POST', path, body),
  update: (id, patch) => request('PATCH', `${path}/${id}`, patch),
  remove: (id) => request('DELETE', `${path}/${id}`),
})

export const users = resource('/users')
export const courseTypes = resource('/course-types')
export const courses = resource('/courses')

// Enrollments are create/delete only.
const { list, create, remove } = resource('/enrollments')
export const enrollments = { list, create, remove }
