

import { execSync } from "node:child_process";
import { mkdirSync } from "node:fs";
import { resolve, dirname } from "node:path";
import { fileURLToPath } from "node:url";

const here = dirname(fileURLToPath(import.meta.url));
const FRONTEND = resolve(here, "..");
const ROOT = resolve(FRONTEND, "..");

const PROTO_DIR = resolve(ROOT, "backend", "proto");
const OUT_DIR = resolve(FRONTEND, "src", "proto");

mkdirSync(OUT_DIR, { recursive: true });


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
