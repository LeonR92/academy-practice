<script>
  import { courseTypes } from './api.js'
  import { Loader } from './resource.svelte.js'
  import ErrorBanner from './ErrorBanner.svelte'
  import { input, btnPrimary, btnGhost, btnDanger, card } from './ui.js'

  let list = $state([])
  let description = $state('')
  let editingId = $state(null)
  let draft = $state('')

  const loader = new Loader(async () => {
    list = await courseTypes.list()
  })

  const create = (e) => {
    e.preventDefault()
    loader.run(async () => {
      await courseTypes.create({ description })
      description = ''
    })
  }

  function startEdit(courseType) {
    editingId = courseType.id
    draft = courseType.description
  }

  const saveEdit = (id) =>
    loader.run(async () => {
      await courseTypes.update(id, { description: draft })
      editingId = null
    })

  const remove = (courseType) =>
    confirm(`Delete "${courseType.description}"?`) && loader.run(() => courseTypes.remove(courseType.id))
</script>

<section>
  <ErrorBanner message={loader.error} />

  <form onsubmit={create} class="{card} mb-8 flex gap-3 p-4">
    <input class="{input} flex-1" placeholder="Description (e.g. Workshop)" bind:value={description} required />
    <button class={btnPrimary}>Add course type</button>
  </form>

  {#if loader.loading}
    <p class="text-sm text-slate-500">Loading…</p>
  {:else if list.length === 0}
    <p class="text-sm text-slate-500">No course types yet. Add one above.</p>
  {:else}
    <ul class="{card} divide-y divide-slate-200">
      {#each list as courseType (courseType.id)}
        <li class="flex flex-wrap items-center gap-3 p-4">
          {#if editingId === courseType.id}
            <input class="{input} flex-1" bind:value={draft} />
            <div class="ml-auto flex gap-2">
              <button class={btnPrimary} onclick={() => saveEdit(courseType.id)}>Save</button>
              <button class={btnGhost} onclick={() => (editingId = null)}>Cancel</button>
            </div>
          {:else}
            <p class="min-w-0 flex-1 truncate font-medium">{courseType.description}</p>
            <div class="flex gap-2">
              <button class={btnGhost} onclick={() => startEdit(courseType)}>Edit</button>
              <button class={btnDanger} onclick={() => remove(courseType)}>Delete</button>
            </div>
          {/if}
        </li>
      {/each}
    </ul>
  {/if}
</section>
