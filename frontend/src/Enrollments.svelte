<script>
  import { enrollments, users, courses } from './api.js'
  import { Loader } from './resource.svelte.js'
  import ErrorBanner from './ErrorBanner.svelte'
  import { input, btnPrimary, btnDanger, card } from './ui.js'

  const blank = () => ({ user_id: '', course_id: '' })

  let list = $state([])
  let userList = $state([])
  let courseList = $state([])
  let form = $state(blank())

  const userNames = $derived(new Map(userList.map((user) => [user.id, user.name])))
  const courseNames = $derived(new Map(courseList.map((course) => [course.id, course.name])))
  const userName = (id) => userNames.get(id) ?? '?'
  const courseName = (id) => courseNames.get(id) ?? '?'

  // Users and courses change on their own tabs, so mutations refetch enrollments only.
  const loader = new Loader(
    async () => {
      ;[list, userList, courseList] = await Promise.all([enrollments.list(), users.list(), courses.list()])
    },
    async () => {
      list = await enrollments.list()
    },
  )

  const create = (e) => {
    e.preventDefault()
    loader.run(async () => {
      await enrollments.create({ user_id: Number(form.user_id), course_id: Number(form.course_id) })
      form = blank()
    })
  }

  const remove = (enrollment) =>
    confirm(`Unenroll ${userName(enrollment.user_id)} from ${courseName(enrollment.course_id)}?`) &&
    loader.run(() => enrollments.remove(enrollment.id))
</script>

<section>
  <ErrorBanner message={loader.error} />

  <form onsubmit={create} class="{card} mb-8 grid gap-3 p-4 sm:grid-cols-3">
    <select class={input} bind:value={form.user_id} required>
      <option value="" disabled>User…</option>
      {#each userList as user (user.id)}
        <option value={user.id}>{user.name}</option>
      {/each}
    </select>
    <select class={input} bind:value={form.course_id} required>
      <option value="" disabled>Course…</option>
      {#each courseList as course (course.id)}
        <option value={course.id}>{course.name}</option>
      {/each}
    </select>
    <button class={btnPrimary}>Enroll</button>
  </form>

  {#if loader.loading}
    <p class="text-sm text-slate-500">Loading…</p>
  {:else if userList.length === 0 || courseList.length === 0}
    <p class="text-sm text-slate-500">Create at least one user and one course first.</p>
  {:else if list.length === 0}
    <p class="text-sm text-slate-500">No enrollments yet. Enroll someone above.</p>
  {:else}
    <ul class="{card} divide-y divide-slate-200">
      {#each list as enrollment (enrollment.id)}
        <li class="flex flex-wrap items-center gap-3 p-4">
          <p class="min-w-0 flex-1 truncate">
            <span class="font-medium">{userName(enrollment.user_id)}</span>
            <span class="text-slate-400"> → </span>
            <span class="font-medium">{courseName(enrollment.course_id)}</span>
          </p>
          <button class={btnDanger} onclick={() => remove(enrollment)}>Unenroll</button>
        </li>
      {/each}
    </ul>
  {/if}
</section>
