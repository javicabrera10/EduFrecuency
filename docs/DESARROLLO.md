# Guía de desarrollo

## Requisitos

Para ejecutar los binarios distribuidos solo hace falta un navegador compatible. Para modificar y compilar se necesita Go 1.23.6 o compatible y acceso a las dependencias indicadas en `go.mod` y `go.sum`. La primera descarga de dependencias requiere internet; las ejecuciones posteriores pueden usar la caché de Go. No hace falta instalar SQLite aparte.

## Estructura

Trabajar desde la carpeta `radio-aula-mvp`. Consultar [ARQUITECTURA.md](ARQUITECTURA.md) antes de modificar señalización, almacenamiento o red. `radio-aula-data/` es información de ejecución: no borrarla, no publicarla y no incluirla en una distribución. Respaldarla antes de migraciones.

## Ejecutar durante el desarrollo

```sh
go run . -listen :8443 -data ./radio-aula-data
```

Abrir `http://localhost:8443`. Este comando deja el proceso en la terminal y no abre el navegador automáticamente; `Ctrl+C` lo detiene. El ejecutable lanzado sin opciones abre el navegador predeterminado. Para iniciar una segunda copia usar otro puerto **y otro directorio de datos**, por ejemplo `-listen :18443 -data /tmp/radio-aula-prueba`.

Para pruebas HTTPS o distribución, consultar [LEEME.md](../LEEME.md). Las claves privadas generadas deben permanecer fuera del control de versiones y de los paquetes compartidos.

## Verificar

```sh
gofmt -w *.go
node --check web/app.js
node --check web/online.js
node --check public/app.js
go test ./...
go vet ./...
```

La prueba con 15 receptores envía paquetes Opus sintéticos por WebRTC dentro de una única máquina. Para cambios en audio hay que probar además iniciar, escuchar, detener, reconectar, desconectar internet, guardar y reproducir una grabación con dispositivos reales. El comportamiento con redes y navegadores diferentes puede variar.

## Compilar

```sh
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o radio-aula .
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -o radio-aula.exe .
```

Los binarios incorporan `web/` al compilar. Después de editar el panel local, recompilarlos para distribuir los cambios. `public/` no está dentro del panel embebido: la versión de Netlify tiene su propio despliegue. Preparar y revisar sus archivos antes de publicar. No mezclar la base de datos, grabaciones, certificados o claves en ese despliegue.

## API local

| Ruta | Acceso | Uso |
| --- | --- | --- |
| `POST /api/login` | Público | Crea una sesión temporal con credenciales de demostración. |
| `GET /api/ws` | Sesión | Señalización WebRTC entre profesor y oyentes. |
| `GET/POST /api/recordings` | Profesor | Lista o guarda grabaciones. |
| `GET /audio/{nombre}` | Profesor | Sirve una grabación. |
| `GET /api/logs` | Profesor | Devuelve hasta 200 eventos recientes. |
| `GET /api/lan-addresses` | Profesor | Devuelve IP privadas IPv4 locales. |
| `GET /api/qr?ip={ip}` | Profesor | Genera un QR para una IP local detectada. |

No registrar contraseñas ni claves. Las credenciales actuales y la validación del acceso remoto son demostraciones, no autenticación adecuada para datos privados.
