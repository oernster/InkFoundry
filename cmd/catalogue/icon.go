package main

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"
)

const (
	// iconSide is wide enough for the largest place the window shows an icon in, 96 pixels, on a
	// screen set to a third more; sixteen of them stay well within the catalogue's limit.
	iconSide = 128
	// maxIconSide bounds the icon that is read.
	maxIconSide = 4096
	dataAddress = "data:image/png;base64,"
)

// small gives an app's icon, made small, as an address that holds the picture itself.
func small(path string) (string, error) {
	body, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	stated, err := png.DecodeConfig(bytes.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("read the icon: %w", err)
	}
	if stated.Width != stated.Height || stated.Width < iconSide || stated.Width > maxIconSide {
		return "", fmt.Errorf("the icon is %d by %d; it should be square and at least %d wide", stated.Width, stated.Height, iconSide)
	}
	whole, err := png.Decode(bytes.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("read the icon: %w", err)
	}
	var packed bytes.Buffer
	if err := (&png.Encoder{CompressionLevel: png.BestCompression}).Encode(&packed, shrink(whole, iconSide)); err != nil {
		return "", err
	}
	return dataAddress + base64.StdEncoding.EncodeToString(packed.Bytes()), nil
}

// shrink makes a square picture smaller: each pixel is the mean of the part it stands for, by how
// much of each old pixel falls within it. Colours are weighed by how solid they are, so no edge
// takes on the colour of what cannot be seen.
func shrink(from image.Image, side int) image.Image {
	bounds := from.Bounds()
	old := image.NewRGBA64(image.Rect(0, 0, bounds.Dx(), bounds.Dy()))
	draw.Draw(old, old.Bounds(), from, bounds.Min, draw.Src)
	step := float64(bounds.Dx()) / float64(side)
	to := image.NewNRGBA(image.Rect(0, 0, side, side))
	for y := range side {
		for x := range side {
			var red, green, blue, solid float64
			for oy := int(float64(y) * step); oy < bounds.Dy() && float64(oy) < float64(y+1)*step; oy++ {
				tall := within(oy, y, step)
				for ox := int(float64(x) * step); ox < bounds.Dx() && float64(ox) < float64(x+1)*step; ox++ {
					part, c := tall*within(ox, x, step), old.RGBA64At(ox, oy)
					red += part * float64(c.R)
					green += part * float64(c.G)
					blue += part * float64(c.B)
					solid += part * float64(c.A)
				}
			}
			area := step * step
			to.Set(x, y, color.RGBA64{R: uint16(red / area), G: uint16(green / area), B: uint16(blue / area), A: uint16(solid / area)})
		}
	}
	return to
}

// within is how much of an old pixel falls in a new one, along one side.
func within(old, new int, step float64) float64 {
	return min(float64(old+1), float64(new+1)*step) - max(float64(old), float64(new)*step)
}
