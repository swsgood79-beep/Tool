package main

import (
	"net/http"
	"regexp"
	"strings"
)

// Only tag stylesheet/script URLs on authenticated native pages. The URL
// changes at each PC release, including when an old asset name is reused.
var nativeStaticURL = regexp.MustCompile(`(?:<script\b[^<>]*? src|<link\b[^<>]*? href)="/[A-Za-z0-9_.-]+\.(?:js|css)(?:\?[A-Za-z0-9_=.\-&]+)?"`)

func nativeStaticVersions(page string) string {
	return nativeStaticURL.ReplaceAllStringFunc(page, func(match string) string {
		sep := "?"
		if strings.Contains(match, "?") {
			sep = "&amp;"
		}
		return strings.TrimSuffix(match, `"`) + sep + "alphaPC=" + releaseVersion + `"`
	})
}

// Only called for successfully resolved, embedded static files. Never let a
// query parameter enable storage of a dynamic response or a service worker.
func allowNativeStatic(w http.ResponseWriter, r *http.Request, asset string) {
	if (strings.HasSuffix(asset, ".js") || strings.HasSuffix(asset, ".css")) && !isWorkerRecoveryAsset(r.URL.Path) && r.URL.Query().Get("alphaPC") == releaseVersion {
		w.Header().Set("Cache-Control", "private, max-age=86400, immutable")
	}
}

// The order fragment is rendered in one write after authorization. Compare
// the exact result, including permissions, CSRF fields and the business date.
// No HTML is cached on the server or persisted on the device.
type orderPanelWriter struct {
	http.ResponseWriter
	previous string
}

func (w orderPanelWriter) Write(data []byte) (int, error) {
	if !strings.HasPrefix(w.Header().Get("Content-Type"), "text/html") {
		return w.ResponseWriter.Write(data)
	}
	tag := hashToken(string(data))
	w.Header().Set("X-Alpha-Panel", tag)
	if tag == w.previous {
		w.Header().Del("Content-Length")
		w.WriteHeader(http.StatusNoContent)
		return len(data), nil
	}
	return w.ResponseWriter.Write(data)
}
