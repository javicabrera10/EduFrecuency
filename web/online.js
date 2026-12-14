/* Internet bridge: isolated from LAN signaling and recording. */
const onlineIce = {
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
let onlinePeer = null;
function onlineStatus(message) {
  document.getElementById("onlineStatus").textContent = "Internet: " + message;
}
// El puente remoto es independiente de la señalización local y comparte el mismo micrófono.
function startOnlineBroadcast(localStream) {
  const room = document.getElementById("room").value.trim();
  if (!/^[a-zA-Z0-9_-]{4,64}$/.test(room)) {
    onlineStatus("código de sala inválido; continúa el modo local");
    return;
  }
  if (typeof Peer === "undefined") {
    onlineStatus("biblioteca no disponible; continúa el modo local");
    return;
  }
  onlineStatus("conectando…");
  try {
    onlinePeer = new Peer("radio-aula-" + room, { config: onlineIce });
    onlinePeer.on("open", () =>
      onlineStatus("disponible para oyentes remotos"),
    );
    onlinePeer.on("call", (call) => {
      if (localStream.active) call.answer(localStream);
      else call.close();
    });
    onlinePeer.on("disconnected", () => {
      onlineStatus("desconectado; intentando reconectar");
      if (onlinePeer && !onlinePeer.destroyed) onlinePeer.reconnect();
    });
    onlinePeer.on("error", (err) =>
      onlineStatus("error " + err.type + "; la transmisión local continúa"),
    );
  } catch (e) {
    onlineStatus("no disponible; la transmisión local continúa");
  }
}
function stopOnlineBroadcast() {
  if (onlinePeer) {
    onlinePeer.destroy();
    onlinePeer = null;
  }
  onlineStatus("inactivo");
}
function publicLink() {
  try {
    const u = new URL(document.getElementById("publicUrl").value.trim());
    if (u.protocol !== "https:") throw Error();
    u.searchParams.set("sala", document.getElementById("room").value.trim());
    return u.toString();
  } catch (e) {
    return "";
  }
}
document.getElementById("room").value =
  localStorage.getItem("ra-room") ||
  Array.from(crypto.getRandomValues(new Uint8Array(6)), (b) =>
    b.toString(16).padStart(2, "0"),
  ).join("");
document.getElementById("publicUrl").value =
  localStorage.getItem("ra-public-url") ||
  "https://elaborate-basbousa-06bf8c.netlify.app/";
document.getElementById("copyPublic").onclick = async () => {
  let u = publicLink();
  if (!u) {
    onlineStatus("ingresá la dirección HTTPS pública de Netlify");
    return;
  }
  localStorage.setItem("ra-room", document.getElementById("room").value.trim());
  localStorage.setItem(
    "ra-public-url",
    document.getElementById("publicUrl").value.trim(),
  );
  try {
    await navigator.clipboard.writeText(u);
    onlineStatus("enlace público copiado");
  } catch (e) {
    prompt("Copiá el enlace público:", u);
  }
};
