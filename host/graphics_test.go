package main

import (
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
)

func TestUltraGraphicsParams(t *testing.T) {
	for _, x := range []struct {
		query   string
		w, h, f int
	}{
		{"res=1440&fps=90", 2560, 1440, 90}, {"res=1080&fps=120", 1920, 1080, 120}, {"res=2160&fps=60", 3840, 2160, 60}, {"res=720&fps=1000", 1280, 720, 30}, {"res=540&fps=30", 960, 540, 30},
	} {
		w, h, f, _, _ := params(httptest.NewRequest(http.MethodGet, "/video?"+x.query, nil))
		if w != x.w || h != x.h || f != x.f {
			t.Fatalf("%s: %dx%d @ %d", x.query, w, h, f)
		}
	}
}
func TestGraphicsCaptureModes(t *testing.T) {
	for _, x := range []struct {
		sw, sh       int
		enc          string
		preview, gdi bool
		want         []string
	}{
		{2560, 1440, "h264_nvenc", false, false, []string{"DXGI-GPU", "DXGI", "GDI"}},
		{1920, 1080, "h264_nvenc", false, false, []string{"DXGI-GPU-SCALE", "DXGI", "GDI"}},
		{3440, 1440, "h264_nvenc", false, false, []string{"DXGI", "GDI"}},
		{0, 0, "h264_nvenc", false, false, []string{"DXGI", "GDI"}},
		{1920, 1080, "libx264", false, false, []string{"DXGI", "GDI"}},
		{1920, 1080, "h264_nvenc", true, false, []string{"GDI"}},
		{1920, 1080, "h264_nvenc", false, true, []string{"GDI"}},
	} {
		if got := captureModes(2560, 1440, x.sw, x.sh, x.enc, x.preview, x.gdi); !reflect.DeepEqual(got, x.want) {
			t.Fatalf("%+v => %v", x, got)
		}
	}
}
func TestGPUScaleArgs(t *testing.T) {
	for _, enc := range []string{"h264_nvenc", "hevc_nvenc", "av1_nvenc"} {
		s := strings.Join(gpuScaleArgs(ffargs(2560, 1440, 120, 35, enc, false), 120, 2560, 1440), " ")
		if !strings.Contains(s, "framerate=120") || !strings.Contains(s, "-an -vf scale_d3d11=2560:1440:format=nv12 -c:v "+enc) || strings.Contains(s, "hwdownload") || strings.Contains(s, "-pix_fmt") || strings.Contains(s, "pad=") {
			t.Fatal(s)
		}
	}
}
