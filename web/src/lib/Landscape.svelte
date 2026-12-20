<script>
  import { onMount } from 'svelte';
  let { compact = false } = $props();
  let canvas;
  let scene;

  onMount(() => {
    const reduced = matchMedia('(prefers-reduced-motion: reduce)');
    const context = canvas.getContext('2d');
    if (!context) return;

    const stars = Array.from({ length: compact ? 48 : 130 }, () => ({
      x: Math.random(), y: Math.random() * .78,
      radius: Math.random() * 1.25 + .35, phase: Math.random() * 6.28
    }));
    let frame;
    let visible = false;
    let last = 0;

    function draw(now) {
      frame = requestAnimationFrame(draw);
      if (now - last < 32) return;
      last = now;
      const t = now / 1000;
      const { width, height } = canvas;
      context.clearRect(0, 0, width, height);
      context.fillStyle = '#cdfff4';
      for (const star of stars) {
        context.globalAlpha = .55 + .4 * Math.sin(t * 1.6 + star.phase);
        context.beginPath();
        context.arc((star.x * width + t * star.radius * 2) % width, star.y * height, star.radius, 0, Math.PI * 2);
        context.fill();
      }
      context.globalAlpha = 1;
      const wave = context.createLinearGradient(0, -height * .28, 0, 0);
      wave.addColorStop(0, 'transparent');
      wave.addColorStop(.76, '#4efcc45c');
      wave.addColorStop(1, 'transparent');
      for (let x = 0; x < width; x += 3) {
        const u = x / width;
        const y = height * (.31 + .13 * Math.sin(6 * u + t * .5) + .035 * Math.cos(17 * u - t * .8));
        context.setTransform(1, 0, -.24, 1, x, y);
        context.fillStyle = wave;
        context.fillRect(0, -height * .28, 3, height * .28);
      }
      context.resetTransform();
    }

    function sync() {
      cancelAnimationFrame(frame);
      if (visible && !reduced.matches && !document.hidden) frame = requestAnimationFrame(draw);
      else context.clearRect(0, 0, canvas.width, canvas.height);
    }
    const observer = new IntersectionObserver(([entry]) => {
      visible = entry.isIntersecting;
      sync();
    });
    observer.observe(scene);
    function move(event) {
      if (compact || !visible || reduced.matches || event.pointerType !== 'mouse') return;
      scene.style.setProperty('--x', (event.clientX / innerWidth - .5) * -22 + 'px');
      scene.style.setProperty('--y', (event.clientY / innerHeight - .5) * -16 + 'px');
    }
    window.addEventListener('pointermove', move);
    document.addEventListener('visibilitychange', sync);
    reduced.addEventListener('change', sync);
    return () => {
      cancelAnimationFrame(frame);
      observer.disconnect();
      reduced.removeEventListener('change', sync);
      document.removeEventListener('visibilitychange', sync);
      window.removeEventListener('pointermove', move);
    };
  });
</script>

<div bind:this={scene} class={['landscape', { compact }]} aria-hidden="true">
  <img src="/aurora.webp" alt="" fetchpriority="high" />
  <div class="meteor"></div>
  <div class="meteor late"></div>
  <canvas bind:this={canvas} width="1440" height={compact ? 400 : 840}></canvas>
</div>

<style>
  .landscape { position:absolute; inset:0; overflow:hidden; z-index:-1; background:#07121d; }
  img, canvas { position:absolute; inset:0; width:100%; height:100%; object-fit:cover; object-position:68% 50%; }
  .landscape::after {
    content:""; position:absolute; inset:0;
    background:linear-gradient(90deg,#040c18df,#040c1866 48%,transparent 82%),linear-gradient(#04091455,transparent 40%,#050e1a22 68%,#080f18);
  }
  .compact::after { background:linear-gradient(90deg,#050c19e0,#050c1933),linear-gradient(#020919aa,transparent); }
  @media (prefers-reduced-motion:no-preference) {
    .meteor {
      position:absolute; top:4%; left:85%; width:clamp(80px,12vw,220px); height:2px;
      background:linear-gradient(90deg,#f2ffff,#77f3ce80 24%,transparent);
      rotate:-30deg; opacity:0; animation:shoot 9s linear infinite;
    }
    .late { left:60%; top:8%; animation-delay:4s; animation-duration:13s; }
    @keyframes shoot {
      2% { opacity:0; transform:translateX(0) scaleX(.1); }
      5% { opacity:1; transform:translateX(-10vw); }
      13%,100% { opacity:0; transform:translateX(-38vw) scaleX(.3); }
    }
    img { animation:breathe 18s ease-in-out infinite alternate; translate:var(--x,0px) var(--y,0px); transition:translate 1.2s ease-out; }
    @keyframes breathe { from { transform:scale(1.035); } to { transform:scale(1.14) translateX(-2%); } }
  }
  @media(max-width:700px) {
    .landscape:not(.compact)::after { background:linear-gradient(#050c19b0,transparent 24%,#050c19d1 47%,#080f18); }
  }
</style>
