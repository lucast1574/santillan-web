<script>
  import { onMount } from 'svelte';
  import { FolderOpen, Layers, Terminal, UserRound, Send, X, CornerDownLeft, Clock3 } from '@lucide/svelte';
  import Brand from './Brand.svelte';
  import ProjectLink from './ProjectLink.svelte';
  import Services from './Services.svelte';
  import Founder from './Founder.svelte';
  import Owl from './Owl.svelte';
  import Landscape from './Landscape.svelte';
  import Arrow from './Arrow.svelte';
  import projects from './work.json';

  const apps = [
    { name: 'Proyectos', icon: FolderOpen },
    { name: 'Servicios', icon: Layers },
    { name: 'Terminal', icon: Terminal },
    { name: 'Fundador', icon: UserRound },
    { name: 'Contacto', icon: Send }
  ];
  const shortcuts = apps.filter(app => app.name !== 'Terminal');
  let dialog;
  let active = $state('');
  let clock = $state('');
  let command = $state('');
  let output = $state('');
  const time = new Intl.DateTimeFormat('es-PE', { hour: '2-digit', minute: '2-digit', hourCycle: 'h23', timeZone: 'America/Lima' });
  onMount(() => {
    const refresh = () => clock = time.format(new Date());
    refresh();
    const timer = setInterval(refresh, 10000);
    return () => clearInterval(timer);
  });

  function open(name) {
    command = '';
    output = '';
    active = name;
    dialog.showModal();
  }

  function execute(event) {
    event.preventDefault();
    const input = command.trim().toLowerCase();
    command = '';
    const app = shortcuts.find(item => item.name.toLowerCase() === input);
    if (app) active = app.name;
    else if (input === 'limpiar') output = '';
    else output = 'No reconocí ese comando. Elige uno de los accesos de arriba.';
  }
</script>

