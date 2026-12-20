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
      owl.style.setProperty('--x', 3.8 * dx / distance + 'px');
      owl.style.setProperty('--y', 3.8 * dy / distance + 'px');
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
  <path stroke="#ffbd68" stroke-width="9" stroke-linecap="round" d="M28 111v6m10-6v6m24-6v6m10-6v6"/>
  <ellipse cx="50" cy="77" rx="44" ry="37" />
  <ellipse cx="50" cy="90" rx="28" ry="22" fill="#fff6df"/>
  <ellipse cx="12" cy="82" rx="12" ry="20" fill="#37c7a6" transform="rotate(18 12 82)"/>
  <ellipse class="wing" cx="88" cy="82" rx="12" ry="20" fill="#37c7a6"/>
  <g class="head">
    <path d="M4 41Q-3 3 8 9L30 18Q50 12 70 18L92 9Q103 3 96 41C112 102-12 102 4 41Z"/>
    <path fill="#fff6df" d="M50 38C19 5-12 67 32 75Q50 83 68 75C112 67 81 5 50 38Z"/>
    <path fill="#ffac49" d="M42 60Q50 54 58 60Q50 77 42 60Z"/>
    <g fill="#ff9784"><ellipse cx="19" cy="62" rx="6" ry="3"/><ellipse cx="81" cy="62" rx="6" ry="3"/></g>
    <g class="eyes">
      {#each [31, 69] as x}
        <g class="pupil">
          <ellipse cx={x} cy="49" rx="8" ry="10" fill="#192734"/>
          <circle cx={x-2} cy="46" r="3" fill="white"/>
        </g>
      {/each}
    </g>
  </g>
</svg>

<style>
  svg { width:100%; overflow:visible; }
  @media(prefers-reduced-motion:no-preference) {
    .visible .wing { transform-origin:86px 71px; animation:wave 1.25s 1.3s ease-in-out; }
    @keyframes wave { 30%,65% { rotate:-112deg; } 48%,82% { rotate:-70deg; } }
    .visible .head { transform-origin:50px 78px; rotate:var(--tilt,0deg); transition:rotate .38s ease-out; animation:bob 5s ease-in-out infinite; }
    .visible .pupil { translate:var(--x,0px) var(--y,0px); transition:translate .13s ease-out; }
    .visible .eyes { transform-origin:50px 49px; animation:blink 8.3s ease-in-out infinite; }
    @keyframes blink {
      0%,20%,22%,63%,65%,67%,69%,100% { transform:scaleY(1); }
      21%,64%,68% { transform:scaleY(.06); }
    }
    @keyframes bob { 50% { translate:0 2px; } }
  }
</style>
