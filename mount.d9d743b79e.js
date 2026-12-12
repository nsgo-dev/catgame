// Written by nsgo: the page runs the app.
import { mount } from "./nsgo.8aeb4bb823.js";
document.addEventListener("gesturestart", (e) => e.preventDefault());
mount(null, null, { config: {"version":"0.12.0","release":true,"wasm":"app.7d87d9a39e.wasm","wasmSize":83092419,"wasmGzip":"app.7d87d9a39e.wasm.gzip","wasmGzipSize":58187433,"exec":"wasm_exec.0c949f4996.js","worker":"nsgo-worker.1ccbddb1a2.js","loader":"nsgo.8aeb4bb823.js","resources":{"THIRD_PARTY_NOTICES.txt":"THIRD_PARTY_NOTICES.e020957dbb.txt"}} }).catch((e) => {
  console.error(e);
  const message = document.createElement("pre");
  message.textContent = "The app could not be loaded: " + e.message;
  message.style.cssText = "margin:20px;white-space:pre-wrap;font:13px ui-monospace,monospace;color:var(--nsgo-launch-ink)";
  document.body.append(message);
});
