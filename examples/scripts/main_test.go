package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/bankai-tensei/gowaku/gowakutest"
)

func TestPage_Builds(t *testing.T) {
	tt := gowakutest.New(t, page{}, gowakutest.Options{Width: windowWidth, Height: windowHeight, Scale: 2})
	tt.Settle()
	shot(tt, "scripts")
	for _, label := range []string{"カラー絵文字（COLRv1 / CBDT）", "双方向テキスト（UAX #9）"} {
		if _, ok := tt.Find(label); !ok {
			t.Errorf("no %q:\n%s", label, tt.Dump())
		}
	}
}

// shot draws the window to the folder that EXAMPLE_SHOTS names, if it names one.
func shot(tt *gowakutest.Tester, name string) {
	if dir := os.Getenv("EXAMPLE_SHOTS"); dir != "" {
		tt.SaveScreenshot(filepath.Join(dir, name+".png"))
	}
}
