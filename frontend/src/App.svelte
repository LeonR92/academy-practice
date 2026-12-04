<script>
  import Users from './Users.svelte'
  import Courses from './Courses.svelte'
  import CourseTypes from './CourseTypes.svelte'
  import Enrollments from './Enrollments.svelte'

  const tabs = [
    { id: 'courses', label: 'Courses', component: Courses },
    { id: 'course-types', label: 'Course types', component: CourseTypes },
    { id: 'enrollments', label: 'Enrollments', component: Enrollments },
    { id: 'users', label: 'Users', component: Users },
  ]

  // Tab lives in the URL hash so reloads and links keep it.
  const fromHash = () => tabs.find((tab) => tab.id === location.hash.slice(1)) ?? tabs[0]
  let active = $state(fromHash())
  const Active = $derived(active.component)
</script>

<svelte:window onhashchange={() => (active = fromHash())} />

<main class="mx-auto max-w-3xl p-6">
  <h1 class="mb-4 text-2xl font-semibold">Academy</h1>

  <nav class="mb-6 flex gap-1 border-b border-slate-200">
    {#each tabs as tab (tab.id)}
      <a
        href="#{tab.id}"
        class="-mb-px border-b-2 px-4 py-2 text-sm font-medium {active.id === tab.id
          ? 'border-indigo-600 text-indigo-700'
          : 'border-transparent text-slate-500 hover:text-slate-800'}"
      >
        {tab.label}
      </a>
    {/each}
  </nav>

  {#key active.id}
    <Active />
  {/key}
</main>
