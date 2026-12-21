<script>
  import Language from '#lib/Language.svelte';
  import { t, link, english } from '#lib/i18n.js';
  import ContactEmail from '#lib/ContactEmail.svelte';
  import { onMount } from 'svelte';
  import { FileText, FolderOpen, Layers, Terminal, UserRound, Send, X, CornerDownLeft, Clock3 } from '@lucide/svelte';
  import Brand from './Brand.svelte';
  import ProjectLink from './ProjectLink.svelte';
  import Services from './Services.svelte';
  import Founder from './Founder.svelte';
  import Owl from './Owl.svelte';
  import Landscape from './Landscape.svelte';
  import Arrow from './Arrow.svelte';
  import { projectsFor } from './projects.js';
  const projects = projectsFor(english());

  const apps = [
    { id: 'projects', name: t('Proyectos', 'Projects'), icon: FolderOpen },
    { id: 'services', name: t('Servicios', 'Services'), icon: Layers },
    { id: 'terminal', name: 'Terminal', icon: Terminal },
    { id: 'founder', name: t('Fundador', 'Founder'), icon: UserRound },
    { id: 'contact', name: t('Contacto', 'Contact'), icon: Send }
  ];
  const shortcuts = apps.filter(app => app.id !== 'terminal');
  let dialog;
  let active = $state(null);
  let clock = $state('');
  let command = $state('');
  let output = $state('');
  const time = new Intl.DateTimeFormat(t('es-PE', 'en-US'), { hour: '2-digit', minute: '2-digit', hourCycle: 'h23', timeZone: 'America/Lima' });
  onMount(() => {
    const refresh = () => clock = time.format(new Date());
    refresh();
    const timer = setInterval(refresh, 10000);
    return () => clearInterval(timer);
  });

  function open(app) {
    command = '';
    output = '';
    active = app;
    dialog.showModal();
  }

  function execute(event) {
    event.preventDefault();
    const input = command.trim().toLowerCase();
    command = '';
    const app = shortcuts.find(item => item.name.toLowerCase() === input);
    if (app) active = app;
    else if (input === t('limpiar', 'clear')) output = '';
    else output = t('No reconocí ese comando. Elige uno de los accesos de arriba.', 'Unknown command. Choose a shortcut above.');
  }
</script>

