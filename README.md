# Santillan

Landing y portal de solicitudes. SvelteKit y Tailwind generan las páginas estáticas. El mismo servicio Go publica las páginas y la API, con cuentas, sesiones y solicitudes en Postgres.

## Desarrollo

Instala las dependencias y genera las páginas con `npm ci && npm run build` dentro de `web/`. En `api/`, ejecuta `go run .` con `WEB_DIR` apuntando a `web/build`, `PUBLIC_ORIGIN=http://127.0.0.1:8080` y `DATABASE_URL` apuntando a una base Postgres local. El servidor crea el esquema al arrancar.

## Dokploy

La imagen expone el puerto 8080. Vincula el dominio HTTPS y configura `PUBLIC_ORIGIN=https://santillan.pro` y `DATABASE_URL` con la URL privada de Postgres. La base permanece en un servicio separado con almacenamiento persistente.

Para iniciar la primera cuenta administrativa, configura `ADMIN_EMAIL` y `ADMIN_PASSWORD_HASH_B64` con el hash bcrypt de una contraseña aleatoria codificado en base64. Los valores de inicio se pueden retirar después de crear la cuenta. El formulario público siempre crea cuentas de cliente.

## Licencia

El código fuente propio se distribuye bajo la [licencia MIT](LICENSE). Quedan fuera de esta licencia las marcas, los logotipos, las fotografías, las capturas de pantalla y los documentos personales, incluidos los CV y las cartas de presentación. Los materiales de terceros conservan sus respectivas licencias.
