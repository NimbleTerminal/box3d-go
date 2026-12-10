// SPDX-License-Identifier: MIT
// Browser & Node.js loader for the Box3D WASI reactor (box3d.wasm).

let initPromise = null;

export function instantiateBox3DWasm(source) {
  let memory = null;
  const decoder = new TextDecoder();

  const wasiBase = {
    fd_close: () => 0,
    fd_fdstat_get: (_fd, statPtr) => {
      if (memory && statPtr) {
        new Uint8Array(memory.buffer, statPtr >>> 0, 24).fill(0);
      }
      return 0;
    },
    fd_fdstat_set_flags: () => 52, // ENOSYS
    fd_prestat_get: () => 8, // EBADF (terminates WASI preopen scan)
    fd_prestat_dir_name: () => 8,
    fd_read: () => 52,
    path_open: () => 52,
    sched_yield: () => 0,
    poll_oneoff: () => 0,
    fd_seek: (_fd, _offset, _whence, newOffsetPtr) => {
      if (memory && newOffsetPtr) {
        new DataView(memory.buffer).setBigUint64(newOffsetPtr >>> 0, 0n, true);
      }
      return 0;
    },
    fd_write: (fd, iovsPtr, iovsLen, nwrittenPtr) => {
      if (!memory) return 0;
      const view = new DataView(memory.buffer);
      const bytes = new Uint8Array(memory.buffer);
      let total = 0;
      let text = '';
      for (let i = 0; i < iovsLen; i++) {
        const ptr = view.getUint32((iovsPtr + i * 8) >>> 0, true);
        const len = view.getUint32((iovsPtr + i * 8 + 4) >>> 0, true);
        if (len > 0) {
          text += decoder.decode(bytes.subarray(ptr, ptr + len), { stream: true });
          total += len;
        }
      }
      text += decoder.decode();
      if (text) {
        (fd === 2 ? console.warn : console.log)(text.replace(/\n$/, ''));
      }
      if (nwrittenPtr) {
        view.setUint32(nwrittenPtr >>> 0, total, true);
      }
      return 0;
    },
    environ_sizes_get: (countPtr, bufSizePtr) => {
      if (memory) {
        const view = new DataView(memory.buffer);
        view.setUint32(countPtr >>> 0, 0, true);
        view.setUint32(bufSizePtr >>> 0, 0, true);
      }
      return 0;
    },
    environ_get: () => 0,
    clock_time_get: (_id, _precision, timePtr) => {
      if (memory && timePtr) {
        const ns = BigInt(Math.round(performance.now() * 1e6));
        new DataView(memory.buffer).setBigUint64(timePtr >>> 0, ns, true);
      }
      return 0;
    },
    proc_exit: (code) => {
      throw new Error(`box3d.wasm exited with code ${code}`);
    },
  };
  const wasi = new Proxy(wasiBase, {
    get: (target, prop) => (prop in target ? target[prop] : () => 52),
  });

  const env = {
    box3d_host_callback: (kind, world0, ptr, size) => {
      if (typeof globalThis.__box3dHostCallback === 'function') {
        return globalThis.__box3dHostCallback(kind | 0, world0 | 0, ptr >>> 0, size | 0) | 0;
      }
      return 0;
    },
  };

  const imports = { wasi_snapshot_preview1: wasi, env };

  const finalize = (result) => {
    const instance = result.instance || result;
    memory = instance.exports.memory;
    if (typeof instance.exports._initialize === 'function') {
      instance.exports._initialize();
    }
    globalThis.__box3d = instance.exports;
    return instance.exports;
  };

  if (source instanceof ArrayBuffer || ArrayBuffer.isView(source)) {
    return WebAssembly.instantiate(source, imports).then(finalize);
  }
  const fetchBytes = async () => {
    const resp = await fetch(source);
    if (!resp.ok) {
      throw new Error(`Failed to fetch box3d.wasm (${resp.status})`);
    }
    return WebAssembly.instantiate(await resp.arrayBuffer(), imports);
  };
  if (typeof WebAssembly.instantiateStreaming === 'function') {
    return WebAssembly.instantiateStreaming(fetch(source), imports)
      .catch(fetchBytes)
      .then(finalize);
  }
  return fetchBytes().then(finalize);
}

export function loadBox3DWasm(url = new URL('./box3d.wasm', import.meta.url)) {
  if (!initPromise) {
    initPromise = instantiateBox3DWasm(url);
    globalThis.__box3dReady = initPromise;
  }
  return initPromise;
}

export const initBox3D = loadBox3DWasm;
