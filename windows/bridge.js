/* Pont entre l'interface et le programme Windows (remplace le code Android) */
window.AMP_DESKTOP = true;
(function(){
  let chain = Promise.resolve();
  const post = (path, body) => { chain = chain.then(() => fetch(path, {method:"POST", headers:{"X-Amp":"1"}, body: body || ""})).catch(()=>{}); };
  window.Amp = {
    connect: (h, p) => post("/api/connect", h + ":" + p),
    disconnect: () => post("/api/disconnect"),
    send: c => post("/api/send", c),
    discover: port => post("/api/discover", String(port)),
    isConnected: () => false, setHardwareVolume(){}, vibrate(){}
  };
  const es = new EventSource("/api/events");
  es.onmessage = e => { const m = JSON.parse(e.data); if (window.onAmp) window.onAmp(m.t, m.d); };
})();