<section class="desktop">
  <Landscape />
  <header>
    <div class="shell flex min-h-16 items-center justify-between gap-2">
      <Brand />
      <div class="flex items-center gap-4">
        <a class="grid size-11 place-items-center rounded-lg hover:bg-tint focus-visible:bg-tint" href="#servicios" aria-label={t('Explorar servicios con el búho', 'Explore services with the owl')}>
          <div class="w-10 max-[380px]:w-8"><Owl /></div>
        </a>
        <span class="hidden items-center gap-2 font-mono text-sm text-copy sm:flex"><Clock3 size={15} /> Lima {clock}</span>
      </div>
      <div class="flex items-center gap-2 sm:gap-5">
        <Language />
        <a class="inline-flex min-h-11 items-center gap-2 text-sm font-medium hover:text-mint" href={link('/acceso/')}>{t('Acceder', 'Sign in')} <span class="max-[420px]:hidden"><Arrow /></span></a>
      </div>
    </div>
  </header>
  <div class="shell intro">
    <h1>{t('Software a medida', 'Custom software')}<br /><span>{t('para tu negocio', 'for your business')}</span></h1>
    <p>{t('Desde Lima, Perú, desarrollamos apps y plataformas web, gestionamos servidores en la nube y damos soporte a los equipos de tu empresa.', 'Based in Lima, Peru, we build mobile apps and web platforms, manage cloud servers and support your team’s computers.')}</p>
    <div class="flex flex-wrap items-center gap-x-6 gap-y-3">
      <a class="button" href={link('/cotizar/')}>{t('Pedir cotización', 'Request a quote')} <Arrow /></a>
      <a class="inline-flex min-h-11 items-center gap-2 font-medium hover:underline" href="#proyectos">{t('Ver proyectos', 'View projects')}</a>
    </div>
  </div>
  <nav class="dock" aria-label={t('Aplicaciones', 'Apps')}>
    {#each apps as app}
      <button onclick={() => open(app)} aria-haspopup="dialog">
        <span><app.icon size={26} strokeWidth={1.7} /></span>{app.name}
      </button>
    {/each}
    <a href={t('https://lucas.santillan.pro/', 'https://lucas.santillan.pro/en')} target="_blank" rel="noopener noreferrer"
      aria-label={t('Ver CV de Lucas Santillan en su portafolio (otra pestaña)', 'View Lucas Santillan’s CV on his portfolio in a new tab')}>
      <span><FileText size={26} strokeWidth={1.7} /></span>{t('Ver CV', 'View CV')}
    </a>
  </nav>
</section>

<dialog bind:this={dialog} aria-labelledby="window-title" closedby="any">
  <div class="bar">
    <h2 id="window-title">{active?.name}</h2>
    <button class="grid size-11 place-items-center rounded-lg hover:bg-tint focus-visible:bg-tint" onclick={() => dialog.close()} aria-label={t('Cerrar ventana', 'Close window')}><X size={19} /></button>
  </div>
  {#key active}
    <div class="reveal grid grid-cols-1 gap-5 p-5 sm:p-8">
      {#if active?.id === 'projects'}
        <div class="cascade grid gap-2 sm:grid-cols-2">
          {#each projects as item}
            <ProjectLink project={item} />
          {/each}
        </div>
      {:else if active?.id === 'services'}
        <Services compact />
      {:else if active?.id === 'founder'}
        <Founder />
      {:else if active?.id === 'contact'}
        <h3 class="text-3xl font-medium">{t('¿En qué te ayudamos?', 'How can we help?')}</h3>
        <div class="grid gap-2">
          <p class="copy">{t('Escríbenos para consultar por un servicio o pedir soporte técnico.', 'Email us about a service or ask for technical support.')}</p>
          <ContactEmail />
        </div>
        <p class="text-copy">{t('También puedes pedir una cotización sin crear una cuenta.', 'You can also request a quote without creating an account.')}</p>
        <a class="button" href={link('/cotizar/')}>{t('Pedir cotización', 'Request a quote')} <Arrow /></a>
        <a class="text-link" href={link('/acceso/')}>{t('Ya tengo cuenta', 'I have an account')}</a>
      {:else if active?.id === 'terminal'}
        <div class="grid grid-cols-1 gap-6">
          <div class="flex items-center gap-4">
            <div class="w-16 shrink-0"><Owl /></div>
            <div>
              <h3 class="text-xl font-medium">{t('¿A dónde vamos?', 'Where to?')}</h3>
              <p class="mt-1 text-sm text-copy">{t('Elige un acceso o escribe su nombre.', 'Choose a shortcut or type its name.')}</p>
            </div>
          </div>
          <div class="cascade grid grid-cols-2 gap-3">
            {#each shortcuts as app}
              <button class="flex min-h-12 items-center gap-2 rounded-lg bg-tint px-2 text-sm hover:bg-line sm:px-3 focus-visible:bg-line" onclick={() => active = app}>
                <app.icon size={18} class="text-mint" />{app.name}
              </button>
            {/each}
          </div>
          <form onsubmit={execute} class="flex min-w-0 items-center gap-2 rounded-xl bg-paper p-2 pl-4 font-mono focus-within:bg-[#172f40]">
            <Terminal size={19} class="shrink-0 text-mint" />
            <input class="w-0 min-w-0 flex-1 p-2 text-base focus-visible:bg-transparent" placeholder={t('Comando', 'Command')} bind:value={command} autocomplete="off" aria-label={t('Comando', 'Command')} />
            <button class="grid size-11 shrink-0 place-items-center rounded-lg bg-mint text-paper hover:bg-mint-dark focus-visible:bg-white" aria-label={t('Ejecutar', 'Run')}><CornerDownLeft size={19} /></button>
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
  .intro { display:grid; gap:28px; align-content:center; padding-block:80px; }
  h1 { font-size:clamp(52px,6.5vw,108px); letter-spacing:-.065em; font-weight:550; line-height:1.03; }
  h1 span { color:var(--color-mint); }
  .intro p { max-width:42ch; font-size:clamp(17px,1.5vw,21px); line-height:1.55; color:#e0edf6; }
  .dock { margin:auto; display:flex; justify-content:center; gap:8px; border:1px solid #ecf9ff33; padding:10px; border-radius:24px; }
  .dock > * { display:grid; justify-items:center; gap:7px; width:84px; font-size:13px; }
  .dock span { display:grid; place-items:center; width:50px; height:50px; border-radius:15px; background:#87caff; color:#092036; }
  .dock button:nth-child(2) span { background:#acb4ff; }
  .dock button:nth-child(3) span { background:#192b39; color:#85fbd9; border:1px solid #637985; }
  .dock button:nth-child(4) span { background:#ffc693; }
  .dock button:nth-child(5) span { background:var(--color-mint); }
  .dock a span { background:#ffe191; }
  dialog { margin:auto; width:min(640px,94vw); max-height:85svh; background:var(--color-panel); color:var(--color-ink); border:1px solid #415164; border-radius:18px; }
  dialog::backdrop { background:#010814aa; backdrop-filter:blur(8px); }
  .bar { display:flex; align-items:center; justify-content:space-between; padding:6px 12px 6px 24px; background:#1a2a3b; position:sticky; top:0; z-index:1; font-weight:600; }
  @media(max-width:680px) {
    .intro { padding-block:144px 56px; gap:20px; }
    h1 { font-size:clamp(32px,10.1vw,60px); }
    .dock { width:calc(100% - 24px); max-width:480px; gap:0; padding:10px 3px; }
    .dock > * { flex:1; width:100%; min-width:0; font-size:clamp(11px,3vw,13px); }
    .dock span { width:44px; height:44px; }
  }
  @media(max-width:480px) {
    .dock { display:grid; grid-template-columns:repeat(3,1fr); row-gap:16px; }
  }
  @media(prefers-reduced-motion:no-preference) {
    .intro > *, .dock > * { animation:rise .8s cubic-bezier(.17,.78,.28,1) backwards; }
    .intro p, .dock button:nth-child(2) { animation-delay:.12s; }
    .intro div, .dock button:nth-child(3) { animation-delay:.24s; }
    .dock button:nth-child(4) { animation-delay:.36s; }
    .dock button:nth-child(5) { animation-delay:.48s; }
    .dock a { animation-delay:.6s; }
    h1 span { display:inline-block; animation:write .85s .2s cubic-bezier(.22,.68,.25,1) backwards; }
    @keyframes write { from { clip-path:inset(-10% 100% -15% 0); } to { clip-path:inset(-10% 0 -15% 0); } }
    .bar button { transition:rotate .25s, background-color .2s; }
    .bar button:hover { rotate:90deg; }
    dialog[open]::backdrop { animation:dim .32s ease-out; }
    @keyframes dim { from { opacity:0; } }
    .dock span { transition:transform .35s cubic-bezier(.2,.85,.2,1.3); }
    .dock > :is(:hover,:focus-visible) span { transform:translateY(-12px) scale(1.22); }
    .dock > :has(+ :hover) span, .dock > :hover + * span { transform:translateY(-5px) scale(1.08); }
    dialog[open] { animation:launch .42s cubic-bezier(.18,.78,.22,1); }
    @keyframes launch { from { opacity:0; transform:translateY(20vh) scale(.65); } }
    @keyframes rise { from { opacity:0; transform:translateY(40px); } }
  }
</style>
