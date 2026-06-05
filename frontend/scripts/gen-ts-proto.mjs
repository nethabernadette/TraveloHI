// Regenerate TypeScript proto stubs into src/proto/ using ts-proto.
// Cross-platform: invokes protoc via npx (which picks the .cmd shim on Windows
// automatically) and points it at the ts-proto plugin under node_modules.
//
// Output mode is `outputServices=grpc-web` so each service stub returns a
// browser-friendly client class that uses grpc-web for transport.

import { execSync } from "node:child_process";
import { mkdirSync } from "node:fs";
import { resolve, dirname } from "node:path";
import { fileURLToPath } from "node:url";

const here = dirname(fileURLToPath(import.meta.url));
const FRONTEND = resolve(here, "..");
const ROOT = resolve(FRONTEND, "..");
// Proto sources live under backend/proto/ after the backend/frontend split.
const PROTO_DIR = resolve(ROOT, "backend", "proto");
const OUT_DIR = resolve(FRONTEND, "src", "proto");

mkdirSync(OUT_DIR, { recursive: true });

// Only the protos the frontend actually consumes. Add more as new pages need them.
const PROTOS = [
  "common.proto",
  "auth.proto",
  "flight.proto",
  "hotel.proto",
  "search.proto",
  "wallet.proto",
  "booking.proto",
  "user.proto",
  "admin.proto",
  "chat.proto",
  "game.proto",
];

const isWin = process.platform === "win32";
const pluginExt = isWin ? ".cmd" : "";
const pluginPath = resolve(
  FRONTEND,
  "node_modules",
  ".bin",
  `protoc-gen-ts_proto${pluginExt}`,
);

// ts-proto options for browser/grpc-web mode:
//   outputClientImpl=grpc-web — emits `FooServiceClientImpl` that calls
//                                @improbable-eng/grpc-web at runtime
//   esModuleInterop=true       — better default-import ergonomics
//   useExactTypes=false        — accept extra fields gracefully (forward-compat)
//   useOptionals=messages      — message fields optional in TS, friendlier in handlers
//
// Don't set `outputServices=grpc-web` — that's not a valid value and silences services.
const opts = [
  "esModuleInterop=true",
  "useExactTypes=false",
  "useOptionals=messages",
  "outputClientImpl=grpc-web",
].join(",");

const cmd = [
  "protoc",
  `-I "${PROTO_DIR}"`,
  `--plugin=protoc-gen-ts_proto="${pluginPath}"`,
  `--ts_proto_out="${OUT_DIR}"`,
  `--ts_proto_opt=${opts}`,
  ...PROTOS,
].join(" ");

console.log(">>", cmd);
execSync(cmd, { stdio: "inherit", cwd: PROTO_DIR });
console.log("done — wrote stubs to", OUT_DIR);
