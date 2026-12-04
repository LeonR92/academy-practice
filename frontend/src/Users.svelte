<script>
  import { users } from './api.js'
  import { Loader } from './resource.svelte.js'
  import ErrorBanner from './ErrorBanner.svelte'
  import { input, btnPrimary, btnGhost, btnDanger, card } from './ui.js'

  const blank = () => ({ name: '', email: '', dob: '' })

  let list = $state([])
  let form = $state(blank())
  let editingId = $state(null)
  let draft = $state(blank())

  const loader = new Loader(async () => {
    list = await users.list()
  })

  const create = (e) => {
    e.preventDefault()
    loader.run(async () => {
      await users.create(form)
      form = blank()
    })
  }

  function startEdit(user) {
    editingId = user.id
    draft = { name: user.name, email: user.email, dob: user.dob }
  }

  const saveEdit = (id) =>
    loader.run(async () => {
      await users.update(id, draft)
      editingId = null
    })

  const toggleActive = (user) => loader.run(() => users.update(user.id, { is_active: !user.is_active }))

  const remove = (user) => confirm(`Delete ${user.name}?`) && loader.run(() => users.remove(user.id))
</script>

<section>
  <ErrorBanner message={loader.error} />

  <form onsubmit={create} class="{card} mb-8 grid gap-3 p-4 sm:grid-cols-4">
    <input class={input} placeholder="Name" bind:value={form.name} required />
    <input class={input} type="email" placeholder="Email" bind:value={form.email} required />
    <input class={input} type="date" bind:value={form.dob} />
    <button class={btnPrimary}>Add user</button>
  </form>

  {#if loader.loading}
    <p class="text-sm text-slate-500">Loading…</p>
  {:else if list.length === 0}
    <p class="text-sm text-slate-500">No users yet. Add one above.</p>
  {:else}
    <ul class="{card} divide-y divide-slate-200">
      {#each list as user (user.id)}
        <li class="flex flex-wrap items-center gap-3 p-4">
          {#if editingId === user.id}
            <input class="{input} w-36" bind:value={draft.name} />
            <input class="{input} w-52" type="email" bind:value={draft.email} />
            <input class="{input} w-40" type="date" bind:value={draft.dob} />
            <div class="ml-auto flex gap-2">
              <button class={btnPrimary} onclick={() => saveEdit(user.id)}>Save</button>
              <button class={btnGhost} onclick={() => (editingId = null)}>Cancel</button>
            </div>
          {:else}
            <div class="min-w-0 flex-1">
              <p class="truncate font-medium {user.is_active ? '' : 'text-slate-400 line-through'}">{user.name}</p>
              <p class="truncate text-sm text-slate-500">{user.email}{user.dob ? ` · ${user.dob}` : ''}</p>
            </div>
            <span class="rounded-full px-2 py-0.5 text-xs {user.is_active ? 'bg-green-100 text-green-700' : 'bg-slate-200 text-slate-600'}">
              {user.is_active ? 'active' : 'inactive'}
            </span>
            <div class="flex gap-2">
              <button class={btnGhost} onclick={() => toggleActive(user)}>
                {user.is_active ? 'Deactivate' : 'Activate'}
              </button>
              <button class={btnGhost} onclick={() => startEdit(user)}>Edit</button>
              <button class={btnDanger} onclick={() => remove(user)}>Delete</button>
            </div>
          {/if}
        </li>
      {/each}
    </ul>
  {/if}
</section>