<section class="desktop">
  <Landscape />
  <header>
    <div class="shell flex min-h-16 items-center justify-between gap-3">
      <Brand />
      <div class="hidden items-center gap-2 font-mono text-sm text-copy sm:flex"><Clock3 size={15} /> Lima {clock}</div>
      <a class="inline-flex min-h-11 items-center gap-2 text-sm font-medium hover:text-mint" href="/acceso/">Acceder <Arrow /></a>
    </div>
  </header>
  <div class="shell stage">
    <a href="#servicios" class="guide">
      <div class="owl"><Owl /></div>
      <span>Explora conmigo <Arrow /></span>
    </a>
    <div class="intro">
      <h1>Software a medida<br /><span>para tu negocio</span></h1>
      <p>Diseñamos y desarrollamos apps, plataformas web y herramientas internas para tu equipo.</p>
      <div class="flex flex-wrap items-center gap-x-6 gap-y-3">
        <a class="button" href="/registro/">Cuéntanos tu proyecto <Arrow /></a>
        <a class="inline-flex min-h-11 items-center gap-2 font-medium hover:underline" href="#proyectos">Ver proyectos</a>
      </div>
    </div>
  </div>
  <nav class="dock" aria-label="Aplicaciones">
    {#each apps as app}
      <button onclick={() => open(app.name)} aria-haspopup="dialog">
        <span><app.icon size={26} strokeWidth={1.7} /></span>{app.name}
      </button>
    {/each}
  </nav>
</section>

<dialog bind:this={dialog} aria-labelledby="window-title" closedby="any">
  <div class="bar">
    <h2 id="window-title">{active}</h2>
    <button class="grid size-11 place-items-center rounded-lg hover:bg-tint focus-visible:bg-tint" onclick={() => dialog.close()} aria-label="Cerrar ventana"><X size={19} /></button>
  </div>
  {#key active}
    <div class="reveal grid grid-cols-1 gap-5 p-5 sm:p-8">
      {#if active === 'Proyectos'}
        <div class="cascade grid gap-2 sm:grid-cols-2">
          {#each projects as item}
            <ProjectLink project={item} />
          {/each}
        </div>
      {:else if active === 'Servicios'}
        <Services compact />
      {:else if active === 'Fundador'}
        <Founder />
      {:else if active === 'Contacto'}
        <h3 class="text-3xl font-medium">¿Qué quieres construir?</h3>
        <p class="copy">Crea una cuenta para enviar tu idea y recibir actualizaciones en tu panel.</p>
        <a class="button" href="/registro/">Crear solicitud <Arrow /></a>
        <a class="text-link" href="/acceso/">Ya tengo cuenta</a>
      {:else if active === 'Terminal'}
        <div class="grid grid-cols-1 gap-6">
          <div class="flex items-center gap-4">
            <div class="w-16 shrink-0"><Owl /></div>
            <div>
              <h3 class="text-xl font-medium">¿A dónde vamos?</h3>
              <p class="mt-1 text-sm text-copy">Elige un acceso o escribe su nombre.</p>
            </div>
          </div>
          <div class="cascade grid grid-cols-2 gap-3">
            {#each shortcuts as app}
              <button class="flex min-h-12 items-center gap-2 rounded-lg bg-tint px-2 text-sm hover:bg-line sm:px-3 focus-visible:bg-line" onclick={() => active = app.name}>
                <app.icon size={18} class="text-mint" />{app.name}
              </button>
            {/each}
          </div>
          <form onsubmit={execute} class="flex min-w-0 items-center gap-2 rounded-xl bg-paper p-2 pl-4 font-mono focus-within:bg-[#172f40]">
            <Terminal size={19} class="shrink-0 text-mint" />
            <input class="w-0 min-w-0 flex-1 p-2 text-base focus-visible:bg-transparent" placeholder="Comando" bind:value={command} autocomplete="off" aria-label="Comando" />
            <button class="grid size-11 shrink-0 place-items-center rounded-lg bg-mint text-paper hover:bg-mint-dark focus-visible:bg-white" aria-label="Ejecutar"><CornerDownLeft size={19} /></button>
          </form>
          <div role="status" class="empty:hidden text-sm text-copy">{output}</div>
        </div>
      {/if}
    </div>
  {/key}
</dialog>

<style>
  .desktop { position:relative; isolation:isolate; overflow:hidden; display:grid; grid-template-rows:auto 1fr auto; min-height:clamp(620px, 88svh, 1000px); padding-bottom:40px; }
  header, .dock { background:#08121f96; backdrop-filter:blur(20px); border-bottom:1px solid #eefaff26; }
  .stage { display:flex; flex-direction:row-reverse; justify-content:space-between; align-items:center; gap:24px; }
  .guide { display:grid; justify-items:center; margin-inline:auto; flex-shrink:0; }
  .owl { width:clamp(190px,20vw,270px); filter:drop-shadow(0 12px 20px #03132270); }
  .guide span { display:flex; align-items:center; gap:12px; background:#091623ef; padding:12px 20px; border:1px solid #77f3ce87; border-radius:16px; margin-top:-8px; font-weight:600; }
  .guide:is(:hover,:focus-visible) span { background:#184237; color:var(--color-mint); }
  .intro { display:grid; gap:28px; align-content:center; padding-block:80px; }
  h1 { font-size:clamp(52px,6.5vw,108px); letter-spacing:-.065em; font-weight:550; line-height:1.03; }
  h1 span { color:var(--color-mint); }
  .intro p { max-width:42ch; font-size:clamp(17px,1.5vw,21px); line-height:1.55; color:#e0edf6; }
  .dock { margin:auto; display:flex; justify-content:center; gap:8px; border:1px solid #ecf9ff33; padding:10px; border-radius:24px; }
  .dock button { display:grid; justify-items:center; gap:7px; width:84px; font-size:13px; }
  .dock span { display:grid; place-items:center; width:50px; height:50px; border-radius:15px; background:#87caff; color:#092036; }
  .dock button:nth-child(2) span { background:#acb4ff; }
  .dock button:nth-child(3) span { background:#192b39; color:#85fbd9; border:1px solid #637985; }
  .dock button:nth-child(4) span { background:#ffc693; }
  .dock button:nth-child(5) span { background:var(--color-mint); }
  dialog { margin:auto; width:min(640px,94vw); max-height:85svh; background:var(--color-panel); color:var(--color-ink); border:1px solid #415164; border-radius:18px; }
  dialog::backdrop { background:#010814aa; backdrop-filter:blur(8px); }
  .bar { display:flex; align-items:center; justify-content:space-between; padding:6px 12px 6px 24px; background:#1a2a3b; position:sticky; top:0; z-index:1; font-weight:600; }
  @media(max-width:820px) {
    .stage { flex-direction:column; justify-content:center; gap:32px; padding-block:28px 44px; }
    .intro { width:100%; padding-block:0; }
    .owl { width:140px; }
    .guide span { font-size:14px; padding:10px 16px; margin-top:-5px; }
  }
  @media(max-width:680px) {
    .intro { gap:20px; }
    h1 { font-size:clamp(32px,10.1vw,60px); }
    .dock { width:calc(100% - 24px); max-width:410px; gap:0; padding:10px 3px; }
    .dock button { width:20%; font-size:clamp(11px,3vw,13px); }
    .dock span { width:44px; height:44px; }
  }
  @media(prefers-reduced-motion:no-preference) {
    .guide { animation:rise .8s ease-out backwards; }
    .owl { transition:translate .3s; }
    .guide:is(:hover,:focus-visible) .owl { translate:0 -6px; }
    .guide span { transition:background .2s, color .2s; }
    .intro > *, .dock button { animation:rise .8s cubic-bezier(.17,.78,.28,1) backwards; }
    .intro p, .dock button:nth-child(2) { animation-delay:.12s; }
    .intro div, .dock button:nth-child(3) { animation-delay:.24s; }
    .dock button:nth-child(4) { animation-delay:.36s; }
    .dock button:nth-child(5) { animation-delay:.48s; }
    h1 span { display:inline-block; animation:write .85s .2s cubic-bezier(.22,.68,.25,1) backwards; }
    @keyframes write { from { clip-path:inset(-10% 100% -15% 0); } to { clip-path:inset(-10% 0 -15% 0); } }
    .bar button { transition:rotate .25s, background-color .2s; }
    .bar button:hover { rotate:90deg; }
    dialog[open]::backdrop { animation:dim .32s ease-out; }
    @keyframes dim { from { opacity:0; } }
    .dock span { transition:transform .35s cubic-bezier(.2,.85,.2,1.3); }
    .dock button:is(:hover,:focus-visible) span { transform:translateY(-12px) scale(1.22); }
    .dock button:has(+ button:hover) span, .dock button:hover + button span { transform:translateY(-5px) scale(1.08); }
    dialog[open] { animation:launch .42s cubic-bezier(.18,.78,.22,1); }
    @keyframes launch { from { opacity:0; transform:translateY(20vh) scale(.65); } }
    @keyframes rise { from { opacity:0; transform:translateY(40px); } }
  }
</style>
