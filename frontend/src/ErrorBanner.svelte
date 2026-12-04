<script>
  let { message } = $props()
</script>

{#if message}
  <div class="mb-4 rounded-md border border-red-200 bg-red-50 px-4 py-2 text-sm text-red-700" role="alert">
    {message}
  </div>
{/if}
