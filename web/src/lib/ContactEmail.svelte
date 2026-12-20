<script>
  import { Mail } from '@lucide/svelte';
  import { company } from './seo.js';

  let { subject = '' } = $props();
  let query = $derived(subject ? '?subject=' + encodeURIComponent(subject) : '');
</script>

<a class="text-link w-fit" href={'mailto:' + company.email + query}>
  <Mail size={18} aria-hidden="true" />{company.email}
</a>
