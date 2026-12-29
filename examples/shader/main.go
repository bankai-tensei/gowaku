// Command shader shows custom shaders: an aurora that CustomPaint draws, and a
// shimmer and ripples that ShaderMask lays over text and a picture. Each is one
// HLSL function in examples/shader/shaders, compiled by cmd/gowaku-shader for
// Direct3D 11, Vulkan and Metal, with a Go fallback for the CPU renderer. See
// docs/ADR/0045-shaders-svg-animated-images.md.
package main

import (
	"log"

	"github.com/bankai-tensei/gowaku"
	"github.com/bankai-tensei/gowaku/examples/shader/shaders"
)

func main() {
	err := gowaku.Run(gowaku.App{
		Title: "gowaku: shader", Width: shaders.SceneWidth, Height: shaders.SceneHeight,
		Home:        shaders.Scene(0, true, shaders.Picture()),
		OnDrawError: func(err error) { log.Printf("draw error: %v", err) },
	})
	if err != nil {
		log.Fatal(err)
	}
}
