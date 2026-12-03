package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
)

func main() {
	outDir := filepath.Join("internal", "assets")
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		fatalf("mkdir %s: %v", outDir, err)
	}

	// macOS template icons (black + alpha, 44x44 for crisp Retina @2x menu bar).
	activeTemplate := renderTrayIcon(44, true, false)
	pausedTemplate := renderTrayIcon(44, false, false)

	// Color icons for Linux (64x64) and Windows ICO (32x32).
	activeColor64 := renderTrayIcon(64, true, true)
	pausedColor64 := renderTrayIcon(64, false, true)
	activeColor32 := renderTrayIcon(32, true, true)
	pausedColor32 := renderTrayIcon(32, false, true)

	// High-res app icons (512x512 for macOS .icns/Linux desktop, 256x256 for Windows ICO/winres).
	appIcon := renderAppIcon(512)
	appIcon256 := renderAppIcon(256)

	writePNG(filepath.Join(outDir, "tray_active.png"), activeTemplate)
	writePNG(filepath.Join(outDir, "tray_paused.png"), pausedTemplate)
	writePNG(filepath.Join(outDir, "tray_active_color.png"), activeColor64)
	writePNG(filepath.Join(outDir, "tray_paused_color.png"), pausedColor64)
	writeICO(filepath.Join(outDir, "tray_active.ico"), activeColor32)
	writeICO(filepath.Join(outDir, "tray_paused.ico"), pausedColor32)
	writePNG(filepath.Join(outDir, "app_icon_512.png"), appIcon)
	writePNG(filepath.Join(outDir, "app_icon_256.png"), appIcon256)

	fmt.Println("Generated all icons in", outDir)
}

func fatalf(format string, args ...any) {
	fmt.Fprintf(os.Stderr, format+"\n", args...)
	os.Exit(1)
}

func writePNG(path string, img image.Image) {
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		fatalf("encode png %s: %v", path, err)
	}
	if err := os.WriteFile(path, buf.Bytes(), 0o644); err != nil {
		fatalf("write %s: %v", path, err)
	}
}

// writeICO writes a 32-bit BGRA DIB + AND mask ICO file, compatible with all Windows Win32 LoadImage versions.
func writeICO(path string, img *image.NRGBA) {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()

	// BMP info header (40 bytes) + XOR pixel data (BGRA bottom-up) + AND mask (1bpp, row padded to 4 bytes).
	andRowBytes := ((w + 31) / 32) * 4
	xorSize := w * h * 4
	andSize := andRowBytes * h
	dibSize := 40 + xorSize + andSize

	var buf bytes.Buffer
	// ICONDIR (6 bytes)
	_ = binary.Write(&buf, binary.LittleEndian, uint16(0)) // reserved
	_ = binary.Write(&buf, binary.LittleEndian, uint16(1)) // type = ICO
	_ = binary.Write(&buf, binary.LittleEndian, uint16(1)) // count = 1

	// ICONDIRENTRY (16 bytes)
	buf.WriteByte(byte(w))                                    // width (0 means 256)
	buf.WriteByte(byte(h))                                    // height
	buf.WriteByte(0)                                          // color count
	buf.WriteByte(0)                                          // reserved
	_ = binary.Write(&buf, binary.LittleEndian, uint16(1))    // planes
	_ = binary.Write(&buf, binary.LittleEndian, uint16(32))   // bpp
	_ = binary.Write(&buf, binary.LittleEndian, uint32(dibSize))
	_ = binary.Write(&buf, binary.LittleEndian, uint32(6+16)) // offset

	// BITMAPINFOHEADER (40 bytes)
	_ = binary.Write(&buf, binary.LittleEndian, uint32(40))
	_ = binary.Write(&buf, binary.LittleEndian, int32(w))
	_ = binary.Write(&buf, binary.LittleEndian, int32(h*2)) // height includes AND mask
	_ = binary.Write(&buf, binary.LittleEndian, uint16(1))  // planes
	_ = binary.Write(&buf, binary.LittleEndian, uint16(32)) // bitCount
	_ = binary.Write(&buf, binary.LittleEndian, uint32(0))  // compression BI_RGB
	_ = binary.Write(&buf, binary.LittleEndian, uint32(xorSize+andSize))
	_ = binary.Write(&buf, binary.LittleEndian, int32(0))
	_ = binary.Write(&buf, binary.LittleEndian, int32(0))
	_ = binary.Write(&buf, binary.LittleEndian, uint32(0))
	_ = binary.Write(&buf, binary.LittleEndian, uint32(0))

	// Pixel data bottom-up in BGRA order.
	for y := h - 1; y >= 0; y-- {
		for x := 0; x < w; x++ {
			c := img.NRGBAAt(b.Min.X+x, b.Min.Y+y)
			buf.WriteByte(c.B)
			buf.WriteByte(c.G)
			buf.WriteByte(c.R)
			buf.WriteByte(c.A)
		}
	}

	// AND mask bottom-up (0 = opaque/use alpha channel, 1 = transparent when alpha == 0).
	for y := h - 1; y >= 0; y-- {
		row := make([]byte, andRowBytes)
		for x := 0; x < w; x++ {
			c := img.NRGBAAt(b.Min.X+x, b.Min.Y+y)
			if c.A == 0 {
				row[x/8] |= 1 << uint(7-(x%8))
			}
		}
		buf.Write(row)
	}

	if err := os.WriteFile(path, buf.Bytes(), 0o644); err != nil {
		fatalf("write ico %s: %v", path, err)
	}
}

