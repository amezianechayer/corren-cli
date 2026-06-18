#!/usr/bin/env node
// Thin launcher: exec the platform binary downloaded by install.js, forwarding
// args, stdio and the exit code.
"use strict";
const path = require("path");
const { spawnSync } = require("child_process");

const ext = process.platform === "win32" ? ".exe" : "";
const bin = path.join(__dirname, "corren-bin" + ext);

const res = spawnSync(bin, process.argv.slice(2), { stdio: "inherit" });
if (res.error) {
  if (res.error.code === "ENOENT") {
    console.error("@corren/cli: binary not found — reinstall with `npm install -g @corren/cli`.");
  } else {
    console.error("@corren/cli:", res.error.message);
  }
  process.exit(1);
}
process.exit(res.status === null ? 1 : res.status);
