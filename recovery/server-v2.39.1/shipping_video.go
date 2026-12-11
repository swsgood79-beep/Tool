package main

import (
	"context"
	"errors"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"
)

const shippingPlaybackLimit = 300 << 20

type shippingVideoJob struct{ record, file string }

type shippingVideoQueue struct {
	sync.Mutex
	jobs   []shippingVideoJob
	active map[shippingVideoJob]bool
	failed map[shippingVideoJob]time.Time
}

func shippingVideoEncoder() string {
	if path, err := exec.LookPath("ffmpeg"); err == nil {
		return path
	}
	if runtime.GOOS == "windows" {
		if exe, err := os.Executable(); err == nil {
			path := filepath.Join(filepath.Dir(exe), "ffmpeg.exe")
			if info, err := os.Stat(path); err == nil && info.Mode().IsRegular() {
				return path
			}
		}
		if local := os.Getenv("LOCALAPPDATA"); local != "" {
			path := filepath.Join(local, "Microsoft", "WinGet", "Links", "ffmpeg.exe")
			if info, err := os.Stat(path); err == nil && info.Mode().IsRegular() {
				return path
			}
		}
		if programs := os.Getenv("ProgramFiles"); programs != "" {
			path := filepath.Join(programs, "WinGet", "Links", "ffmpeg.exe")
			if info, err := os.Stat(path); err == nil && info.Mode().IsRegular() {
				return path
			}
		}
	}
	return ""
}

func (a *App) queueShippingVideo(record string, file ShippingAttachment) string {
	job := shippingVideoJob{record, file.ID}
	q := &a.shippingVideos
	q.Lock()
	defer q.Unlock()
	if q.active[job] {
		return "preparing"
	}
	now := time.Now()
	for key, until := range q.failed {
		if !now.Before(until) {
			delete(q.failed, key)
		}
	}
	if _, failed := q.failed[job]; failed {
		return "failed"
	}
	if len(q.active) >= 20 {
		return "preparing"
	}
	encoder := shippingVideoEncoder()
	if encoder == "" {
		return "unavailable"
	}
	if q.active == nil {
		q.active = make(map[shippingVideoJob]bool)
		q.failed = make(map[shippingVideoJob]time.Time)
	}
	q.jobs = append(q.jobs, job)
	q.active[job] = true
	if len(q.active) == 1 {
		go a.convertShippingVideos(encoder)
	}
	return "preparing"
}

func (a *App) convertShippingVideos(encoder string) {
	q := &a.shippingVideos
	q.Lock()
	for len(q.jobs) > 0 {
		job := q.jobs[0]
		q.jobs = q.jobs[1:]
		q.Unlock()
		err := a.convertShippingVideo(encoder, job)
		q.Lock()
		delete(q.active, job)
		if err != nil {
			q.failed[job] = time.Now().Add(time.Minute)
		}
	}
	q.Unlock()
}

func (a *App) shippingVideoHTTP(w http.ResponseWriter, r *http.Request, recordID, fileID string) {
	a.mu.Lock()
	file := shippingAttachment(&a.state, recordID, fileID)
	if file == nil || file.Kind != "video" {
		a.mu.Unlock()
		http.NotFound(w, r)
		return
	}
	if r.URL.Query().Get("status") == "1" {
		status := "ready"
		if file.Playback == nil {
			status = a.queueShippingVideo(recordID, *file)
		}
		a.mu.Unlock()
		jsonReply(w, map[string]string{"status": status})
		return
	}
	if file.Playback == nil {
		a.mu.Unlock()
		http.NotFound(w, r)
		return
	}
	a.serveShippingFileLocked(w, r, *file.Playback)
}

