import { Smartphone, PanelsTopLeft, Workflow, Cable, Cloud, Server, Rocket, MonitorCog } from '@lucide/svelte';

export const services = [
  {
    id: 'app', area: 'Desarrollo', icon: Smartphone, name: 'App móvil', project: 'harkai',
    detail: 'De la primera pantalla a la publicación en iOS y Android. En Harkai, los vecinos reportan incidentes en un mapa y reciben alertas de su zona.'
  },
  {
    id: 'web', area: 'Desarrollo', icon: PanelsTopLeft, name: 'Plataforma web', project: 'bespire',
    detail: 'Un portal donde tus clientes pueden contratar y seguir un servicio. En Bespire, las marcas organizan sus pedidos creativos y gestionan sus créditos.'
  },
  {
    id: 'operaciones', area: 'Desarrollo', icon: Workflow, name: 'Herramienta interna', project: 'sheeplink',
    detail: 'Creamos paneles para coordinar el trabajo diario. En SheepLink, los responsables asignan turnos, organizan equipos y registran la asistencia.'
  },
  {
    id: 'integraciones', area: 'Desarrollo', icon: Cable, name: 'Integraciones', project: 'mapora',
    detail: 'Conectamos las herramientas que ya usas. Con Mapora, una app puede convertir una dirección o un enlace de Google Maps en coordenadas.'
  },
  {
    id: 'cloud', area: 'Infraestructura', icon: Cloud, name: 'Cloud', project: 'leasy-ops',
    detail: 'Configuramos aplicaciones, bases de datos y almacenamiento en AWS y Google Cloud. En Leasy Ops trabajamos con contenedores en ECS Fargate y PostgreSQL en RDS, con entornos separados para pruebas y producción.',
    prompt: '¿Qué aplicación quieres alojar o migrar? Cuéntanos dónde está ahora y qué necesitas mejorar.'
  },
  {
    id: 'servidores', area: 'Infraestructura', icon: Server, name: 'Servidores Linux', project: 'nexode',
    detail: 'Preparamos y administramos servidores Linux. Configuramos accesos SSH, dominios, HTTPS, redes y almacenamiento. En Nexode integramos Traefik para dirigir el tráfico y MinIO para guardar archivos.',
    prompt: 'Describe qué corre en el servidor y qué necesitas configurar o resolver. No incluyas claves ni contraseñas.'
  },
  {
    id: 'despliegues', area: 'Infraestructura', icon: Rocket, name: 'Despliegues', project: 'vidrios-veca',
    detail: 'Conectamos el repositorio con el servidor y automatizamos las publicaciones con Docker, Dokploy y Docker Swarm. En Vidrios VECA publicamos la web con Docker y Cloudflare.',
    prompt: '¿Qué quieres publicar? Indica las tecnologías del proyecto y cómo haces los despliegues hoy.'
  },
  {
    id: 'pc', area: 'Soporte técnico', icon: MonitorCog, name: 'PCs empresariales',
    detail: 'Preparamos las computadoras de tu empresa para cada puesto de trabajo y mantenemos los equipos que ya usas.',
    prompt: '¿Cuántas PCs o laptops tiene tu empresa? Cuéntanos qué sistemas usan y si necesitan configuración, mantenimiento o renovación.',
    tasks: [
      ['Puestos nuevos', 'Instalamos Windows o Linux, controladores y las aplicaciones de cada área.'],
      ['Mantenimiento', 'Diagnosticamos fallos y programamos revisiones por grupos de equipos.'],
      ['Renovación', 'Evaluamos qué equipos conviene ampliar con RAM o SSD y cuáles reemplazar.']
    ]
  }
];
