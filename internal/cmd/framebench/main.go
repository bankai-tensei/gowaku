// Command framebench measures the frames of gowaku on a real window and GPU,
// without waiting for vertical blank. The benchmarks of examples/bench compare
// gowaku with other libraries from outside the process; this one looks into a
// frame, for work on the drawing itself.
//
//	framebench                       scrolls 10,000 rows of an icon, text and a
//	                                 button, and prints frame rates
//	framebench -scene glass          a glass dialog over a list that keeps
//	                                 scrolling; prints the CPU and GPU time of a
//	                                 frame. See docs/ADR/0044-drawing-extensions.md
//	framebench -scene opaque         the same without glass, to compare
//	framebench -scene glass -vulkan -gpu high
//	                                 with Vulkan on the fast GPU
//
// The window of glass is 1280 by 720 logical pixels, 1920 by 1080 physical at a
// scale of 150%, and that of list 800 by 900. The dialog is as wide as a dialog
// gets, 560 logical pixels.
package main

import (
	"flag"
	"fmt"
	"log"
	"runtime"
	"slices"
	"time"

	"github.com/bankai-tensei/gowaku/core"
	"github.com/bankai-tensei/gowaku/geom"
	"github.com/bankai-tensei/gowaku/gpu"
	"github.com/bankai-tensei/gowaku/paint"
	"github.com/bankai-tensei/gowaku/theme"
)

func main() {
	scene := flag.String("scene", "list", "list, glass or opaque")
	length := flag.Duration("for", 5*time.Second, "how long to draw frames")
	dark := flag.Bool("dark", false, "use the dark theme")
	vk := flag.Bool("vulkan", false, "use Vulkan instead of D3D11 (Windows)")
	power := flag.String("gpu", "low", "low or high: the GPU of a hybrid machine")
	width := flag.Float64("w", 0, "width of the window in logical pixels; 0 is that of the scene")
	height := flag.Float64("h", 0, "height of the window in logical pixels; 0 is that of the scene")
	flag.Parse()

	opts := Options{Width: 1280, Height: 720, Immediate: true, Vulkan: *vk}
	if *scene == "list" {
		opts.Width, opts.Height = 800, 900
	}
	if *width > 0 {
		opts.Width = float32(*width)
	}
	if *height > 0 {
		opts.Height = float32(*height)
	}
	brightness := theme.BrightnessLight
	if *dark {
		brightness = theme.BrightnessDark
	}
	opts.Theme = theme.Set{}.For(brightness)
	if *power == "high" {
		opts.Power = gpu.HighPerformance
	}
	var err error
	switch *scene {
	case "list":
		err = benchList(opts, *length)
	case "glass", "opaque":
		err = benchGlass(opts, *length, *scene == "opaque")
	default:
		err = fmt.Errorf("framebench: no scene %q; the scenes are list, glass and opaque", *scene)
	}
	if err != nil {
		log.Fatal(err)
	}
}

// benchList scrolls down the list for a while, a few notches per wheel event.
func benchList(opts Options, length time.Duration) error {
	icon, err := paint.ParseSVGPath("M12 2l3 7h7l-5.5 4.5L18.5 21 12 16.8 5.5 21l2-7.5L2 9h7z")
	if err != nil {
		return err
	}
	h, err := Open(listPage{icon: icon}, opts)
	if err != nil {
		return err
	}
	defer h.Close()
	fmt.Println("adapter:", h.AdapterName)
	if _, err := h.Frame(); err != nil {
		return err
	}
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	start := time.Now()
	frames := 0
	var worst, busy time.Duration
	var slow []int
	instances := 0
	for time.Since(start) < length {
		begin := time.Now()
		if frames%6 == 0 {
			h.Tree.DispatchPointer(core.PointerEvent{
				Kind: core.PointerScroll, Pos: geom.Offset{X: 200, Y: 200}, Scroll: geom.Offset{Y: -3},
			})
		}
		if instances, err = h.Frame(); err != nil {
			return err
		}
		h.Pump()
		took := time.Since(begin)
		busy += took
		worst = max(worst, took)
		if took > time.Second/120 {
			slow = append(slow, frames)
		}
		frames++
	}
	runtime.ReadMemStats(&after)
	total := time.Since(start)
	fmt.Printf("%d frames, %.1f fps, mean %.2f ms, worst %.2f ms, over 8.3 ms: frames %v, %d instances, %.1f allocs/frame\n",
		frames, float64(frames)/total.Seconds(), float64(busy.Microseconds())/1000/float64(frames),
		float64(worst.Microseconds())/1000, slow, instances, float64(after.Mallocs-before.Mallocs)/float64(frames))
	return nil
}

