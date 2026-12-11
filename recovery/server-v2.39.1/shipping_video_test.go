package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func TestShippingVideoPlayback(t *testing.T) {
	if os.Getenv("SHIPPING_VIDEO_TEST") != "1" {
		t.Skip("requires FFmpeg with libx265, libx264 and ffprobe")
	}
	ffmpeg := shippingVideoEncoder()
	if ffmpeg == "" {
		t.Fatal("FFmpeg unavailable")
	}
	source := filepath.Join(t.TempDir(), "mobile-hevc.mp4")
	cmd := exec.Command(ffmpeg, "-v", "error", "-f", "lavfi", "-i", "testsrc2=size=180x320:rate=12", "-f", "lavfi", "-i", "sine=frequency=420", "-t", "1", "-c:v", "libx265", "-x265-params", "pools=none:log-level=error", "-tag:v", "hvc1", "-c:a", "aac", source)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatal(err, string(out))
	}
	raw, err := os.ReadFile(source)
	if err != nil {
		t.Fatal(err)
	}
	a := fixture(t)
	rec := approveShipment(t, a)
	board := a.state.Board
	path := "/shipping-records/" + board + "/" + rec.ID + "/attachment/"

	// Ordinary worker upload, without requesting the playback endpoint first.
	file := attachmentUpload(t, a, rec.ID, "mobile-hevc.mp4", "video", raw)
	waitForPlayback := func(id string) ShippingAttachment {
		t.Helper()
		for deadline := time.Now().Add(20 * time.Second); time.Now().Before(deadline); time.Sleep(25 * time.Millisecond) {
			a.mu.Lock()
			playback := shippingAttachment(&a.state, rec.ID, id).Playback
			a.mu.Unlock()
			if playback != nil {
				return *playback
			}
		}
		t.Fatal("conversion did not finish", id)
		return ShippingAttachment{}
	}
	waitForPlayback(file.ID)
	if w := call(a, "GET", path+"file/"+file.ID+"?download=1", nil); w.Code != 200 || !bytes.Equal(raw, w.Body.Bytes()) {
		t.Fatal("original download changed", w.Code)
	}

	// Simulate an older record with only the stored original, including its protected parts.
	legacy, err := a.saveShippingPlaybackParts(bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	legacy.ID, legacy.Name = token(), "previous-upload.mp4"
	a.mu.Lock()
	err = a.commitAnnouncement(func(s *State) error {
		r := shippingRecord(s, rec.ID)
		r.Attachments = append(r.Attachments, legacy)
		return nil
	})
	a.mu.Unlock()
	if err != nil {
		t.Fatal(err)
	}
	legacyURL := path + "playback/" + legacy.ID
	w := call(a, "GET", legacyURL+"?status=1", nil)
	if w.Code != 200 || !bytes.Contains(w.Body.Bytes(), []byte("preparing")) {
		t.Fatal(w.Code, w.Body.String())
	}
	stored := waitForPlayback(legacy.ID)
	w = call(a, "GET", legacyURL, nil)
	if w.Code != 200 || w.Header().Get("Content-Type") != "video/mp4" {
		t.Fatal("playback type", w.Code, w.Header())
	}
	dst := filepath.Join(t.TempDir(), "playback.mp4")
	if err = os.WriteFile(dst, w.Body.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
	probe := exec.Command("ffprobe", "-v", "error", "-show_entries", "stream=codec_name,width,height", "-of", "json", dst)
	out, err := probe.Output()
	var media struct {
		Streams []struct {
			Codec         string `json:"codec_name"`
			Width, Height int
		}
	}
	if err != nil || json.Unmarshal(out, &media) != nil || len(media.Streams) != 2 || media.Streams[0].Codec != "h264" || media.Streams[0].Height <= media.Streams[0].Width || media.Streams[1].Codec != "aac" {
		t.Fatal("expected portrait H.264 and AAC", err, string(out))
	}
	r := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:18791"+legacyURL, nil)
	r.Header.Set("Range", "bytes=0-31")
	w = httptest.NewRecorder()
	a.ServeHTTP(w, r)
	if w.Code != 206 || w.Body.Len() != 32 {
		t.Fatal("playback range", w.Code)
	}
	if w := call(a, "GET", "/shipping-archive-admin/"+rec.ID+"/attachment/playback/"+legacy.ID, nil); w.Code == 200 {
		t.Fatal("anonymous admin playback")
	}
	reopened, err := newApp(a.dir)
	if err != nil || call(reopened, "GET", legacyURL, nil).Code != 200 {
		t.Fatal("playback did not survive restart", err)
	}
	if w := attachmentCall(reopened, rec.ID, "delete", jsonRaw(map[string]string{"ID": legacy.ID}), adminCookie(reopened)); w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	for _, p := range append(legacy.Parts, stored.Parts...) {
		if _, err := os.Stat(filepath.Join(a.dir, "photos", p.ID)); !os.IsNotExist(err) {
			t.Fatal("deleted video part remained", err)
		}
	}
	t.Log("New upload and legacy HEVC both converted to H.264/AAC, original preserved, playback supports ranges and survives restart")
}
