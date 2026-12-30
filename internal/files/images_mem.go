package files

import (
	"encoding/base64"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
)

const VirtualImageScheme = "zenmark-img://"

type memImage struct {
	mime string
	data []byte
}

var (
	memImgMu  sync.RWMutex
	memImages = map[string]memImage{}
	memImgSeq atomic.Uint64
)

func mimeForExt(ext string) string {
	switch strings.ToLower(strings.TrimPrefix(ext, ".")) {
	case "jpg", "jpeg":
		return "image/jpeg"
	case "gif":
		return "image/gif"
	case "svg":
		return "image/svg+xml"
	case "webp":
		return "image/webp"
	default:
		return "image/png"
	}
}

// StoreVirtualImage saves image bytes in memory under a short URL
// (zenmark-img://image-N.ext) so editors never freeze on giant base64 lines.
func StoreVirtualImage(data []byte, ext string) string {
	ext = strings.ToLower(strings.TrimPrefix(ext, "."))
	if ext == "" {
		ext = "png"
	}
	id := fmt.Sprintf("image-%d.%s", memImgSeq.Add(1), ext)
	memImgMu.Lock()
	memImages[id] = memImage{mime: mimeForExt(ext), data: data}
	memImgMu.Unlock()
	return VirtualImageScheme + id
}

// LookupVirtualImage retrieves raw image bytes and MIME type for a zenmark-img:// URL.
func LookupVirtualImage(url string) ([]byte, string, bool) {
	if !strings.HasPrefix(url, VirtualImageScheme) {
		return nil, "", false
	}
	id := strings.TrimPrefix(url, VirtualImageScheme)
	memImgMu.RLock()
	img, ok := memImages[id]
	memImgMu.RUnlock()
	if !ok {
		return nil, "", false
	}
	return img.data, img.mime, true
}

// ResolveVirtualImageDataURL converts a zenmark-img:// URL into a data: URL for HTML/PDF export.
func ResolveVirtualImageDataURL(url string) (string, bool) {
	data, mime, ok := LookupVirtualImage(url)
	if !ok {
		return "", false
	}
	return "data:" + mime + ";base64," + base64.StdEncoding.EncodeToString(data), true
}
