#!/usr/bin/env node

export const NTAG215_USER_BYTES = 504;

export function escapeWifiField(raw = "") {
  return String(raw).replace(/([\\;,:"])/g, "\\$1");
}

export function buildWifiUri({ security = "WPA", ssid = "", password = "", hidden = false } = {}) {
  const cleanSec = security || "WPA";
  const s = escapeWifiField(ssid);
  const h = hidden ? "H:true;" : "";
  if (cleanSec.toLowerCase() === "nopass") {
    return `WIFI:T:nopass;S:${s};${h};`;
  }
  return `WIFI:T:${cleanSec};S:${s};P:${escapeWifiField(password)};${h};`;
}

export function checkNtag215Budget(uri = "") {
  const byteLen = Buffer.byteLength(String(uri), "utf8") + 7;
  return {
    fits: byteLen <= NTAG215_USER_BYTES,
    usedBytes: byteLen,
    remainingBytes: NTAG215_USER_BYTES - byteLen,
  };
}

export function weldMatrixToMillimeterPath(modules, originX = 0, originY = 0, sizeMm = 30) {
  const n = Array.isArray(modules) ? modules.length : 0;
  if (!n || sizeMm <= 0) return "";
  const pitch = sizeMm / n;
  const parts = [];
  for (let r = 0; r < n; r++) {
    const row = modules[r];
    let c = 0;
    while (c < row.length) {
      if (!row[c]) {
        c++;
        continue;
      }
      const start = c;
      while (c < row.length && row[c]) c++;
      const x = (originX + start * pitch).toFixed(3);
      const y = (originY + r * pitch).toFixed(3);
      const w = ((c - start) * pitch).toFixed(3);
      const h = pitch.toFixed(3);
      parts.push(`M${x} ${y}h${w}v${h}h-${w}z`);
    }
  }
  return parts.join("");
}

if (import.meta.url === `file://${process.argv[1]}`) {
  const ssid = process.argv[2] || "CasaSolana_Guest";
  const password = process.argv[3] || "Welcome2027";
  const uri = buildWifiUri({ security: "WPA", ssid, password });
  const budget = checkNtag215Budget(uri);
  console.log(JSON.stringify({ uri, ntag215: budget }, null, 2));
}
