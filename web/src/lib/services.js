import { Smartphone, PanelsTopLeft, Workflow, Cable, Cloud, Server, Rocket, MonitorCog } from '@lucide/svelte';

export const services = [
  {
    id: 'app', icon: Smartphone, name: 'App móvil', project: 'harkai',
    detail: 'De la primera pantalla a la publicación en iOS y Android. En Harkai, los vecinos reportan incidentes en un mapa y reciben alertas de su zona.'
  },
  {
    id: 'web', icon: PanelsTopLeft, name: 'Plataforma web', project: 'bespire',
    detail: 'Un portal donde tus clientes pueden contratar y seguir un servicio. En Bespire, las marcas organizan sus pedidos creativos y gestionan sus créditos.'
  },
  {
    id: 'cloud', icon: Cloud, name: 'Cloud', project: 'leasy-ops',
    detail: 'Configuramos aplicaciones, bases de datos y almacenamiento en AWS y Google Cloud. En Leasy Ops trabajamos con contenedores en ECS Fargate y PostgreSQL en RDS, con entornos separados para pruebas y producción.',
    prompt: '¿Qué aplicación quieres alojar o migrar? Cuéntanos dónde está ahora y qué necesitas mejorar.'
  },
  {
    id: 'servidores', icon: Server, name: 'Servidores Linux', project: 'nexode',
    detail: 'Preparamos y administramos servidores Linux. Configuramos accesos SSH, dominios, HTTPS, redes y almacenamiento. En Nexode integramos Traefik para dirigir el tráfico y MinIO para guardar archivos.',
    prompt: 'Describe qué corre en el servidor y qué necesitas configurar o resolver. No incluyas claves ni contraseñas.'
  },
  {
    id: 'despliegues', icon: Rocket, name: 'Despliegues', project: 'vidrios-veca',
    detail: 'Conectamos el repositorio con el servidor y automatizamos las publicaciones con Docker, Dokploy y Docker Swarm. En Vidrios VECA desplegamos la web con Nexode, Docker y Cloudflare.',
    prompt: '¿Qué quieres publicar? Indica las tecnologías del proyecto y cómo haces los despliegues hoy.'
  },
  {
    id: 'pc', icon: MonitorCog, name: 'Soporte de PCs',
    detail: 'Revisamos fallos de arranque, lentitud y problemas de software. Evaluamos el estado de los componentes y te explicamos qué conviene reparar o actualizar antes de cambiar piezas.',
    prompt: 'Indica el modelo del equipo, el sistema operativo y qué falla o qué te gustaría mejorar.',
    tasks: ['Diagnóstico y mantenimiento', 'Instalación de Windows, Linux y controladores', 'Mejoras de memoria RAM y almacenamiento SSD']
  },
  {
    id: 'operaciones', icon: Workflow, name: 'Herramienta interna', project: 'leasy-ops',
    detail: 'Reunimos las tareas del equipo en un panel. En Leasy Ops, cada visita registrada en el teléfono se puede supervisar desde la web.'
  },
  {
    id: 'integraciones', icon: Cable, name: 'Integraciones', project: 'mapora',
    detail: 'Conectamos las herramientas que ya usas. Con Mapora, una app puede convertir una dirección o un enlace de Google Maps en coordenadas.'
  }
];
