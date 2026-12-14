# Radio Aula — prototipo para pruebas

Documentación técnica: [arquitectura](docs/ARQUITECTURA.md) y [guía de desarrollo](docs/DESARROLLO.md).

Servidor Go con audio WebRTC local, puente de demostración para oyentes por internet, grabaciones, eventos en SQLite y una página pública preparada para Netlify. Los ejecutables incluidos son para computadoras x86-64 (64 bits), no ARM.

## Iniciar el servidor

- Linux Lubuntu: hacer doble clic en `radio-aula` o abrir una terminal en la carpeta y ejecutar `./radio-aula`. El programa abre el panel en el navegador predeterminado. Si se inicia nuevamente, abre el panel de la instancia que ya estaba funcionando.
- Windows: hacer doble clic en `radio-aula.exe` o abrir PowerShell en la carpeta y ejecutar `.\radio-aula.exe`. El programa abre el panel en el navegador predeterminado.
- Si el panel no se abre automáticamente, en la computadora servidora abrir `http://localhost:8443`. Los celulares de la misma red pueden abrir `http://IP-DE-LA-COMPUTADORA:8443`, sustituyendo la IP por la dirección real de la computadora.
- Accesos de prueba: `profesor` / `1234` y `alumno` / `4321`. Son públicos: no protegen una clase privada ni sirven como autenticación real.
- El panel muestra las direcciones de red disponibles. Elegí la IP del Wi-Fi al que también está conectado el celular; el enlace y el QR usan esa dirección en lugar de `localhost`. Si hay varias redes, verificá que el celular esté conectado a la correcta.

La red debe permitir que los dispositivos hablen entre sí; algunas redes de invitados lo impiden. El firewall de la computadora debe permitir el puerto correspondiente. Las grabaciones y la base se guardan en `radio-aula-data` en el directorio de ejecución.

## Micrófono desde celulares y HTTPS local

Escuchar por HTTP local puede ser posible, pero capturar el micrófono desde `http://IP-LOCAL` normalmente falla porque los navegadores exigen un contexto seguro. `http://localhost` sí sirve para usar el micrófono desde la propia computadora. Para transmitir desde un celular se puede usar un certificado local confiado por ese celular:

1. Elegí una IP fija o reservada para la computadora en la red del aula, por ejemplo `192.168.1.10`.
2. En la computadora, ejecutar `./radio-aula -init-cert certs -host 192.168.1.10` (en Windows usar `.\radio-aula.exe`). La carpeta debe ser nueva; no se sobrescriben certificados existentes.
3. Instalar **solo** `certs/ca.pem` como autoridad de confianza en cada teléfono que deba abrir HTTPS. Las opciones y compatibilidad varían según versión de Android/Chrome e iOS/Safari, y aún deben verificarse en los dispositivos reales. Confiar en una CA autoriza certificados emitidos por ella: proteger su clave, retirar la CA al terminar las pruebas y no usarla para otros fines. Nunca compartir `ca-key.pem` ni `server-key.pem`.
4. Iniciar con `./radio-aula -cert certs/server.pem -key certs/server-key.pem` (en Windows, `.\radio-aula.exe`). Abrir `https://192.168.1.10:8443` usando exactamente la IP elegida. Si cambia la IP, hay que generar una nueva configuración y volver a instalar la CA.

No se han instalado certificados automáticamente ni se ha verificado su confianza en teléfonos concretos. No continuar ante una advertencia de certificado.

## Oyentes por internet

La página pública está en https://elaborate-basbousa-06bf8c.netlify.app/ y su dirección aparece por defecto en el panel. El profesor comparte el enlace público generado con el código de sala. La carpeta `public` contiene los archivos publicados. Al iniciar el vivo, el mismo audio se ofrece en la red local y a la página pública mediante PeerJS.

La ruta por internet depende de un servicio externo de señalización PeerJS y de servicios STUN/TURN de demostración. Pueden fallar, imponer límites o no funcionar en una red determinada; no se garantiza la disponibilidad ni existe una cuenta propia configurada. Se comprobó el puente mediante PeerJS con un tono sintético y la página publicada en Netlify desde esta computadora; aún falta probarlo desde otra red y con un micrófono real. Si se corta internet, las conexiones remotas se pierden; el camino local es independiente mientras el Wi-Fi y el servidor sigan funcionando. Tras recuperar internet, las conexiones remotas pueden necesitar reintento manual.

## Alcance de las pruebas y límites

La prueba automatizada conectó 15 oyentes WebRTC **simulados en una sola computadora**; cada uno recibió al menos 250 paquetes Opus por la señalización local. No equivale a 15 celulares ni demuestra calidad de voz, duración de batería, capacidad de Wi-Fi, comportamiento móvil o transmisión externa.

El teléfono o la computadora emisora mantiene una conexión de audio por oyente y puede saturarse. No se han probado Android/Chrome ni iPhone/Safari, ni una transmisión mixta con internet y sin internet. La grabación se guarda en memoria del navegador hasta finalizar; si se cierra o falla se pierde. Límite de subida: 512 MiB. Los logs conservan aproximadamente los últimos 10.000 eventos. Las sesiones se pierden al reiniciar.

Para reconstruir: `CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o radio-aula .` y `CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -o radio-aula.exe .`. Ejecutar `go test ./...` para la prueba local simulada.
