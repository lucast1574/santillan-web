<script>
  import { DollarSign } from '@lucide/svelte';
  import { onMount } from 'svelte';

  let { slug, eager, compact = false } = $props();
  let frame;
  let visible = $state(false);
  const charts = ['neurafunded', 'fundedhero', 'fundedhero-futures', 'umbral'];

  onMount(() => {
    const observer = new IntersectionObserver(([entry]) => visible = entry.isIntersecting);
    observer.observe(frame);
    return () => observer.disconnect();
  });
</script>

<div bind:this={frame} class={['preview', { visible, compact, 'scroll-in': !compact }]} data-project={slug} aria-hidden="true">
  {#if slug === 'contahub'}
    <div class="balance">
      {#each [1, 2, 3, 4, 5] as bar}
        <span>
          {#if bar === 5}<DollarSign size={compact ? 15 : 19} />{/if}
        </span>
      {/each}
    </div>
  {:else if charts.includes(slug)}
    <svg viewBox="0 0 300 100" preserveAspectRatio="none">
      <path d="M-6 82 28 66 52 72 83 40 105 54 128 36 162 65 184 55 206 65 240 22 267 36 310 5" pathLength="100" />
    </svg>
  {/if}
  <div class="mark">
    <img src={slug === 'nexode' ? '/iconos/nexo.webp' : '/iconos/' + slug + '.png'} alt="" loading={eager ? 'eager' : 'lazy'} />
  </div>
</div>

<style>
  .preview {
    --motion: sant-sway 5s;
    position:relative; isolation:isolate; display:grid; place-items:center; overflow:hidden;
    border-radius:14px; aspect-ratio:1.8; background:#f3f6fb;
  }
  .preview.compact { aspect-ratio:auto; height:100%; border-radius:0; padding-bottom:43%; }
  .preview.compact .mark { width:27%; }
  .compact::before, .compact::after { margin-bottom:43%; }
  .mark { width:clamp(56px,26%,80px); z-index:1; }
  img { width:100%; border-radius:18%; }
  .preview::before, .preview::after { position:absolute; pointer-events:none; }
  [data-project="nexode"] { background:#092420; --motion: sant-leap 4s; }
  [data-project="nexode"] .mark { width:32%; }
  [data-project="nexode"]::before, [data-project="mapora"]::before {
    content:""; width:23%; height:5%; bottom:12%; border-radius:50%; background:#001e1870;
    --effect: sant-shadow 4s ease-in-out;
  }
  [data-project="nexode"]::before { background:#010f0d; }
  [data-project="contahub"] {
    background:radial-gradient(ellipse at 28% 65%,#13666380,transparent 68%),linear-gradient(125deg,#112f39,#0b1722);
    --motion:sant-balance-lift 5s;
  }
  [data-project="contahub"] .mark { grid-area:1/1; justify-self:start; margin-left:17%; }
  .balance {
    grid-area:1/1; justify-self:end; margin-right:16%; width:32%; aspect-ratio:1.9;
    display:flex; align-items:end; justify-content:space-between; color:#91f5d5;
  }
  .balance span {
    position:relative; width:15%; border-radius:3px 3px 1px 1px; transform-origin:bottom;
    background:linear-gradient(#57cfb9,#1c706e);
  }
  .balance span:nth-child(1) { height:32%; }
  .balance span:nth-child(2) { height:53%; --delay:.14s; }
  .balance span:nth-child(3) { height:44%; --delay:.28s; }
  .balance span:nth-child(4) { height:72%; --delay:.42s; }
  .balance span:last-child { height:100%; background:linear-gradient(#abffe1,#37b89c); }
  .balance :global(svg) { position:absolute; bottom:calc(100% + 4px); left:50%; translate:-50% 0; }
  [data-project="pearpetuals"] { background:#101410; --motion:sant-balance-lift 5s; }
  [data-project="pearpetuals"]::before {
    content:""; width:100%; height:68%; opacity:.65;
    background:url('/iconos/pearpetuals-candles.svg') center/100% 100% no-repeat;
  }
  @media (prefers-reduced-motion:no-preference) {
    .visible[data-project="pearpetuals"]::before { animation:reveal-candles 1.6s ease-out; }
    @keyframes reveal-candles { from { clip-path:inset(0 100% 0 0); } to { clip-path:inset(0); } }
  }
  [data-project="alternative"] {
    background:linear-gradient(130deg,#19191b 54%,#ff6527 54%);
    --motion:sant-balance-lift 4s;
  }
  [data-project="alternative"]::before {
    content:""; inset:0 -55%; transform:skewX(-40deg);
    background:repeating-linear-gradient(90deg,transparent 0 19px,#ffffff30 19px 21px);
    --effect:sant-stripes 4s linear;
  }
  [data-project="cateyes"] { background:#f7e9e5; --motion: sant-guard 4.6s; }
  [data-project="cateyes"] img { border-radius:50%; }
  [data-project="cateyes"]::before {
    content:""; width:43%; aspect-ratio:1; border-radius:50%; border:1px solid #69203a40;
    background:repeating-conic-gradient(#81294742 0deg 1deg,transparent 1deg 6deg);
    mask:radial-gradient(closest-side,transparent 72%,black 100%); --effect: sant-spin 36s linear;
  }
  [data-project="harkai"] { background:#021931; --motion: sant-guard 3.8s; }
  [data-project="harkai"]::before, [data-project="harkai"]::after {
    content:""; width:33%; aspect-ratio:1; border-radius:50%; border:1px solid #59e692;
    opacity:0; --effect: sant-signal 3.8s ease-out;
  }
  [data-project="harkai"]::after { --effect: sant-signal 3.8s .7s ease-out; }
  [data-project="save-the-date"] { background:#fcf6ef; --motion: sant-bloom 24s; }
  [data-project="save-the-date"] .mark { width:34%; }
  [data-project="save-the-date"]::before {
    content:""; width:49%; aspect-ratio:1; border:1px dashed #b36d4a60; border-radius:50%; --effect: sant-spin 45s linear reverse;
  }
  [data-project="mapora"] { background:#dcf2de; --motion: sant-pin 4s; }
  [data-project="mapora"]::before { --effect: sant-shadow 4s -2s ease-in-out; }
  [data-project="mapora"]::after {
    content:""; width:24%; height:9%; bottom:10%; border:1px solid #165a4a; border-radius:50%;
    opacity:0; --effect: sant-signal 4s 1.8s ease-out;
  }
  [data-project="leasy-ops"] { background:#d5e4ff; --motion: sant-drive 5s; }
  [data-project="leasy-ops"]::before {
    content:""; inset:32% -50%; border-block:1px solid #6b93dc4d; rotate:-12deg;
    background:repeating-linear-gradient(90deg,#fff9 0 14px, transparent 14px 28px) center/100% 3px no-repeat;
    --effect: sant-road 1.4s linear;
  }
  [data-project="bespire"] { background:#dbf4c4; --motion: sant-sway 5.6s; }
  [data-project="bespire"]::before, [data-project="the-date"]::before {
    content:""; width:44%; aspect-ratio:1; border-radius:50%;
    background:radial-gradient(circle at 15% 20%,#087060 0 3%,transparent 3.6%),
      radial-gradient(circle at 88% 70%,#98bd51 0 4%,transparent 4.6%),
      radial-gradient(circle at 22% 86%,#fff 0 4%,transparent 4.6%);
    --effect: sant-spin 12s linear;
  }
  [data-project="sheeplink"] { background:#d6fff1; --motion: sant-leap 5.4s; }
  [data-project="the-date"] { background:#fff9ee; --motion: sant-party 3.6s; }
  [data-project="the-date"]::before { filter:hue-rotate(165deg); --effect: sant-spin 8s linear reverse; }
  [data-project="vidrios-veca"] { background:#232440; --motion: sant-guard 5s; }
  [data-project="vidrios-veca"]::after, [data-project="api-sunat"]::after {
    content:""; inset:-20% 33%; z-index:2; background:linear-gradient(100deg,transparent,#ffffff42,transparent);
    transform:skewX(-15deg); --effect: sant-shine 4s ease-in-out;
  }
  [data-project="vitruko"] { background:#e3eadb; --motion: sant-sway 4.4s; }
  [data-project="vitruko"]::after {
    content:""; width:48%; height:2px; z-index:2; background:#67bd7c; opacity:0; --effect: sant-scan 3.6s ease-in-out;
  }
  [data-project="api-sunat"] { background:#fff; --motion: sant-pin 5.3s; }
  [data-project="umbral"] { color:#20896c; --motion: sant-guard 4.6s; }
  [data-project="neurafunded"] { background:#171644; color:#49dafa; --motion: sant-sway 6s; }
  [data-project="fundedhero"] { background:#fcda69; color:#604604; --motion: sant-guard 4s; }
  [data-project="fundedhero-futures"] { background:#101010; color:#ffdb6e; --motion: sant-sway 4.8s; }
  .preview > svg { position:absolute; width:100%; height:64%; fill:none; stroke:currentColor; stroke-width:1.6; opacity:.38; }

  @media (prefers-reduced-motion:no-preference) {
    .visible .balance span:not(:last-child) { animation:balance-bars 4s var(--delay,0s) ease-in-out infinite; }
    @keyframes balance-bars { 0%,70%,100% { transform:scaleY(1); } 35% { transform:scaleY(.52); } }
    @keyframes -global-sant-stripes { to { translate:21px 0; } }
    @keyframes -global-sant-balance-lift { 50% { translate:0 -4px; } }
    .visible .mark { animation:var(--motion) ease-in-out infinite; }
    .visible::before, .visible::after { animation:var(--effect, none) infinite; }
    .visible > svg path { stroke-dasharray:100; animation:sant-chart 6s ease-in-out infinite; }
    img { transition:transform .35s ease-out; }
    :global(.work:is(:hover,:focus-visible)) img { transform:scale(1.13); }
    @keyframes -global-sant-leap {
      0%,100% { transform:translateY(4%) rotate(-5deg); }
      40% { transform:translateY(-15%) rotate(9deg); }
      72% { transform:translateY(7%) scale(1.05,.96); }
    }
    @keyframes -global-sant-guard { 50% { transform:translateY(-7%) scale(1.09); } }
    @keyframes -global-sant-sway { 0%,100% { transform:translate(-5%,4%) rotate(-5deg); } 50% { transform:translate(5%,-6%) rotate(5deg); } }
    @keyframes -global-sant-shadow { 45% { scale:.65; opacity:.55; } }
    @keyframes -global-sant-pin { 0%,100% { translate:0 -10%; } 45% { translate:0 10%; } 58% { translate:0 3%; } 66% { translate:0 6%; } }
    @keyframes -global-sant-drive { 0%,100% { translate:-22% 5%; } 50% { translate:22% -5%; } }
    @keyframes -global-sant-road { to { transform:translateX(-56px); } }
    @keyframes -global-sant-party { 0%,100% { rotate:-6deg; } 38% { rotate:9deg; scale:1.12; } 55% { rotate:-9deg; } 70% { rotate:5deg; } }
    @keyframes -global-sant-spin { to { rotate:1turn; } }
    @keyframes -global-sant-bloom { 50% { scale:1.15; } to { rotate:1turn; } }
    @keyframes -global-sant-signal { 0% { scale:.9; opacity:0; } 15% { opacity:.65; } 90%,100% { scale:2.3; opacity:0; } }
    @keyframes -global-sant-shine { 0%,20% { translate:-230% 0; } 80%,100% { translate:230% 0; } }
    @keyframes -global-sant-scan { 0%,100% { translate:0 -44px; } 20%,70% { opacity:1; } 50% { translate:0 44px; } }
    @keyframes -global-sant-chart { 0% { stroke-dashoffset:100; } 45%,60% { stroke-dashoffset:0; } 100% { stroke-dashoffset:-100; } }
  }
</style>
