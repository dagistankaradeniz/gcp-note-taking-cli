// One web terminal tab: the Quillink CLI (quillink.wasm, built from
// ../cmd by build.sh) running in this Web Worker. The page talks to it
// with messages; the CLI reaches the page through quillinkHost (main.go).
//
// page -> worker  {type:"start", config, module?} | {type:"input", data}
//                 | {type:"resize", cols, rows} | {type:"token", token}
// worker -> page  {type:"output", data} | {type:"history", line}
//                 | {type:"transcript", lines}
//                 | {type:"download", name, data} | {type:"open", url}
//                 | {type:"end", reason} | {type:"error", message}
//
// The token lives only in this worker's memory: never stored, never
// logged, and replaced whenever the page renews it.
"use strict";

importScripts("wasm_exec.js");

let token = "";
let started = false;
// stdout and stderr of the running command (fd 1 and 2), read by the CLI
// through drain(); with --out, stdout goes to `redirected` instead.
let pending = [];
let redirecting = false;
let redirected = [];

function join(chunks) {
  let n = 0;
  for (const c of chunks) n += c.length;
  const out = new Uint8Array(n);
  let at = 0;
  for (const c of chunks) {
    out.set(c, at);
    at += c.length;
  }
  return out;
}

globalThis.fs.writeSync = function (fd, buf) {
  const copy = new Uint8Array(buf);
  if (fd === 1 && redirecting) redirected.push(copy);
  else if (fd === 1 || fd === 2) pending.push(copy);
  return buf.length;
};

globalThis.quillinkHost = {
  token: () => token,
  write(data) {
    postMessage({ type: "output", data }, [data.buffer]);
  },
  drain() {
    if (pending.length === 0) return null;
    const out = join(pending);
    pending = [];
    return out;
  },
  redirect(on) {
    redirecting = on;
    if (!on) redirected = [];
  },
  takeRedirected() {
    const out = join(redirected);
    redirected = [];
    return out;
  },
  download(name, data) {
    postMessage({ type: "download", name: String(name), data }, [data.buffer]);
  },
  open(url) {
    postMessage({ type: "open", url: String(url) });
  },
  // What may be kept of the output across a page reload (the session
  // leaves out anything that may show decrypted or secret content).
  transcript(lines) {
    postMessage({ type: "transcript", lines: Array.from(lines, String) });
  },
  history(line) {
    postMessage({ type: "history", line: String(line) });
  },
  end(reason) {
    postMessage({ type: "end", reason: String(reason) });
  },
  error(message) {
    postMessage({ type: "error", message: String(message) });
  },
};

// module: the CLI already compiled by the page (shared by every tab, so
// only the first one waits); fetched and compiled here when absent.
async function start(config, module) {
  token = config.token;
  globalThis.quillinkConfig = {
    apiBase: config.apiBase,
    production: !!config.production,
    cols: config.cols,
    rows: config.rows,
    dark: !!config.dark,
    history: Array.isArray(config.history) ? config.history.map(String) : [],
    transcript: Array.isArray(config.transcript) ? config.transcript.map(String) : [],
  };
  const go = new Go();
  // What a real terminal would tell the CLI: colours like iTerm2 or
  // Terminal.app. Nothing from the user's machine.
  go.env = { TERM: "xterm-256color", COLORTERM: "truecolor", LANG: "en_US.UTF-8" };
  go.argv = ["quillink"];
  const instance =
    module instanceof WebAssembly.Module
      ? await WebAssembly.instantiate(module, go.importObject)
      : (await WebAssembly.instantiateStreaming(fetch(new URL("quillink.wasm", self.location.href)), go.importObject))
          .instance;
  await go.run(instance);
}

onmessage = (event) => {
  const msg = event.data || {};
  switch (msg.type) {
    case "start":
      if (started) return;
      started = true;
      start(msg.config, msg.module).catch((err) => {
        postMessage({ type: "error", message: String(err && err.message ? err.message : err) });
        postMessage({ type: "end", reason: "error" });
      });
      return;
    case "input":
      if (typeof globalThis.quillinkInput === "function") globalThis.quillinkInput(String(msg.data));
      return;
    case "resize":
      if (typeof globalThis.quillinkResize === "function") globalThis.quillinkResize(msg.cols | 0, msg.rows | 0);
      return;
    case "token":
      token = String(msg.token || "");
      return;
  }
};
