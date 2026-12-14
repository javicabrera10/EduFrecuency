const byId = (id) => document.getElementById(id);
const status = (text) => {
  byId("status").textContent = text;
};
const roomQuery = new URLSearchParams(location.search).get("sala");
if (roomQuery) byId("room").value = roomQuery;
const ice = {
  iceServers: [
    { urls: "stun:stun.relay.metered.ca:80" },
    {
      urls: "turn:global.relay.metered.ca:80",
      username: "openrelayproject",
      credential: "openrelayproject",
    },
    {
      urls: "turn:global.relay.metered.ca:443?transport=tcp",
      username: "openrelayproject",
      credential: "openrelayproject",
    },
  ],
};
// generation invalida respuestas tardías de intentos de conexión ya cancelados.
let peer,
  call,
  silent,
  ctx,
  timeout,
  state = "idle",
  generation = 0;
const button = byId("listen"),
  audio = byId("audio"),
  retry = byId("retry");
function setState(next) {
  state = next;
  button.textContent =
    next === "idle" ? "🔊 ESCUCHAR EN VIVO" : "⏹ DEJAR DE ESCUCHAR";
  retry.hidden = next !== "blocked";
}
// Cierra los recursos de una escucha y restablece el botón para el próximo intento.
function cleanup(message) {
  generation++;
  clearTimeout(timeout);
  const oldCall = call,
    oldPeer = peer,
    oldSilent = silent,
    oldCtx = ctx;
  call = peer = silent = ctx = null;
  audio.pause();
  audio.srcObject = null;
  if (oldCall) oldCall.close();
  if (oldPeer) oldPeer.destroy();
  if (oldSilent) oldSilent.getTracks().forEach((track) => track.stop());
  if (oldCtx) oldCtx.close().catch(() => {});
  setState("idle");
  if (message) status(message);
}
button.onclick = async () => {
  if (state !== "idle") {
    cleanup("Dejaste de escuchar.");
    return;
  }
  if (byId("user").value !== "alumno" || byId("pass").value !== "4321") {
    status("Usuario o contraseña incorrectos");
    return;
  }
  const room = byId("room").value.trim();
  if (!/^[a-zA-Z0-9_-]{4,64}$/.test(room)) {
    status("Ingresá un código de sala válido");
    return;
  }
  const attempt = ++generation;
  setState("connecting");
  status("Conectando con la clase…");
  try {
    const currentCtx = new (window.AudioContext || window.webkitAudioContext)();
    ctx = currentCtx;
    await currentCtx.resume();
    if (attempt !== generation) return;
    silent = currentCtx.createMediaStreamDestination().stream;
    const currentPeer = new Peer({ config: ice });
    peer = currentPeer;
    timeout = setTimeout(() => {
      if (attempt === generation)
        cleanup("No se pudo conectar. Revisá internet y volvé a intentar.");
    }, 15000);
    currentPeer.on("open", () => {
      if (attempt !== generation) return;
      const currentCall = currentPeer.call("radio-aula-" + room, silent);
      call = currentCall;
      if (!currentCall) {
        cleanup("No se pudo iniciar la conexión");
        return;
      }
      currentCall.on("stream", async (remote) => {
        if (attempt !== generation) return;
        clearTimeout(timeout);
        audio.srcObject = remote;
        try {
          await audio.play();
          if (attempt === generation) {
            setState("listening");
            status("Escuchando en vivo 🎧");
          }
        } catch (_) {
          if (attempt === generation) {
            setState("blocked");
            status("Tocá el botón para reproducir el audio.");
          }
        }
      });
      currentCall.on("close", () => {
        if (attempt === generation) cleanup("La transmisión finalizó");
      });
      currentCall.on("error", () => {
        if (attempt === generation) cleanup("Se interrumpió el audio");
      });
    });
    currentPeer.on("error", (err) => {
      if (attempt === generation)
        cleanup(
          err.type === "peer-unavailable"
            ? "Todavía no hay una transmisión con ese código"
            : "Error de conexión: " + err.type,
        );
    });
  } catch (err) {
    if (attempt === generation)
      cleanup("No se pudo iniciar el audio: " + err.message);
  }
};

retry.onclick = async () => {
  const attempt = generation;
  try {
    await audio.play();
    if (attempt === generation) {
      setState("listening");
      status("Escuchando en vivo 🎧");
    }
  } catch (_) {
    if (attempt === generation)
      status("No se pudo reproducir el audio. Probá de nuevo.");
  }
};
