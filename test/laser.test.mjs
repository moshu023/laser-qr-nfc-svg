import test from "node:test";
import assert from "node:assert/strict";
import { buildWifiUri, checkNtag215Budget, weldMatrixToMillimeterPath } from "../bin/laser-qr-nfc.mjs";

test("escapes reserved WiFi QR characters and validates NTAG215 byte budget", () => {
  const uri = buildWifiUri({ security: "WPA", ssid: "Cafe:5G;Guest", password: "a;b,c\\d" });
  assert.equal(uri, "WIFI:T:WPA;S:Cafe\\:5G\\;Guest;P:a\\;b\\,c\\\\d;;");
  const b = checkNtag215Budget(uri);
  assert.equal(b.fits, true);
  assert.ok(b.remainingBytes > 400);
});

test("welds adjacent dark QR modules into single horizontal millimeter subpaths", () => {
  const matrix = [
    [true, true, false],
    [false, true, false],
    [true, false, true],
  ];
  const d = weldMatrixToMillimeterPath(matrix, 10, 20, 30);
  assert.ok(d.startsWith("M10.000 20.000h20.000v10.000h-20.000z"));
});