// percentile returns the value below which a share q of sorted lies.
func percentile(sorted []time.Duration, q float64) time.Duration {
	if len(sorted) == 0 {
		return 0
	}
	return sorted[min(int(q*float64(len(sorted))), len(sorted)-1)]
}

func ms(d time.Duration) float64 { return float64(d) / float64(time.Millisecond) }

// openGlass starts a harness with the dialog open and settled.
func openGlass(opts Options, opaque bool) (*Harness, error) {
	var ctx core.BuildContext
	h, err := Open(glassPage{ctx: &ctx}, opts)
	if err != nil {
		return nil, err
	}
	if _, err := h.Frame(); err != nil {
		h.Close()
		return nil, err
	}
	showDialog(ctx, !opaque)
	// The dialog takes 280 ms to come in.
	for start := time.Now(); time.Since(start) < 600*time.Millisecond; {
		if _, err := h.Frame(); err != nil {
			h.Close()
			return nil, err
		}
		h.Pump()
	}
	return h, nil
}

// benchGlass draws frames for length and prints what a frame cost.
func benchGlass(opts Options, length time.Duration, opaque bool) error {
	h, err := openGlass(opts, opaque)
	if err != nil {
		return err
	}
	defer h.Close()
	if err := h.EnableGPUTiming(); err != nil {
		return err
	}
	width, height := h.PhysicalSize()
	backend := "d3d11"
	if opts.Vulkan {
		backend = "vulkan"
	}
	dialog := "glass"
	if opaque {
		dialog = "opaque"
	}
	fmt.Printf("%s on %s, %dx%d physical, %s dialog\n", backend, h.AdapterName, width, height, dialog)
	var cpu, encode, wait, wall, gpuTimes []time.Duration
	start := time.Now()
	last := Now()
	for time.Since(start) < length {
		ft, err := h.TimedFrame()
		if err != nil {
			return err
		}
		h.Pump()
		now := Now()
		// BeginFrame and EndFrame wait for the GPU and the swap chain; the
		// work of the CPU is the rest.
		cpu = append(cpu, ft.Encode+ft.Draw)
		encode = append(encode, ft.Encode)
		wait = append(wait, ft.Begin+ft.Present)
		wall = append(wall, now-last)
		last = now
		gpuTimes = h.GPUFrameTimes(gpuTimes)
	}
	total := time.Since(start)
	// The last frames finish on the GPU after the loop.
	for range 3 {
		if _, err := h.Frame(); err != nil {
			return err
		}
	}
	gpuTimes = h.GPUFrameTimes(gpuTimes)
	for _, s := range [][]time.Duration{cpu, encode, wait, wall, gpuTimes} {
		slices.Sort(s)
	}
	line := func(name string, s []time.Duration) {
		fmt.Printf("%-28s p50 %6.3f ms  p95 %6.3f ms  max %6.3f ms\n", name, ms(percentile(s, 0.5)), ms(percentile(s, 0.95)), ms(s[len(s)-1]))
	}
	fmt.Printf("%d frames in %.1fs, %.0f fps without vsync\n", len(cpu), total.Seconds(), float64(len(cpu))/total.Seconds())
	line("cpu (encode + draw)", cpu)
	line("  encode (tree to batch)", encode)
	line("  waits (begin + present)", wait)
	line(fmt.Sprintf("gpu (%d frames)", len(gpuTimes)), gpuTimes)
	line("frame interval", wall)
	return nil
}
