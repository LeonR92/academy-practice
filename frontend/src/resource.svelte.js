// Shared load/run/error state for the CRUD pages.
//
//   load   fetches everything the page shows (runs once, on mount)
//   reload refetches only what a mutation can change (defaults to load)
export class Loader {
  error = $state('')
  loading = $state(true)
  #load
  #reload

  constructor(load, reload = load) {
    this.#load = load
    this.#reload = reload
    this.#attempt(load).then(() => (this.loading = false))
  }

  async #attempt(fn) {
    this.error = ''
    try {
      await fn()
    } catch (e) {
      this.error = e.message
    }
  }

  // Run a mutation, then refresh. Skips the refresh if the mutation failed.
  run = (mutation) =>
    this.#attempt(async () => {
      await mutation()
      await this.#reload()
    })
}
