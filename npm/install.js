#!/usr/bin/env node
// postinstall: download the prebuilt corren binary for this platform from the
// matching GitHub Release. The Go binary is the real CLI; this npm package is
// just a thin installer/launcher so `npm i -g @corren/cli` provides `corren`.
"use strict";
const fs = require("fs");
const path = require("path");
const https = require("https");

const pkg = require("./package.json");
const REPO = "amezianechayer/corren-cli";
const version = "v" + pkg.version;

const osMap = { linux: "linux", darwin: "darwin", win32: "windows" };
const archMap = { x64: "amd64", arm64: "arm64" };
const goos = osMap[process.platform];
const goarch = archMap[process.arch];

if (!goos || !goarch) {
  console.error(`@corren/cli: unsupported platform ${process.platform}/${process.arch}`);
  console.error("Build from source instead: https://github.com/" + REPO);
  process.exit(1);
}

const ext = process.platform === "win32" ? ".exe" : "";
const asset = `corren_${goos}_${goarch}${ext}`;
const url = `https://github.com/${REPO}/releases/download/${version}/${asset}`;
const binDir = path.join(__dirname, "bin");
const dest = path.join(binDir, "corren-bin" + ext);

function download(u, file, redirects, cb) {
  if (redirects > 10) return cb(new Error("too many redirects"));
  https
    .get(u, { headers: { "User-Agent": "corren-cli-installer" } }, (res) => {
      if (res.statusCode >= 300 && res.statusCode < 400 && res.headers.location) {
        res.resume();
        return download(res.headers.location, file, redirects + 1, cb);
      }
      if (res.statusCode !== 200) {
        res.resume();
        return cb(new Error(`download failed: HTTP ${res.statusCode} for ${u}`));
      }
      const out = fs.createWriteStream(file, { mode: 0o755 });
      res.pipe(out);
      out.on("finish", () => out.close(cb));
      out.on("error", cb);
    })
    .on("error", cb);
}

fs.mkdirSync(binDir, { recursive: true });
download(url, dest, 0, (err) => {
  if (err) {
    console.error(`@corren/cli: could not download the corren binary (${err.message}).`);
    console.error(`Expected release asset: ${url}`);
    console.error("You can build from source: https://github.com/" + REPO);
    process.exit(1);
  }
  try {
    fs.chmodSync(dest, 0o755);
  } catch (_) {}
  console.log(`@corren/cli: installed corren ${version} (${goos}/${goarch}).`);
});
