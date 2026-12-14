# Arquitectura del MVP

## Componentes

- `main.go` prepara la base, las rutas HTTP, las sesiones en memoria y el arranque del servidor.
- `signaling.go` conecta a los navegadores de la red local para que negocien WebRTC. El servidor no recibe ni retransmite el audio local.
- `storage.go` guarda grabaciones, devuelve archivos y consulta los eventos registrados en SQLite.
- `lan.go` enumera las direcciones privadas de la computadora y genera el QR. La dirección ofrecida es una sugerencia: el celular debe estar en la misma red y el firewall debe permitir el acceso.
- `certificates.go` crea una autoridad certificadora local y un certificado para una IP o nombre concreto. No instala certificados en ningún dispositivo.
- `web/` contiene el panel y el cliente que sirve el ejecutable. Go incorpora estos archivos al compilar mediante `go:embed`.
- `public/` es la página de escucha publicada en Netlify. Se actualiza mediante un despliegue independiente; cambiar el archivo local no modifica la web publicada.
- `peerjs.min.js` y su licencia son archivos de terceros. No editar ni formatear el código minificado; al actualizarlo hay que hacerlo en ambas carpetas.

## Flujo local

1. El usuario inicia sesión mediante `POST /api/login`; el servidor guarda una sesión temporal y responde con una cookie.
2. El navegador abre `/api/ws` y se identifica como profesor o alumno a través de esa cookie.
3. El profesor solicita `broadcast`. Cada alumno solicita `listen`; el servidor notifica al profesor con `listener`.
4. Emisor y receptor intercambian mensajes `offer`, `answer` e `ice` por el WebSocket. Después, WebRTC transporta el audio directamente entre navegadores.
5. `stop` o la desconexión del emisor notifican `ended`. Los clientes deben cerrar sus conexiones.

El profesor mantiene una conexión de audio por oyente. La carga del dispositivo y de la red crece con el número de alumnos. La prueba automatizada valida señalización y recepción de paquetes en procesos simulados, pero no mide el rendimiento de celulares ni una red real.

## Flujo por internet

`web/online.js` crea un emisor PeerJS adicional con el mismo audio capturado. `public/app.js` conecta al identificador derivado del código de sala. Los dos caminos son independientes: un fallo en PeerJS no debe detener el servidor local ni su señalización. El modo remoto usa señalización PeerJS y STUN/TURN externos de demostración; su disponibilidad, límites y costos no están garantizados. En una red restrictiva puede necesitarse un TURN confiable.

La página pública compara `alumno` y `4321` en el propio navegador. Esto es una pantalla de demostración, no una barrera de seguridad. El servidor local también usa credenciales compartidas conocidas; no exponer su panel ni sus grabaciones a internet sin reemplazar la autenticación.

## Datos y ciclo de vida

La carpeta indicada por `-data` (por defecto `radio-aula-data`, relativa al directorio de ejecución) contiene `radio-aula.db` y `recordings/`. SQLite guarda metadatos y eventos; los archivos de audio viven en el disco. Las sesiones y conexiones activas residen solo en memoria y se pierden al reiniciar. Los eventos se recortan periódicamente a aproximadamente los últimos 10.000; no son una auditoría de seguridad.

El navegador del profesor conserva los fragmentos de la grabación en memoria y los envía al servidor al finalizar. Si se cierra la pestaña, falla el dispositivo o se pierde la conexión antes de guardar, esa grabación puede perderse. La subida está limitada a 512 MiB. No hay sincronización automática a la nube.

## Seguridad de red

La captura del micrófono requiere un contexto seguro. `localhost` es válido para el navegador de la computadora servidora; una IP privada con HTTP no lo es normalmente para el teléfono. El modo HTTPS local necesita un certificado válido y confiable para el nombre o IP utilizado en cada dispositivo. No se debe compartir la clave de la CA ni saltar advertencias del navegador. El QR de una IP no garantiza conectividad: la red puede aislar clientes y la IP puede cambiar.

## Pruebas y límites

`go test ./...` ejecuta, entre otras, una prueba con 15 receptores WebRTC simulados en la misma computadora y una prueba de certificados. No sustituye pruebas en Android/Chrome, iPhone/Safari, múltiples redes ni el uso real de micrófonos. Para detalles de instalación, ejecución y límites conocidos, ver [LEEME.md](../LEEME.md).
