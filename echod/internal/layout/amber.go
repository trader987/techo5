//go:build !dot && !spot && !panel

package layout

import (
	"crypto/sha256"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// The Lenovo Smart Display 8 (SD-8501F, Android Things codename "amber") on the Show build: a
// Qualcomm APQ8053 on Lenovo's own 32-bit 4.9 kernel (left in boot_a, as the Smart Clock's is), an
// 800 by 1280 portrait panel (Himax HX83100A, DSI video mode) in a 1280 by 800 landscape device, a
// Himax touch controller, two digital microphones on the codec's decimators, a TI TAS5825M amplifier
// on the quaternary MI2S that user space sets up, and a microphone slide switch. It is the ThinkSmart
// View's SoC, panel and microphones, but on the vendor kernel: no gpio-keys, the panel through MDSS's
// fbdev, and the audio DSP's legacy control names.
//
// Its device tree is Qualcomm's reference board's: "qcom,apq8053-lite-dragonboard", "qcom,apq8053",
// "qcom,dragonboard" (model "APQ8053 Lite DragonBoard V2.1"), read off a unit 2026-12-20. No Echo in
// this build is a Qualcomm part, and the ThinkSmart View runs TECHO5's mainline kernel, whose tree says
// "lenovo,cd-18781y", so that is the answer.
const amberCompatible = "qcom,apq8053-lite-dragonboard"

// Amber is whether this is the Lenovo Smart Display 8.
func Amber() bool { return Board == boardAmber }

// AmberGPIO reads a TLMM or PMIC line through the sysfs GPIO interface, exporting it first if no one
// has: 1 is true. The Smart Display's kernel has no gpio-keys, so its volume keys (85, 1019) and its
// microphone switch (86) are read this way (buttons, privacy), as Lenovo's OEM app read them through
// Android Things' peripheral manager.
func AmberGPIO(n int) (bool, error) {
	path := fmt.Sprintf("/sys/class/gpio/gpio%d/value", n)
	if _, err := os.Stat(path); err != nil {
		_ = os.WriteFile("/sys/class/gpio/export", []byte(strconv.Itoa(n)), 0o200)
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return false, fmt.Errorf("gpio %d: %w", n, err)
	}
	return strings.TrimSpace(string(b)) == "1", nil
}

// The Smart Display has no idme. Its factory MAC is made from the eMMC's CID, as the ThinkSmart View's
// is (with a name of its own in the hash), so a unit keeps one name in Home Assistant whatever its
// Wi-Fi does on a given boot. Without one the API service does not start (first boot, 2026-12-20).
func init() {
	if Board != boardAmber {
		return
	}
	boardIdme = func(name string) (string, bool) {
		if name != "mac_addr" {
			return "", false
		}
		b, err := os.ReadFile(emmcCID)
		if err != nil {
			return "", false
		}
		return amberMAC(string(b))
	}
}

// amberMAC is the address a CID (32 hex digits, as the kernel prints it) gives: the first six bytes of
// a SHA-256 over it, marked locally administered and unicast.
func amberMAC(cid string) (string, bool) {
	cid = strings.ToLower(strings.TrimSpace(cid))
	if len(cid) != 32 || strings.Trim(cid, "0123456789abcdef") != "" {
		return "", false
	}
	h := sha256.Sum256([]byte("techo5-amber-mac:" + cid))
	h[0] = h[0]&0xfc | 0x02
	return fmt.Sprintf("%02x:%02x:%02x:%02x:%02x:%02x", h[0], h[1], h[2], h[3], h[4], h[5]), true
}
