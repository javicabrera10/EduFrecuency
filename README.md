# EduFrecuency

Escuchá tu clase en vivo, aunque no entres al aula.

> En el código y en las pantallas de este MVP el proyecto figura como **Radio Aula**.

## El problema

En muchas universidades e instituciones las aulas están sobrepobladas. Por ejemplo, en segundo año los alumnos regulares ocupan todos los lugares del curso y los recursantes quedan sin la posibilidad de cursar la materia por falta de cupo.

## La solución

EduFrecuency transmite en tiempo real la voz del profesor para que otros estudiantes la escuchen desde su celular o computadora, como si sintonizaran la frecuencia de la clase.

- **En el aula o cerca:** los oyentes entran por la red Wi-Fi local, con un enlace o un código QR.
- **A distancia:** los oyentes entran a una página pública con un código de sala.
- **Grabación:** al finalizar, la clase se guarda en la computadora del profesor y se puede volver a escuchar desde su panel.

## Tecnologías usadas

| Área | Tecnología |
| --- | --- |
| Servidor | Go 1.23.6 (`net/http`), con la web incluida en el ejecutable (`go:embed`) |
| Señalización local | WebSocket (`gorilla/websocket`) |
| Audio en vivo | WebRTC |
| Audio por internet | PeerJS 1.5.4, con servidores STUN/TURN de demostración (Open Relay) |
| Grabación | API `MediaRecorder` del navegador (WebM o MP4) |
| Base de datos | SQLite (`modernc.org/sqlite`, no requiere instalación) |
| Código QR | `skip2/go-qrcode` |
| Interfaz | HTML, CSS y JavaScript sin frameworks |
| Página pública | Netlify |
| HTTPS local | Certificados propios generados desde Go |
| Pruebas | `go test` con 15 oyentes simulados (`pion/webrtc`) |

## Cómo probar la app

### Requisitos

- Computadora Windows o Linux de 64 bits (x86-64, no ARM).
- Un navegador actualizado (Chrome, Edge o Firefox).
- Micrófono y auriculares (para evitar que el audio se acople).
- No hace falta instalar Go ni SQLite para usar los ejecutables.

### Paso 1: iniciar el servidor

Abrí una terminal dentro de la carpeta `radio-aula-mvp`.

Si descargaste el proyecto desde GitHub, los ejecutables no vienen incluidos. Instalá Go 1.23.6 o compatible y compilá con `go build -o radio-aula.exe .` (Windows) o `go build -o radio-aula .` (Linux).

Windows (PowerShell):

```powershell
.\radio-aula.exe
```

Linux:

```sh
chmod +x radio-aula
./radio-aula
```

Se abre el navegador en `http://localhost:8443`. Si no se abre, entrá a esa dirección a mano. Los datos se guardan en `radio-aula-data`, dentro de la carpeta desde donde ejecutás el programa.

### Paso 2: transmitir como profesor

1. Ingresá con usuario `profesor` y contraseña `1234`.
2. Tocá **Iniciar transmisión** y permití el uso del micrófono.
3. Verificá que abajo aparezca **Transmitiendo y grabando**.

### Paso 3: escuchar como alumno (en la misma computadora)

1. Abrí una **ventana de incógnito** (u otro navegador) en `http://localhost:8443`.
2. Ingresá con usuario `alumno` y contraseña `4321`.
3. Tocá **Escuchar** y hablá por el micrófono. Si no suena, tocá reproducir en el control de audio.

> **Importante:** no uses dos pestañas comunes del mismo navegador. Comparten la sesión, así que al entrar como alumno el profesor pierde el permiso para guardar la grabación.

### Paso 4: escuchar desde un celular (misma red Wi-Fi)

1. Conectá el celular al mismo Wi-Fi que la computadora.
2. En el panel del profesor, elegí la dirección en **Red de la computadora**.
3. Escaneá el QR o abrí `http://IP-DE-LA-COMPUTADORA:8443`.
4. Ingresá como `alumno` y tocá **Escuchar**.

Si no carga, revisá que el firewall permita el puerto 8443. Las redes de invitados suelen bloquear la conexión entre dispositivos.

### Paso 5: finalizar y revisar la grabación

1. En el panel del profesor tocá **Finalizar y guardar**.
2. En **Grabaciones**, abrí la última y comprobá que se escuche.
3. En **Últimos eventos**, tocá **Actualizar registros** para ver la actividad.

No cierres la pestaña antes de finalizar: la grabación se pierde.

### Paso 6: probar por internet (opcional)

1. Antes de iniciar la transmisión, revisá en el panel la **Dirección pública Netlify** y el **Código de sala**.
2. Tocá **Copiar enlace público** y después **Iniciar transmisión**.
3. Esperá el mensaje **Internet: disponible para oyentes remotos**.
4. Abrí el enlace en un celular con datos móviles, escribí la contraseña `4321` y tocá **ESCUCHAR EN VIVO**.

Esta parte depende de servicios externos gratuitos (PeerJS y Open Relay) y puede fallar según la red.

### Paso 7: transmitir desde un celular (opcional, HTTPS)

Los navegadores solo permiten usar el micrófono con HTTPS o desde `localhost`. Reemplazá `192.168.1.10` por la IP de tu computadora y cerrá el servidor anterior (`Ctrl+C`).

Windows:

```powershell
.\radio-aula.exe -init-cert certs -host 192.168.1.10
.\radio-aula.exe -cert certs/server.pem -key certs/server-key.pem
```

Linux:

```sh
./radio-aula -init-cert certs -host 192.168.1.10
./radio-aula -cert certs/server.pem -key certs/server-key.pem
```

Instalá **solo** `certs/ca.pem` como autoridad de confianza en los dispositivos que vayan a usar HTTPS (incluida la computadora) y entrá a `https://192.168.1.10:8443`. Con estas opciones el navegador no se abre solo. No compartas los archivos `-key.pem` y quitá el certificado al terminar.

### Pruebas automáticas (opcional, requiere Go)

```sh
go test ./...
```

## Limitaciones del MVP

- Los usuarios y contraseñas son compartidos y de demostración: no protegen la clase.
- Las 15 conexiones simultáneas se probaron con oyentes simulados, no con 15 celulares.
- El equipo que transmite envía el audio a cada oyente, por lo que puede saturarse con muchos.
- Solo puede haber una transmisión local activa a la vez.

Más detalles en [LEEME.md](LEEME.md), [arquitectura](docs/ARQUITECTURA.md) y [guía de desarrollo](docs/DESARROLLO.md).

## Integrantes

- Marcelo Britos
- Javier Cabrera
- Rocco Salazar
- Alejo Riveros
- Luna
