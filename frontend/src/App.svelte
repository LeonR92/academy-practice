<script>
  import { users } from './api.js'

  let list = $state([])
  let error = $state('')
  let loading = $state(true)

  let form = $state({ name: '', email: '', dob: '' })
  let editingId = $state(null)
  let draft = $state({ name: '', email: '', dob: '' })

  const input =
    'rounded-md border border-slate-300 bg-white px-3 py-1.5 text-sm outline-none focus:border-indigo-500 focus:ring-2 focus:ring-indigo-200'
  const btn = 'rounded-md px-3 py-1.5 text-sm font-medium transition disabled:opacity-50'

  // Run an API call, show any error, then refresh the list.
  async function run(fn) {
    error = ''
    try {
      await fn()
      list = await users.list()
    } catch (e) {
      error = e.message
    }
  }

  async function load() {
    loading = true
    await run(async () => {})
    loading = false
  }
  load()

  const create = (e) => {
    e.preventDefault()
    run(async () => {
      await users.create({ ...form })
      form = { name: '', email: '', dob: '' }
    })
  }

  function startEdit(u) {
    editingId = u.id
    draft = { name: u.name, email: u.email, dob: u.dob }
  }

  const saveEdit = (id) =>
    run(async () => {
      await users.update(id, { ...draft })
      editingId = null
    })

  const toggleActive = (u) => run(() => users.update(u.id, { is_active: !u.is_active }))

  const remove = (u) => confirm(`Delete ${u.name}?`) && run(() => users.remove(u.id))
</script>

<main class="mx-auto max-w-3xl p-6">
  <h1 class="mb-6 text-2xl font-semibold">Users</h1>

  {#if error}
    <div class="mb-4 rounded-md border border-red-200 bg-red-50 px-4 py-2 text-sm text-red-700" role="alert">
      {error}
    </div>
  {/if}

  <form onsubmit={create} class="mb-8 grid gap-3 rounded-lg border border-slate-200 bg-white p-4 shadow-sm sm:grid-cols-4">
    <input class={input} placeholder="Name" bind:value={form.name} required />
    <input class={input} type="email" placeholder="Email" bind:value={form.email} required />
    <input class={input} type="date" bind:value={form.dob} />
    <button class="{btn} bg-indigo-600 text-white hover:bg-indigo-700">Add user</button>
  </form>

  {#if loading}
    <p class="text-sm text-slate-500">Loading…</p>
  {:else if list.length === 0}
    <p class="text-sm text-slate-500">No users yet. Add one above.</p>
  {:else}
    <ul class="divide-y divide-slate-200 rounded-lg border border-slate-200 bg-white shadow-sm">
      {#each list as u (u.id)}
        <li class="flex flex-wrap items-center gap-3 p-4">
          {#if editingId === u.id}
            <input class="{input} w-36" bind:value={draft.name} />
            <input class="{input} w-52" type="email" bind:value={draft.email} />
            <input class="{input} w-40" type="date" bind:value={draft.dob} />
            <div class="ml-auto flex gap-2">
              <button class="{btn} bg-indigo-600 text-white hover:bg-indigo-700" onclick={() => saveEdit(u.id)}>Save</button>
              <button class="{btn} border border-slate-300 hover:bg-slate-100" onclick={() => (editingId = null)}>Cancel</button>
            </div>
          {:else}
            <div class="min-w-0 flex-1">
              <p class="truncate font-medium {u.is_active ? '' : 'text-slate-400 line-through'}">{u.name}</p>
              <p class="truncate text-sm text-slate-500">{u.email}{u.dob ? ` · ${u.dob}` : ''}</p>
            </div>
            <span class="rounded-full px-2 py-0.5 text-xs {u.is_active ? 'bg-green-100 text-green-700' : 'bg-slate-200 text-slate-600'}">
              {u.is_active ? 'active' : 'inactive'}
            </span>
            <div class="flex gap-2">
              <button class="{btn} border border-slate-300 hover:bg-slate-100" onclick={() => toggleActive(u)}>
                {u.is_active ? 'Deactivate' : 'Activate'}
              </button>
              <button class="{btn} border border-slate-300 hover:bg-slate-100" onclick={() => startEdit(u)}>Edit</button>
              <button class="{btn} border border-red-200 text-red-600 hover:bg-red-50" onclick={() => remove(u)}>Delete</button>
            </div>
          {/if}
        </li>
      {/each}
    </ul>
  {/if}
</main>
