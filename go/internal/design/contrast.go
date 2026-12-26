// Package design checks claims about a UI against something measurable: a
// contrast ratio computed, and a design token the project defines.
package design

import (
	"fmt"
	"io"
	"math"
)

// levels are WCAG 2.2's contrast minimums (1.4.3 AA, 1.4.6 AAA), for
// normal and large text.
var levels = []struct {
	name string
	min  float64
}{{"AA normal text", 4.5}, {"AA large text", 3}, {"AAA normal text", 7}, {"AAA large text", 4.5}}

// Contrast is `kit contrast <fg> <bg>`: the WCAG contrast ratio of two
// colors, and each level it passes. 2 on a usage error, an unread color, or
// a see-through background.
func Contrast(args []string, stdout, stderr io.Writer) int {
	if len(args) != 2 {
		fmt.Fprintln(stderr, "usage: kit contrast <fg> <bg>  (#rgb, #rrggbb, rgb(), hsl(), or oklch(); <fg> may have an alpha)")
		return 2
	}
	var colors [2]color
	for i, arg := range args {
		c, err := parseColor(arg)
		if err != nil {
			fmt.Fprintln(stderr, "kit contrast:", err)
			return 2
		}
		colors[i] = c
	}
	fg, bg := colors[0], colors[1]
	if bg.alpha < 1 {
		fmt.Fprintf(stderr, "kit contrast: %q is see-through, so its color depends on what's behind it. Pass the color it shows.\n", args[1])
		return 2
	}
	fgLum, bgLum := luminance(fg.over(bg).rgb), luminance(bg.rgb)
	ratio := (max(fgLum, bgLum) + 0.05) / (min(fgLum, bgLum) + 0.05)
	// WCAG forbids rounding a ratio up to a threshold, so truncate.
	fmt.Fprintf(stdout, "%.2f:1\n", math.Floor(ratio*100)/100)
	for _, l := range levels {
		verdict := "fail"
		if ratio >= l.min {
			verdict = "pass"
		}
		fmt.Fprintf(stdout, "%s (%g:1): %s\n", l.name, l.min, verdict)
	}
	return 0
}

// luminance is WCAG's relative luminance of an sRGB color. It rounds each
// channel first, so a color and its hex give one ratio.
func luminance(rgb [3]float64) float64 {
	var lin [3]float64
	for i, c := range rgb {
		c = math.Round(c) / 255
		if c <= 0.04045 {
			lin[i] = c / 12.92
		} else {
			lin[i] = math.Pow((c+0.055)/1.055, 2.4)
		}
	}
	return 0.2126*lin[0] + 0.7152*lin[1] + 0.0722*lin[2]
}
