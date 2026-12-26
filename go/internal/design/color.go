package design

import (
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
)

// color is an sRGB color: channels 0 to 255, not rounded, and alpha 0 to 1.
type color struct {
	rgb   [3]float64
	alpha float64
}

// over is c painted on an opaque background.
func (c color) over(bg color) color {
	out := color{alpha: 1}
	for i := range c.rgb {
		out.rgb[i] = c.rgb[i]*c.alpha + bg.rgb[i]*(1-c.alpha)
	}
	return out
}

// hex is c as #rrggbbaa.
func (c color) hex() string {
	return fmt.Sprintf("#%02x%02x%02x%02x", int(math.Round(c.rgb[0])), int(math.Round(c.rgb[1])), int(math.Round(c.rgb[2])), int(math.Round(255*c.alpha)))
}

// channel is one argument of a color function: what 100% stands for, and
// the largest value read. The zero channel is a hue, any angle.
type channel struct{ full, limit float64 }

// colorFunc is a CSS color function's syntax and its conversion to sRGB.
type colorFunc struct {
	channels [3]channel
	commas   bool
	rgb      func([3]float64) [3]float64
}

var (
	rgbFunc   = colorFunc{[3]channel{{255, 255}, {255, 255}, {255, 255}}, true, func(v [3]float64) [3]float64 { return v }}
	hslFunc   = colorFunc{[3]channel{{}, {100, 100}, {100, 100}}, true, hslToRGB}
	oklchFunc = colorFunc{[3]channel{{1, 1}, {0.4, 1}, {}}, false, oklchToRGB}

	colorFuncs = map[string]colorFunc{"rgb": rgbFunc, "rgba": rgbFunc, "hsl": hslFunc, "hsla": hslFunc, "oklch": oklchFunc}
)

var errNotColor = errors.New("not #rgb, #rrggbb, rgb(), hsl(), or oklch()")

// parseColor reads a hex color (the # optional) or one of colorFuncs, each
// with or without an alpha.
func parseColor(s string) (color, error) {
	t := strings.ToLower(strings.TrimSpace(s))
	parse := parseHex
	if name, args, ok := strings.Cut(t, "("); ok {
		inner, closed := strings.CutSuffix(args, ")")
		f, known := colorFuncs[name]
		if !known || !closed {
			return color{}, fmt.Errorf("%q: %w", s, errNotColor)
		}
		t, parse = inner, f.parse
	}
	c, err := parse(t)
	if err != nil {
		return color{}, fmt.Errorf("%q: %w", s, err)
	}
	return c, nil
}

func parseHex(s string) (color, error) {
	hex := strings.TrimPrefix(s, "#")
	if len(hex) == 3 || len(hex) == 4 {
		var long strings.Builder
		for i := range len(hex) {
			long.Write([]byte{hex[i], hex[i]})
		}
		hex = long.String()
	}
	if len(hex) == 6 {
		hex += "ff"
	}
	n, err := strconv.ParseUint(hex, 16, 32)
	if len(hex) != 8 || err != nil {
		return color{}, errNotColor
	}
	return color{[3]float64{float64(n >> 24), float64(n >> 16 & 0xff), float64(n >> 8 & 0xff)}, float64(n&0xff) / 255}, nil
}

// parse reads the text between a color function's parentheses.
func (f colorFunc) parse(args string) (color, error) {
	body, alpha, hasAlpha := strings.Cut(args, "/")
	commas := strings.Contains(body, ",")
	if commas && !f.commas {
		return color{}, errors.New("this function takes no commas")
	}
	parts := strings.FieldsFunc(body, func(r rune) bool { return r == ',' || r == ' ' })
	if commas && !hasAlpha && len(parts) == 4 {
		parts, alpha, hasAlpha = parts[:3], parts[3], true
	}
	if len(parts) != 3 {
		return color{}, errors.New("a color function takes three channels, then an alpha if any")
	}
	var v [3]float64
	for i, p := range parts {
		n, err := f.channels[i].parse(p)
		if err != nil {
			return color{}, err
		}
		v[i] = n
	}
	c := color{f.rgb(v), 1}
	if hasAlpha {
		n, err := channel{1, 1}.parse(strings.TrimSpace(alpha))
		if err != nil {
			return color{}, err
		}
		c.alpha = n
	}
	return c, nil
}

