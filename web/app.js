const $ = (id) => document.getElementById(id);
let ws,
  role,
  stream,
  recorder,
  chunks = [],
  peers = {},
  pendingIce = {},
  myid,
  active = false;
// Los candidatos pueden llegar antes de la oferta; se aplican cuando existe la descripción remota.
async function flushIce(id) {
  const pc = peers[id];
  if (!pc || !pc.remoteDescription) return;
  for (const candidate of pendingIce[id] || [])
    await pc.addIceCandidate(candidate);
  delete pendingIce[id];
}
const status = (t) => ($("status").textContent = t);
function send(o) {
  if (ws && ws.readyState === WebSocket.OPEN) ws.send(JSON.stringify(o));
  else status("Sin conexión con el servidor. Recargá la página.");
}
$("enter").onclick = async () => {
  try {
    let r = await fetch("/api/login", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ user: $("user").value, pass: $("pass").value }),
    });
    if (!r.ok) throw Error(await r.text());
    role = (await r.json()).role;
    $("login").classList.add("hidden");
    $("app").classList.remove("hidden");
    $(role === "profesor" ? "teacher" : "student").classList.remove("hidden");
    $("identity").textContent = "Ingresaste como " + role;
    connect();
    if (role === "profesor") {
      loadLanAddresses();
      loadRecordings();
      loadLogs();
    }
  } catch (e) {
    alert(e.message);
  }
};
function connect() {
  ws = new WebSocket(
    (location.protocol === "https:" ? "wss://" : "ws://") +
      location.host +
      "/api/ws",
  );
  ws.onopen = () => status("Conectado al servidor");
  ws.onclose = () =>
    status(
      "Conexión con el servidor interrumpida. Recargá para volver a conectar.",
    );
  ws.onerror = () => status("No se pudo conectar al servidor");
  ws.onmessage = async (e) => {
    let m = JSON.parse(e.data);
    try {
      switch (m.type) {
        case "hello":
          myid = m.from;
          break;
        case "busy":
          status("Ya hay una transmisión activa");
          await finish(false);
          break;
        case "broadcasting":
          status("Transmitiendo y grabando");
          break;
        case "listener": {
          let p = makePeer(m.from);
          for (let t of stream.getTracks()) p.addTrack(t, stream);
          await p.setLocalDescription(await p.createOffer());
          send({ type: "offer", to: m.from, data: p.localDescription });
          break;
        }
        case "offer": {
          let p = makePeer(m.from);
          await p.setRemoteDescription(m.data);
          await flushIce(m.from);
          await p.setLocalDescription(await p.createAnswer());
          send({ type: "answer", to: m.from, data: p.localDescription });
          break;
        }
        case "answer":
          if (peers[m.from]) {
            await peers[m.from].setRemoteDescription(m.data);
            await flushIce(m.from);
          }
          break;
        case "ice":
          if (peers[m.from]?.remoteDescription)
            await peers[m.from].addIceCandidate(m.data);
          else (pendingIce[m.from] ??= []).push(m.data);
          break;
        case "offline":
          status("Todavía no hay una transmisión");
          break;
        case "ended":
          Object.values(peers).forEach((p) => p.close());
          peers = {};
          status("La transmisión finalizó");
          break;
      }
    } catch (err) {
      status("Error de conexión: " + err.message);
    }
  };
}
function makePeer(id) {
  if (peers[id]) peers[id].close();
  let p = new RTCPeerConnection({ iceServers: [] });
  peers[id] = p;
  p.onicecandidate = (e) => {
    if (e.candidate) send({ type: "ice", to: id, data: e.candidate });
  };
  p.ontrack = (e) => {
    $("audio").srcObject = e.streams[0];
    $("audio")
      .play()
      .catch(() => status("Tocá reproducir para escuchar"));
    status("Recibiendo audio en vivo");
  };
  p.onconnectionstatechange = () => {
    if (p.connectionState === "failed")
      status("No se pudo establecer audio. Revisá la red Wi-Fi.");
  };
  return p;
}
$("start").onclick = async () => {
  try {
    if (!ws || ws.readyState !== WebSocket.OPEN)
      throw Error("no hay conexión con el servidor local");
    if (!navigator.mediaDevices?.getUserMedia)
      throw Error("El micrófono requiere HTTPS confiable o localhost");
    stream = await navigator.mediaDevices.getUserMedia({ audio: true });
    chunks = [];
    recorder = new MediaRecorder(stream);
    recorder.ondataavailable = (e) => {
      if (e.data.size) chunks.push(e.data);
    };
    recorder.start(1000);
    active = true;
    $("room").disabled = true;
    $("start").disabled = true;
    $("stop").disabled = false;
    send({ type: "broadcast" });
    startOnlineBroadcast(stream);
  } catch (e) {
    status("No se pudo iniciar: " + e.message);
  }
};
// Detener el vivo también finaliza el grabador; solo entonces se sube el audio al servidor.
async function finish(save = true) {
  if (!active) return;
  active = false;
  stopOnlineBroadcast();
  send({ type: "stop" });
  Object.values(peers).forEach((p) => p.close());
  peers = {};
  if (recorder && recorder.state !== "inactive") {
    await new Promise((resolve) => {
      recorder.onstop = resolve;
      recorder.stop();
    });
  }
  stream?.getTracks().forEach((t) => t.stop());
  $("room").disabled = false;
  $("start").disabled = false;
  $("stop").disabled = true;
  if (save && chunks.length) {
    status("Guardando grabación...");
    try {
      let r = await fetch("/api/recordings", {
        method: "POST",
        headers: { "Content-Type": recorder.mimeType },
        body: new Blob(chunks, { type: recorder.mimeType }),
      });
      if (!r.ok) throw Error(await r.text());
      status("Grabación guardada");
      loadRecordings();
      loadLogs();
    } catch (e) {
      status("No se pudo guardar: " + e.message);
    }
  } else status("Transmisión finalizada");
}
$("stop").onclick = () => finish();
$("listen").onclick = () => {
  send({ type: "listen" });
  status("Conectando con la transmisión...");
};
$("copy").onclick = () =>
  navigator.clipboard
    .writeText($("link").textContent)
    .then(() => status("Enlace copiado"))
    .catch(() => status("Copiá el enlace mostrado arriba"));
