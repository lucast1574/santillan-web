<script>
  import Page from '../../../servicios/[slug]/+page.svelte';
  let { data } = $props();
</script>

<Page {data} />