func (c channel) parse(s string) (float64, error) {
	if s == "none" {
		return 0, nil
	}
	if c == (channel{}) {
		return parseHue(s)
	}
	num, percent := strings.CutSuffix(s, "%")
	n, err := strconv.ParseFloat(num, 64)
	if percent {
		n *= c.full / 100
	}
	if err != nil || math.IsNaN(n) || n < 0 || n > c.limit {
		return 0, fmt.Errorf("channel %q isn't 0 to %g", s, c.limit)
	}
	return n, nil
}

// angles are CSS's angle units in degrees. "grad" ends in "rad", so it's first.
var angles = []struct {
	unit    string
	degrees float64
}{{"deg", 1}, {"grad", 0.9}, {"rad", 180 / math.Pi}, {"turn", 360}}

// parseHue returns an angle in degrees, 0 up to 360.
func parseHue(s string) (float64, error) {
	num, degrees := s, 1.0
	for _, a := range angles {
		if n, ok := strings.CutSuffix(s, a.unit); ok {
			num, degrees = n, a.degrees
			break
		}
	}
	n, err := strconv.ParseFloat(num, 64)
	hue := math.Mod(math.Mod(n*degrees, 360)+360, 360)
	if err != nil || math.IsNaN(hue) {
		return 0, fmt.Errorf("hue %q isn't an angle", s)
	}
	return hue, nil
}

// hslToRGB is hslToRgb in https://www.w3.org/TR/css-color-4/#hsl-to-rgb.
func hslToRGB(v [3]float64) [3]float64 {
	hue, sat, light := v[0], v[1]/100, v[2]/100
	var rgb [3]float64
	for i, n := range [3]float64{0, 8, 4} {
		k := math.Mod(n+hue/30, 12)
		rgb[i] = 255 * (light - sat*min(light, 1-light)*max(-1, min(k-3, 9-k, 1)))
	}
	return rgb
}

// The matrices are from https://www.w3.org/TR/css-color-4/#color-conversion-code.
var (
	oklabToLMS = [3][3]float64{
		{1, 0.3963377773761749, 0.2158037573099136},
		{1, -0.1055613458156586, -0.0638541728258133},
		{1, -0.0894841775298119, -1.2914855480194092},
	}
	lmsToXYZ = [3][3]float64{
		{1.2268798758459243, -0.5578149944602171, 0.2813910456659647},
		{-0.0405757452148008, 1.1122868032803170, -0.0717110580655164},
		{-0.0763729366746601, -0.4214933324022432, 1.5869240198367816},
	}
	xyzToLinear = [3][3]float64{
		{12831.0 / 3959, -329.0 / 214, -1974.0 / 3959},
		{-851781.0 / 878810, 1648619.0 / 878810, 36519.0 / 878810},
		{705.0 / 12673, -2585.0 / 12673, 705.0 / 667},
	}
)

// oklchToRGB clips a color outside sRGB to the nearest value of each channel.
func oklchToRGB(v [3]float64) [3]float64 {
	sin, cos := math.Sincos(v[2] * math.Pi / 180)
	lms := multiply(oklabToLMS, [3]float64{v[0], v[1] * cos, v[1] * sin})
	for i, c := range lms {
		lms[i] = c * c * c
	}
	rgb := multiply(xyzToLinear, multiply(lmsToXYZ, lms))
	for i, c := range rgb {
		if c <= 0.0031308 {
			c *= 12.92
		} else {
			c = 1.055*math.Pow(c, 1/2.4) - 0.055
		}
		rgb[i] = 255 * min(max(c, 0), 1)
	}
	return rgb
}

func multiply(m [3][3]float64, v [3]float64) [3]float64 {
	var out [3]float64
	for i, row := range m {
		out[i] = row[0]*v[0] + row[1]*v[1] + row[2]*v[2]
	}
	return out
}
