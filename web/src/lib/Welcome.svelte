<script>
  import { onMount } from 'svelte';
  import { prefersReducedMotion } from 'svelte/motion';

  let showing = $state(false);
  onMount(() => {
    if (location.hash || prefersReducedMotion.current || window.scrollY) return;
    try {
      if (sessionStorage.getItem('welcomed')) return;
      sessionStorage.setItem('welcomed', 'yes');
    } catch {
      return;
    }
    showing = true;
    const finish = () => showing = false;
    const timer = setTimeout(finish, 1500);
    window.addEventListener('keydown', finish);
    window.addEventListener('pointerdown', finish);
    window.addEventListener('scroll', finish);
    return () => {
      clearTimeout(timer);
      window.removeEventListener('keydown', finish);
      window.removeEventListener('pointerdown', finish);
      window.removeEventListener('scroll', finish);
    };
  });
</script>

{#if showing && !prefersReducedMotion.current}
  <div class="boot" aria-hidden="true">
    <div class="grid justify-items-center gap-5">
      <img src="/marca.svg" width="248" height="53" alt="" />
      <div class="track"></div>
    </div>
  </div>
{/if}

<style>
  .boot { pointer-events:none; position:fixed; inset:0; z-index:50; display:grid; place-items:center; background:var(--color-paper); animation:open 1.45s ease-in-out both; }
  img { animation:write .72s cubic-bezier(.22,.76,.22,1) both; }
  .track { width:100%; height:3px; background:var(--color-line); }
  .track::before { content:""; display:block; background:var(--color-mint); height:100%; transform-origin:left; animation:load 1s ease-in-out both; }
  @keyframes load { from { transform:scaleX(0); } }
  @keyframes write { from { clip-path:inset(0 82% 0 0); translate:100px 0; } 36% { clip-path:inset(0 82% 0 0); } to { clip-path:inset(0); translate:0; } }
  @keyframes open { 0%,66% { clip-path:inset(0); } 100% { clip-path:inset(0 0 100%); } }
</style>
