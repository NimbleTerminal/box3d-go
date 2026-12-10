// Node.js executor for GOOS=js GOARCH=wasm Go test binaries using box3d.wasm.
import { execFileSync } from 'node:child_process';
import fs from 'node:fs';
import { createRequire } from 'node:module';
import os from 'node:os';
import path from 'node:path';
import { fileURLToPath, pathToFileURL } from 'node:url';

const require = createRequire(import.meta.url);
globalThis.require = require;
globalThis.fs = fs;
globalThis.path = path;

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const rootDir = path.resolve(__dirname, '..');

const goroot = execFileSync('go', ['env', 'GOROOT'], { encoding: 'utf8' }).trim();
let wasmExecPath = path.join(goroot, 'lib', 'wasm', 'wasm_exec.js');
if (!fs.existsSync(wasmExecPath)) {
  wasmExecPath = path.join(goroot, 'misc', 'wasm', 'wasm_exec.js');
}
require(wasmExecPath);

const shimPath = path.join(rootDir, 'cmd', 'box3d-wasm-assets', 'assets', 'box3d-shim.js');
const wasmFile = process.env.BOX3D_WASM_DOUBLE === '1' ? 'box3d_double.wasm' : 'box3d.wasm';
const box3dWasmPath = path.join(rootDir, 'cmd', 'box3d-wasm-assets', 'assets', wasmFile);
const { instantiateBox3DWasm } = await import(pathToFileURL(shimPath).href);
await instantiateBox3DWasm(fs.readFileSync(box3dWasmPath));

if (process.argv.length < 3) {
  console.error('usage: run_wasm_test.sh [wasm binary] [arguments]');
  process.exit(1);
}

const go = new globalThis.Go();
go.argv = process.argv.slice(2);
go.env = Object.assign({ TMPDIR: os.tmpdir() }, process.env);
go.exit = process.exit;

const result = await WebAssembly.instantiate(fs.readFileSync(process.argv[2]), go.importObject);
process.on('exit', (code) => {
  if (code === 0 && !go.exited) {
    go._pendingEvent = { id: 0 };
    go._resume();
  }
});
await go.run(result.instance);
