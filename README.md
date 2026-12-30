# Fiber-Laser Millimeter Vector QR (`.SVG`) & NTAG215 NFC Signage Toolkit

[![Go Reference](https://pkg.go.dev/badge/github.com/moshu023/laser-qr-nfc-svg.svg)](https://pkg.go.dev/github.com/moshu023/laser-qr-nfc-svg)
[![License: MIT](https://img.shields.io/badge/License-MIT-amber.svg)](https://opensource.org/licenses/MIT)

Zero-dependency Node.js and Go geometry helpers for fiber-laser engraving scannable ISO/IEC 18004 QR codes onto **H62 Architectural Brushed Brass** and **304 Stainless Steel** in LightBurn and EZCAD, paired with ferrite-shielded **NTAG215 NFC** payload utilities.

Maintained by the hardware engineering studio at **[Gild Foundry](https://gildfoundry.com/)**.

---

## Free Interactive Browser Generators (Zero Watermark, No Signup)

Design, preview in 3D brushed brass or stealth 304 steel, and download production-ready `.PNG` mockups and `100x140mm` LightBurn/EZCAD `.SVG` laser proofs directly in your browser:

1. **[Pure-Vector Millimeter Laser QR Code Generator (`.SVG`)](https://gildfoundry.com/tools/laser-qr-svg-generator/)**: Outputs horizontal run-length welded single-`<path>` vector QR geometry (`15mm` to `100mm`), optional `#FF0000` red framing jig outlines, and dark-metal inverted ablation layers.
2. **[Guest WiFi QR & NFC Brass Table Sign Generator](https://gildfoundry.com/tools/wifi-qr-nfc-stand-generator/)**: Encodes native iOS and Android auto-join `WIFI:T:WPA;...;;` credentials 100% locally in your browser for boutique hotels, luxury Airbnbs, cafes, and executive boardrooms.
3. **[Appointment & Booking NFC Desk Stand Generator](https://gildfoundry.com/tools/booking-appointment-nfc-stand-generator/)**: Reception countertop tap-and-scan plaque customizer for Google Calendar Appointment Schedules, Calendly, Square Appointments, JaneApp, and Vagaro.
4. **[Google Review NFC & QR Brass Table Sign Generator](https://gildfoundry.com/tools/google-review-stand-generator/)**: 3D metallic review stand previewer for hospitality, salons, MedSpas, and private clinics.
5. **[Popl Teams & Mobilo Metal NFC Card 2-Year TCO Calculator](https://gildfoundry.com/compare/popl-mobilo-metal-card-alternative/)**: Compares per-seat SaaS digital business card subscriptions against flat-rate laser-engraved metal NFC team cards.

---

## Why Naive SVG QR Codes Fail Under MOPA & Fiber Lasers

Standard web QR libraries emit hundreds of separate `<rect>` tiles sharing coincident borders. When imported into **EZCAD2/3** or **LightBurn** hatch fills:

- Coincident edges trigger **double boundary passes** or XOR fill dropouts, scorching micro-ridges between dark modules on 1.5mm brass.
- Unescaped `;` or `:` characters in guest Wi-Fi passwords silently break iOS camera auto-join prompts.
- Adhering bare NTAG215 inlays directly against brass or 304 steel without a `0.2mm` sintered ferrite isolator detunes the `13.56 MHz` antenna via eddy currents.

Horizontal run-length path welding merges contiguous dark modules per row into clean, non-overlapping millimeter subpaths (`M x y h w v pitch h -w z`).

---

## Quick Start

### Node.js CLI & ES Module

```bash
git clone https://github.com/moshu023/laser-qr-nfc-svg.git
cd laser-qr-nfc-svg
npm test
node ./bin/laser-qr-nfc.mjs "CasaSolana_Guest" "Welcome2027"
```

### Go Package

```bash
go get github.com/moshu023/laser-qr-nfc-svg@v1.0.0
```

```go
uri := laserqr.BuildWiFiURI("WPA", "CasaSolana_Guest", "Welcome2027", false)
fits, usedBytes := laserqr.FitsNTAG215(uri)
pathD := laserqr.WeldMatrixToMillimeterPath(matrix, 23.0, 68.0, 54.0)
```

---

## Physical Custom Brass & 304 Steel Hardware

Need finished `100x140x1.5mm` Architectural Brushed Brass or Matte Stealth Black 304 Steel plaques seated in solid American Black Walnut with pre-encoded ferrite-shielded NTAG215 chips?

- Custom engraved physical sample stand: **$29 shipped** (100% credited toward any 10+ stand batch)
- 10+ stand & metal team card batches with 5-day DHL Express DDP: **[gildfoundry.com](https://gildfoundry.com/)**

## License

MIT