func renderTrayIcon(size int, active, colored bool) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, size, size))
	s := float64(size)
	px := 1.0 / s // 1 pixel in normalized [0,1] coords

	var fg, accent, slashCol color.NRGBA
	if !colored {
		// macOS template icons use pure black with varying alpha.
		fg = color.NRGBA{R: 0, G: 0, B: 0, A: 255}
		accent = color.NRGBA{R: 0, G: 0, B: 0, A: 255}
		slashCol = color.NRGBA{R: 0, G: 0, B: 0, A: 255}
	} else if active {
		fg = color.NRGBA{R: 235, G: 245, B: 255, A: 255}
		accent = color.NRGBA{R: 34, G: 211, B: 238, A: 255}
	} else {
		fg = color.NRGBA{R: 156, G: 163, B: 175, A: 255}
		slashCol = color.NRGBA{R: 239, G: 68, B: 68, A: 255}
	}

	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			nx := (float64(x) + 0.5) / s
			ny := (float64(y) + 0.5) / s

			dHead := sdfHeadset(nx, ny)
			covHead := smoothCoverage(dHead, px)

			out := color.NRGBA{}
			if covHead > 0 {
				out = color.NRGBA{R: fg.R, G: fg.G, B: fg.B, A: uint8(math.Round(covHead * 255))}
			}

			if active {
				// Small active pulse dot / wave in center.
				dWave := sdfActiveWave(nx, ny)
				covWave := smoothCoverage(dWave, px)
				if covWave > 0 {
					wCol := color.NRGBA{R: accent.R, G: accent.G, B: accent.B, A: uint8(math.Round(covWave * 255))}
					out = over(wCol, out)
				}
			} else {
				// Diagonal slash with transparent cutout halo for legibility.
				dSlash := sdfSegment(nx, ny, 0.17, 0.83, 0.83, 0.17) - 0.042
				dCutout := dSlash - 0.035
				if dCutout < px {
					cutCov := smoothCoverage(dCutout, px)
					out.A = uint8(math.Round(float64(out.A) * (1.0 - cutCov)))
				}
				covSlash := smoothCoverage(dSlash, px)
				if covSlash > 0 {
					sCol := color.NRGBA{R: slashCol.R, G: slashCol.G, B: slashCol.B, A: uint8(math.Round(covSlash * 255))}
					out = over(sCol, out)
				}
			}

			img.SetNRGBA(x, y, out)
		}
	}
	return img
}

func renderAppIcon(size int) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, size, size))
	s := float64(size)
	px := 1.0 / s

	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			nx := (float64(x) + 0.5) / s
			ny := (float64(y) + 0.5) / s

			// Rounded square badge.
			dBg := sdfRoundedBox(nx-0.5, ny-0.5, 0.44, 0.44, 0.11)
			covBg := smoothCoverage(dBg, px)
			if covBg <= 0 {
				continue
			}

			// Subtle deep slate/navy vertical gradient.
			t := clamp01((ny - 0.06) / 0.88)
			bgR := lerp(20, 11, t)
			bgG := lerp(29, 17, t)
			bgB := lerp(47, 30, t)

			// Subtle radial cyan glow behind headset.
			distGlow := math.Hypot(nx-0.5, ny-0.52)
			glow := math.Exp(-distGlow * distGlow * 9.0)
			bgR = clampByte(bgR + glow*12)
			bgG = clampByte(bgG + glow*48)
			bgB = clampByte(bgB + glow*62)

			out := color.NRGBA{
				R: uint8(bgR),
				G: uint8(bgG),
				B: uint8(bgB),
				A: uint8(math.Round(covBg * 255)),
			}

			// Scale headset slightly inside badge.
			hx := (nx-0.5)/0.78 + 0.5
			hy := (ny-0.5)/0.78 + 0.5

			dHead := sdfHeadset(hx, hy)
			covHead := smoothCoverage(dHead, px/0.78)
			if covHead > 0 {
				headCol := color.NRGBA{R: 241, G: 245, B: 249, A: uint8(math.Round(covHead * 255))}
				out = over(headCol, out)
			}

			// Vibrant cyan active pulse bars inside the headset.
			dWave := sdfActiveWave(hx, hy)
			covWave := smoothCoverage(dWave, px/0.78)
			if covWave > 0 {
				waveCol := color.NRGBA{R: 34, G: 211, B: 238, A: uint8(math.Round(covWave * 255))}
				out = over(waveCol, out)
			}

			img.SetNRGBA(x, y, out)
		}
	}
	return img
}

