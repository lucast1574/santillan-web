<script>
  import { prefersReducedMotion } from 'svelte/motion';

  let face;
  let visible = $state(false);

  $effect(() => {
    const observer = new IntersectionObserver(([entry]) => visible = entry.isIntersecting);
    observer.observe(face);
    return () => observer.disconnect();
  });

  $effect(() => {
    if (!visible || prefersReducedMotion.current) return;

    const owl = face;
    let returnTimer;
    function follow({ clientX, clientY, pointerType }) {
      clearTimeout(returnTimer);
      if (pointerType === 'touch') returnTimer = setTimeout(reset, 1200);
      const bounds = owl.getBoundingClientRect();
      const dx = clientX - (bounds.left + bounds.width / 2);
      const dy = clientY - (bounds.top + bounds.height * .4);
      const distance = Math.max(75, Math.hypot(dx, dy));
      owl.style.setProperty('--x', 6 * dx / distance + 'px');
      owl.style.setProperty('--y', 6 * dy / distance + 'px');
      owl.style.setProperty('--tilt', 5 * dx / distance + 'deg');
    }

    function reset(event) {
      if (event?.pointerType === 'touch') return;
      clearTimeout(returnTimer);
      owl.style.removeProperty('--x');
      owl.style.removeProperty('--y');
      owl.style.removeProperty('--tilt');
    }

    window.addEventListener('pointermove', follow, { passive: true });
    window.addEventListener('pointerdown', follow);
    document.addEventListener('pointerleave', reset);
    return () => {
      window.removeEventListener('pointermove', follow);
      window.removeEventListener('pointerdown', follow);
      document.removeEventListener('pointerleave', reset);
      reset();
    };
  });
</script>

<svg bind:this={face} class={{ visible }} viewBox="-12 0 124 126" fill="#77f3ce" aria-hidden="true">
  <path fill="#20ac98" d="M18 60Q-6 118 50 118T82 60Z"/>
  <ellipse fill="#b2ffe8" cx="50" cy="89" rx="29" ry="27"/>
  <g fill="#108477" stroke="#77f3ce" stroke-width="2">
    <path d="M19 53Q-2 66 7 109Q31 102 31 73Z"/>
    <path d="M81 53Q102 66 93 109Q69 102 69 73Z"/>
  </g>
  <path d="m41 98 9 5 9-5" fill="none" stroke="#42c9ab" stroke-width="4" stroke-linecap="round"/>
  <path stroke="#ffbf73" stroke-width="6" stroke-linecap="round" d="M29 114v7m7-7v7m7-7v7m14-7v7m7-7v7m7-7v7"/>
  <g class="head">
    <path d="M4 10 30 20Q50 13 70 20L96 10 90 40Q98 78 50 96 2 78 10 40Z"/>
    <path fill="#080f18" d="M50 41C23 16 1 55 26 68Q42 75 50 57 58 75 74 68C99 55 77 16 50 41Z"/>
    <path fill="#ed904c" d="M43 73 50 68 57 73 50 82Z"/>
    <path fill="#ffd38a" d="M43 73 50 68 57 73Z"/>
    <g class="eyes">
      {#each [33, 67] as x}
        <g class="pupil">
          <circle cx={x} cy="51" r="9"/>
          <circle cx={x} cy="51" r="4.8" fill="#081928"/>
          <circle cx={x-2} cy="48" r="2" fill="white"/>
        </g>
      {/each}
    </g>
  </g>
</svg>

<style>
  svg { width:100%; overflow:visible; }
  @media(prefers-reduced-motion:no-preference) {
    .visible .head { transform-origin:50px 78px; rotate:var(--tilt,0deg); transition:rotate .38s ease-out; animation:bob 5s ease-in-out infinite; }
    .visible .pupil { translate:var(--x,0px) var(--y,0px); transition:translate .13s ease-out; }
    .visible .eyes { transform-origin:50px 51px; animation:blink 8.3s ease-in-out infinite; }
    @keyframes blink {
      0%,20%,22%,63%,65%,67%,69%,100% { transform:scaleY(1); }
      21%,64%,68% { transform:scaleY(.06); }
    }
    @keyframes bob { 50% { translate:0 2px; } }
  }
</style>