$("lanAddress").onchange = updateLanLink;
function updateLanLink() {
  let ip = $("lanAddress").value;
  if (!ip) {
    $("link").textContent =
      "No se encontró una dirección local. Conectá la computadora al Wi-Fi.";
    $("copy").disabled = true;
    $("qr").removeAttribute("src");
    return;
  }
  let address = new URL(location.origin);
  address.hostname = ip;
  $("link").textContent = address.origin;
  $("copy").disabled = false;
  $("qr").src = "/api/qr?ip=" + encodeURIComponent(ip) + "&v=" + Date.now();
}
async function loadLanAddresses() {
  try {
    let r = await fetch("/api/lan-addresses");
    if (!r.ok) throw Error();
    let ips = await r.json();
    let select = $("lanAddress");
    select.replaceChildren();
    for (let ip of ips) {
      let option = document.createElement("option");
      option.value = ip;
      option.textContent = ip;
      select.append(option);
    }
    if (ips.includes(location.hostname)) select.value = location.hostname;
    updateLanLink();
  } catch (e) {
    $("link").textContent = "No se pudo obtener la dirección local";
    $("copy").disabled = true;
  }
}
$("refresh").onclick = loadRecordings;
$("refreshLogs").onclick = loadLogs;
async function loadRecordings() {
  try {
    let a = await (await fetch("/api/recordings")).json();
    $("recordings").replaceChildren();
    for (let x of a) {
      let li = document.createElement("li"),
        link = document.createElement("a");
      link.href = "/audio/" + encodeURIComponent(x.name);
      link.textContent = x.created + " · " + Math.ceil(x.size / 1024) + " KB";
      link.target = "_blank";
      li.append(link);
      $("recordings").append(li);
    }
    if (!a.length) $("recordings").textContent = "Todavía no hay grabaciones.";
  } catch (e) {
    status("No se pudieron cargar las grabaciones");
  }
}
async function loadLogs() {
  try {
    let a = await (await fetch("/api/logs")).json();
    $("logs").replaceChildren();
    for (let x of a) {
      let li = document.createElement("li");
      li.textContent = x.at + " · " + x.kind + " " + x.detail;
      $("logs").append(li);
    }
  } catch (e) {
    status("No se pudieron cargar los registros");
  }
}