// sdfHeadset returns signed distance in [0,1]x[0,1] normalized canvas.
func sdfHeadset(x, y float64) float64 {
	// Headband arc centered at (0.5, 0.52) with radius 0.30, covering upper semicircle.
	cx, cy := 0.5, 0.52
	dx, dy := x-cx, y-cy
	r := 0.30
	thick := 0.044

	var dArc float64
	if dy <= 0.04 {
		dArc = math.Abs(math.Hypot(dx, dy)-r) - thick
	} else {
		// Vertical stems down to earcups.
		dLeftStem := sdfSegment(x, y, cx-r, cy, cx-r, 0.62) - thick
		dRightStem := sdfSegment(x, y, cx+r, cy, cx+r, 0.62) - thick
		dArc = math.Min(dLeftStem, dRightStem)
	}

	// Left & right earcups (rounded pills).
	dLeftCup := sdfRoundedBox(x-0.215, y-0.635, 0.075, 0.145, 0.055)
	dRightCup := sdfRoundedBox(x-0.785, y-0.635, 0.075, 0.145, 0.055)

	// Small boom mic hint on left earcup (Zeus Pro style).
	dMic := sdfSegment(x, y, 0.23, 0.74, 0.37, 0.83) - 0.025
	dMicTip := math.Hypot(x-0.385, y-0.835) - 0.036

	d := math.Min(dArc, math.Min(dLeftCup, dRightCup))
	d = math.Min(d, math.Min(dMic, dMicTip))
	return d
}

// sdfActiveWave draws 3 compact vertical equalizer bars in the center of the headset.
func sdfActiveWave(x, y float64) float64 {
	cy := 0.57
	d1 := sdfSegment(x, y, 0.42, cy-0.05, 0.42, cy+0.05) - 0.028
	d2 := sdfSegment(x, y, 0.50, cy-0.11, 0.50, cy+0.11) - 0.028
	d3 := sdfSegment(x, y, 0.58, cy-0.05, 0.58, cy+0.05) - 0.028
	return math.Min(d1, math.Min(d2, d3))
}

func sdfSegment(px, py, ax, ay, bx, by float64) float64 {
	pax, pay := px-ax, py-ay
	bax, bay := bx-ax, by-ay
	denom := bax*bax + bay*bay
	if denom == 0 {
		return math.Hypot(pax, pay)
	}
	h := clamp01((pax*bax + pay*bay) / denom)
	return math.Hypot(pax-bax*h, pay-bay*h)
}

func sdfRoundedBox(px, py, bx, by, r float64) float64 {
	qx := math.Abs(px) - (bx - r)
	qy := math.Abs(py) - (by - r)
	ox := math.Max(qx, 0)
	oy := math.Max(qy, 0)
	return math.Hypot(ox, oy) + math.Min(math.Max(qx, qy), 0) - r
}

func smoothCoverage(d, px float64) float64 {
	edge := px * 0.85
	if d >= edge {
		return 0
	}
	if d <= -edge {
		return 1
	}
	t := (edge - d) / (2 * edge)
	return t * t * (3 - 2*t)
}

func over(src, dst color.NRGBA) color.NRGBA {
	sa := float64(src.A) / 255.0
	da := float64(dst.A) / 255.0
	outA := sa + da*(1-sa)
	if outA <= 0 {
		return color.NRGBA{}
	}
	r := (float64(src.R)*sa + float64(dst.R)*da*(1-sa)) / outA
	g := (float64(src.G)*sa + float64(dst.G)*da*(1-sa)) / outA
	b := (float64(src.B)*sa + float64(dst.B)*da*(1-sa)) / outA
	return color.NRGBA{
		R: uint8(math.Round(r)),
		G: uint8(math.Round(g)),
		B: uint8(math.Round(b)),
		A: uint8(math.Round(outA * 255)),
	}
}

func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

func lerp(a, b, t float64) float64 {
	return a + (b-a)*t
}

func clampByte(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 255 {
		return 255
	}
	return v
}
