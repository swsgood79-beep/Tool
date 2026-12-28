package main

import (
	"bytes"
	"compress/gzip"
	"net/http"
	"regexp"
	"strings"
	"sync"
)

// Only immutable embedded resources are bundled. The order, board, photos,
// upload key and revision always stay on the original no-store response.
const photoSkin = "/worker-photo-" + releaseVersion + ".css"
const photoCode = "/worker-photo-" + releaseVersion + ".js"

type photoResource struct {
	names           string
	mime            string
	once            sync.Once
	raw, compressed []byte
}

var photoResources = map[string]*photoResource{
	photoSkin: {mime: "text/css", names: `
 display-preferences-v1.4.143.css style.css shipping-records-v1.4.52.css
 shipment-photo-viewer-v1.4.62.css shipping-early-v1.4.158.css shipping-preview-v266.css
 tts-speech-v1.4.18.css community-v1.4.38.css mobile-design-v1.4.24.css theme-surfaces-v1.4.157.css
 worker-app-v1.4.63.css worker-reconnect-v1.4.42.css`},
	photoCode: {mime: "text/javascript", names: `
 worker-app-theme-bootstrap-v1.4.63.js display-preferences-v1.4.143.js
 shipping-records-v1.4.266.js shipment-photo-viewer-v1.4.62.js tts-speech-v1.4.45.js
 mobile-design-worker-v1.4.105.js talk-unread-v1.4.61.js work-tools-v1.4.280.js
 worker-app-v1.4.63.js worker-reconnect-v1.4.61.js`},
}

func (b *photoResource) prepare() {
	var out bytes.Buffer
	for _, name := range strings.Fields(b.names) {
		src, err := extras.ReadFile("extras/" + name)
		if err != nil {
			src, err = web.ReadFile("web/" + name)
		}
		if err != nil {
			return
		}
		out.Write(src)
		out.WriteByte(10)
		if strings.HasSuffix(name, ".js") {
			out.WriteString("; ")
			out.WriteByte(10)
		}
	}
	b.raw = out.Bytes()
	var packed bytes.Buffer
	z := gzip.NewWriter(&packed)
	if _, e := z.Write(b.raw); e == nil && z.Close() == nil {
		b.compressed = packed.Bytes()
	}
}
func serveWorkerPhotoResource(w http.ResponseWriter, r *http.Request) bool {
	b := photoResources[r.URL.Path]
	if b == nil || r.Method != "GET" {
		return false
	}
	b.once.Do(b.prepare)
	if len(b.raw) == 0 {
		http.NotFound(w, r)
		return true
	}
	w.Header().Set("Vary", "Accept-Encoding")
	w.Header().Set("Cache-Control", "public, max-age=86400, immutable")
	w.Header().Set("Content-Type", b.mime+"; charset=utf-8")
	for _, coding := range strings.Split(r.Header.Get("Accept-Encoding"), ",") {
		if strings.TrimSpace(coding) == "gzip" && len(b.compressed) > 0 {
			w.Header().Set("Content-Encoding", "gzip")
			w.Write(b.compressed)
			return true
		}
	}
	w.Write(b.raw)
	return true
}

var photoStaticTag = regexp.MustCompile(`<link rel="stylesheet" href="/[A-Za-z0-9.-]+\.css(?:\?[^"<>]*)?">|<script (?:defer )?src="/[A-Za-z0-9.-]+\.js(?:\?[^"<>]*)?"></script>`)

func lightWorkerPhotoPage(page string) string {
	page = photoStaticTag.ReplaceAllString(page, "")
	return strings.Replace(page, "</head>", `<link rel="stylesheet" href="`+photoSkin+`"><script defer src="`+photoCode+`"></script></head>`, 1)
}