func (a *App) convertShippingVideo(encoder string, job shippingVideoJob) error {
	a.mu.Lock()
	file := shippingAttachment(&a.state, job.record, job.file)
	if file == nil || file.Kind != "video" || file.Playback != nil {
		a.mu.Unlock()
		return nil
	}
	original := *file
	reader, err := openShippingAttachment(a.dir, original)
	a.mu.Unlock()
	if err != nil {
		return err
	}
	defer func() {
		reader.close()
		a.mu.Lock()
		a.pruneCommunityPhotos(original.Parts)
		a.mu.Unlock()
	}()

	workRoot := filepath.Join(a.dir, "video-conversion-work")
	if err := os.MkdirAll(workRoot, 0700); err != nil {
		return err
	}
	// Recover temporary input files left by a crash or a forced PC restart.
	if entries, err := os.ReadDir(workRoot); err == nil {
		for _, entry := range entries {
			if info, err := entry.Info(); err == nil && entry.IsDir() && strings.HasPrefix(entry.Name(), "video-") && time.Since(info.ModTime()) > 24*time.Hour {
				_ = os.RemoveAll(filepath.Join(workRoot, entry.Name()))
			}
		}
	}
	work, err := os.MkdirTemp(workRoot, "video-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(work)
	source := filepath.Join(work, "source"+strings.ToLower(filepath.Ext(original.Name)))
	input, err := os.OpenFile(source, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	_, err = io.Copy(input, reader)
	closeErr := input.Close()
	if err = errors.Join(err, closeErr); err != nil {
		return err
	}
	reader.close()

	playback, err := a.encodeShippingPlayback(encoder, source)
	if err != nil {
		return err
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	defer a.pruneCommunityPhotos(playback.Parts)
	file = shippingAttachment(&a.state, job.record, job.file)
	if file == nil || file.Playback != nil || !file.CreatedAt.Equal(original.CreatedAt) {
		return nil
	}
	return a.commitAnnouncement(func(s *State) error {
		shippingAttachment(s, job.record, job.file).Playback = &playback
		return nil
	})
}

func (a *App) encodeShippingPlayback(encoder, source string) (ShippingAttachment, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Minute)
	defer cancel()
	output := filepath.Join(filepath.Dir(source), "playback.mp4")
	placeholder, err := os.OpenFile(output, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return ShippingAttachment{}, err
	}
	if err = placeholder.Close(); err != nil {
		return ShippingAttachment{}, err
	}
	cmd := exec.CommandContext(ctx, encoder, "-nostdin", "-hide_banner", "-loglevel", "error",
		"-protocol_whitelist", "file,pipe", "-threads", "2", "-i", source,
		"-map", "0:V:0", "-map", "0:a:0?", "-map_metadata", "-1", "-map_chapters", "-1",
		"-filter_threads", "2", "-vf", "scale=w='min(1280,iw)':h='min(1280,ih)':force_original_aspect_ratio=decrease:force_divisible_by=2",
		"-c:v", "libx264", "-threads", "2", "-preset", "veryfast", "-crf", "22", "-pix_fmt", "yuv420p",
		"-c:a", "aac", "-ac", "2", "-b:a", "128k", "-movflags", "+faststart", "-y", output)
	hideChildWindow(cmd)
	if err = cmd.Start(); err != nil {
		return ShippingAttachment{}, err
	}
	finished := make(chan error, 1)
	go func() { finished <- cmd.Wait() }()
	tick := time.NewTicker(250 * time.Millisecond)
	defer tick.Stop()
encoding:
	for {
		select {
		case err = <-finished:
			break encoding
		case <-tick.C:
			if info, err := os.Stat(output); err == nil && info.Size() > shippingPlaybackLimit {
				cancel()
				<-finished
				return ShippingAttachment{}, errors.New("변환 영상 용량 초과")
			}
		}
	}
	if err != nil {
		return ShippingAttachment{}, err
	}
	out, err := os.Open(output)
	if err != nil {
		return ShippingAttachment{}, err
	}
	defer out.Close()
	file, err := a.saveShippingPlaybackParts(io.LimitReader(out, shippingPlaybackLimit+1))
	if err != nil || file.Size == 0 {
		for _, part := range file.Parts {
			_ = os.Remove(filepath.Join(a.dir, "photos", part.ID))
		}
		return ShippingAttachment{}, errors.New("동영상 변환 실패")
	}
	return file, nil
}

func (a *App) saveShippingPlaybackParts(r io.Reader) (ShippingAttachment, error) {
	file := ShippingAttachment{Kind: "video", MIME: "video/mp4", Name: "playback.mp4", CreatedAt: time.Now()}
	buf := make([]byte, shippingAttachmentChunk)
	for {
		n, err := io.ReadFull(r, buf)
		if err != nil && err != io.EOF && err != io.ErrUnexpectedEOF {
			return file, err
		}
		if n == 0 {
			return file, nil
		}
		if file.Size+int64(n) > shippingPlaybackLimit {
			return file, errors.New("변환 영상 용량 초과")
		}
		protected, saveErr := protect(buf[:n])
		if saveErr != nil {
			return file, saveErr
		}
		part := Photo{ID: token(), Size: n}
		if saveErr = atomicFile(filepath.Join(a.dir, "photos", part.ID), protected); saveErr != nil {
			return file, saveErr
		}
		file.Size += int64(n)
		file.Parts = append(file.Parts, part)
		file.Hashes = append(file.Hashes, digest(buf[:n]))
	}
}
