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
	shot(tt, "jptext")
	if _, ok := tt.Find("gowaku 日本語組版の見本"); !ok {
		t.Errorf("no title:\n%s", tt.Dump())
	}
}

func TestCorpus_ShowsEveryLine(t *testing.T) {
	lines := []string{prohibited, brackets, mixed}
	tt := gowakutest.New(t, corpus{lines: lines, width: measure, size: fontSize}, gowakutest.Options{Width: windowWidth, Height: windowHeight, Scale: 2})
	tt.Settle()
	shot(tt, "jptext-corpus")
	for _, l := range lines {
		if _, ok := tt.Find(l); !ok {
			t.Errorf("the line %q is missing", l)
		}
	}
}

// shot draws the window to the folder that EXAMPLE_SHOTS names, if it names one.
func shot(tt *gowakutest.Tester, name string) {
	if dir := os.Getenv("EXAMPLE_SHOTS"); dir != "" {
		tt.SaveScreenshot(filepath.Join(dir, name+".png"))
	}
}
