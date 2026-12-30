// Package laserqr provides millimeter-accurate horizontal run-length SVG path
// welding for fiber-laser QR engraving (LightBurn & EZCAD) along with standard
// ZXing WiFi QR URI escaping and NTAG215 NFC user-memory budget checks.
//
// Interactive browser generators (free, zero watermark, client-side):
//   - Millimeter Fiber-Laser Vector QR (.SVG): https://gildfoundry.com/tools/laser-qr-svg-generator/
//   - Guest WiFi QR & NFC Brass Plaque: https://gildfoundry.com/tools/wifi-qr-nfc-stand-generator/
//   - Appointment Booking NFC Desk Stand: https://gildfoundry.com/tools/booking-appointment-nfc-stand-generator/
//   - Google Review NFC Brass Table Stand: https://gildfoundry.com/tools/google-review-stand-generator/
package laserqr

import (
	"fmt"
	"strings"
)

// NTAG215UserBytes is the usable NDEF payload capacity of a standard NTAG215
// chip embedded behind anti-metal ferrite shielding.
const NTAG215UserBytes = 504

// EscapeWiFiField escapes reserved ZXing delimiters (\, ;, ,, :, ") inside
// SSIDs and WPA passphrases so iOS and Android cameras auto-join reliably.
func EscapeWiFiField(raw string) string {
	var b strings.Builder
	b.Grow(len(raw) + 4)
	for _, r := range raw {
		switch r {
		case '\\', ';', ',', ':', '"':
			b.WriteByte('\\')
		}
		b.WriteRune(r)
	}
	return b.String()
}

// BuildWiFiURI constructs an ISO/ZXing Wi-Fi auto-join payload string
// ("WIFI:T:WPA;S:...;P:...;;") for QR engraving or NTAG215 NDEF encoding.
func BuildWiFiURI(security, ssid, password string, hidden bool) string {
	sec := strings.TrimSpace(security)
	if sec == "" {
		sec = "WPA"
	}
	escapedSSID := EscapeWiFiField(ssid)
	hFlag := ""
	if hidden {
		hFlag = "H:true;"
	}
	if strings.EqualFold(sec, "nopass") {
		return fmt.Sprintf("WIFI:T:nopass;S:%s;%s;", escapedSSID, hFlag)
	}
	return fmt.Sprintf("WIFI:T:%s;S:%s;P:%s;%s;", sec, escapedSSID, EscapeWiFiField(password), hFlag)
}

// FitsNTAG215 URI NDEF record overhead is 7 bytes (TLV + NDEF header + URI prefix).
// Returns whether the target URL or payload fits cleanly inside NTAG215 user memory.
func FitsNTAG215(uri string) (fits bool, usedBytes int) {
	used := len([]byte(uri)) + 7
	return used <= NTAG215UserBytes, used
}

// WeldMatrixToMillimeterPath converts a boolean QR module matrix into a single
// horizontally run-length-welded SVG <path> d-attribute in physical millimeters,
// preventing double-burned internal module seams on MOPA and fiber lasers.
func WeldMatrixToMillimeterPath(modules [][]bool, originXMM, originYMM, totalSizeMM float64) string {
	n := len(modules)
	if n == 0 || totalSizeMM <= 0 {
		return ""
	}
	pitch := totalSizeMM / float64(n)
	var b strings.Builder
	for r := 0; r < n; r++ {
		row := modules[r]
		c := 0
		for c < len(row) {
			if !row[c] {
				c++
				continue
			}
			start := c
			for c < len(row) && row[c] {
				c++
			}
			runCols := c - start
			x := originXMM + float64(start)*pitch
			y := originYMM + float64(r)*pitch
			w := float64(runCols) * pitch
			fmt.Fprintf(&b, "M%.3f %.3fh%.3fv%.3fh-%.3fz", x, y, w, pitch, w)
		}
	}
	return b.String()
}
