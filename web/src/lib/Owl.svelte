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
      const dy = clientY - (bounds.top + bounds.height * .33);
      const distance = Math.max(75, Math.hypot(dx, dy));
      owl.style.setProperty('--x', 3 * dx / distance + 'px');
      owl.style.setProperty('--y', 3 * dy / distance + 'px');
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
  <path fill="#21988e" d="M30 93 50 127 70 93Z"/>
  <path fill="#55d5b8" d="M15 44C9 92 22 109 50 116 78 109 91 92 85 44Z"/>
  <path fill="#d7fff1" d="M28 56Q25 96 50 109 75 96 72 56Z"/>
  <path fill="none" stroke="#49b9a5" stroke-width="4" stroke-linecap="round" d="m39 79 11 6 11-6m-18 13 7 4 7-4"/>
  <g fill="#16877e">
    <path d="M20 47Q1 67 18 105 35 85 30 59Z"/>
    <path class="wing" d="M80 47Q99 67 82 105 65 85 70 59Z"/>
  </g>
  <g class="head">
    <path d="M6 5 31 15Q50 9 69 15L94 5 88 32Q93 60 50 73 7 60 12 32Z"/>
    <path fill="#edfff4" d="M50 36C32 16 11 26 20 45Q26 57 50 62 74 57 80 45C89 26 68 16 50 36Z"/>
    <path fill="#ffb75c" d="M42 54 50 50 58 54 50 64Z"/>
    <g class="eyes">
      {#each [33, 67] as x}
        <g class="pupil">
          <circle cx={x} cy="41" r="7.5" fill="#112939"/>
          <circle cx={x-2} cy="39" r="2.4" fill="white"/>
        </g>
      {/each}
    </g>
  </g>
</svg>

<style>
  svg { width:100%; overflow:visible; }
  @media(prefers-reduced-motion:no-preference) {
    .visible .wing { transform-origin:80px 59px; animation:wave 1.25s 1.3s ease-in-out; }
    @keyframes wave { 30%,65% { rotate:-112deg; } 48%,82% { rotate:-70deg; } }
    .visible .head { transform-origin:50px 62px; rotate:var(--tilt,0deg); transition:rotate .38s ease-out; animation:bob 5s ease-in-out infinite; }
    .visible .pupil { translate:var(--x,0px) var(--y,0px); transition:translate .13s ease-out; }
    .visible .eyes { transform-origin:50px 41px; animation:blink 8.3s ease-in-out infinite; }
    @keyframes blink {
      0%,20%,22%,63%,65%,67%,69%,100% { transform:scaleY(1); }
      21%,64%,68% { transform:scaleY(.06); }
    }
    @keyframes bob { 50% { translate:0 2px; } }
  }
</style>
