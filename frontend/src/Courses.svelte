<script>
  import { courses, courseTypes } from './api.js'
  import { Loader } from './resource.svelte.js'
  import ErrorBanner from './ErrorBanner.svelte'
  import { input, btnPrimary, btnGhost, btnDanger, card } from './ui.js'

  const blank = () => ({ name: '', course_type_id: '' })

  let list = $state([])
  let types = $state([])
  let form = $state(blank())
  let editingId = $state(null)
  let draft = $state(blank())

  const typeNames = $derived(new Map(types.map((courseType) => [courseType.id, courseType.description])))

  // Course types only change on their own tab, so mutations refetch courses only.
  const loader = new Loader(
    async () => {
      ;[list, types] = await Promise.all([courses.list(), courseTypes.list()])
    },
    async () => {
      list = await courses.list()
    },
  )

  const create = (e) => {
    e.preventDefault()
    loader.run(async () => {
      await courses.create({ name: form.name, course_type_id: Number(form.course_type_id) })
      form = blank()
    })
  }

  function startEdit(course) {
    editingId = course.id
    draft = { name: course.name, course_type_id: course.course_type_id }
  }

  const saveEdit = (id) =>
    loader.run(async () => {
      await courses.update(id, { name: draft.name, course_type_id: Number(draft.course_type_id) })
      editingId = null
    })

  const remove = (course) => confirm(`Delete "${course.name}"?`) && loader.run(() => courses.remove(course.id))
</script>

<section>
  <ErrorBanner message={loader.error} />

  <form onsubmit={create} class="{card} mb-8 grid gap-3 p-4 sm:grid-cols-3">
    <input class={input} placeholder="Course name" bind:value={form.name} required />
    <select class={input} bind:value={form.course_type_id} required>
      <option value="" disabled>Course type…</option>
      {#each types as courseType (courseType.id)}
        <option value={courseType.id}>{courseType.description}</option>
      {/each}
    </select>
    <button class={btnPrimary}>Add course</button>
  </form>

  {#if loader.loading}
    <p class="text-sm text-slate-500">Loading…</p>
  {:else if types.length === 0}
    <p class="text-sm text-slate-500">Create a course type first, then add courses.</p>
  {:else if list.length === 0}
    <p class="text-sm text-slate-500">No courses yet. Add one above.</p>
  {:else}
    <ul class="{card} divide-y divide-slate-200">
      {#each list as course (course.id)}
        <li class="flex flex-wrap items-center gap-3 p-4">
          {#if editingId === course.id}
            <input class="{input} w-48" bind:value={draft.name} />
            <select class={input} bind:value={draft.course_type_id}>
              {#each types as courseType (courseType.id)}
                <option value={courseType.id}>{courseType.description}</option>
              {/each}
            </select>
            <div class="ml-auto flex gap-2">
              <button class={btnPrimary} onclick={() => saveEdit(course.id)}>Save</button>
              <button class={btnGhost} onclick={() => (editingId = null)}>Cancel</button>
            </div>
          {:else}
            <p class="min-w-0 flex-1 truncate font-medium">{course.name}</p>
            <span class="rounded-full bg-indigo-100 px-2 py-0.5 text-xs text-indigo-700">
              {typeNames.get(course.course_type_id) ?? '?'}
            </span>
            <div class="flex gap-2">
              <button class={btnGhost} onclick={() => startEdit(course)}>Edit</button>
              <button class={btnDanger} onclick={() => remove(course)}>Delete</button>
            </div>
          {/if}
        </li>
      {/each}
    </ul>
  {/if}
</section>
