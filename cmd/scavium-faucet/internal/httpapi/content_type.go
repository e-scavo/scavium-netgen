package httpapi

import (
	"mime"
	"net/http"
	"strings"
)

func requireJSONContentType(w http.ResponseWriter, r *http.Request) bool {
	// 5436: Header.Get only observes one spelling of a map key and the
	// first value. HTTP adapters can supply noncanonical/case-variant keys
	// or repeated field values. A privileged JSON mutation must not choose
	// an arbitrary Content-Type when intermediaries might choose another.
	var contentType string
	seen := false
	for key, values := range r.Header {
		if !strings.EqualFold(key, "Content-Type") {
			continue
		}
		if seen || len(values) != 1 {
			WriteError(w, r, http.StatusUnsupportedMediaType, "unsupported_media_type", "ambiguous content type", nil)
			return false
		}
		seen = true
		contentType = strings.TrimSpace(values[0])
	}
	if contentType == "" {
		return true
	}
	mediaType, _, err := mime.ParseMediaType(contentType)
	if err != nil || !strings.EqualFold(mediaType, "application/json") {
		WriteError(w, r, http.StatusUnsupportedMediaType, "unsupported_media_type", "content type must be application/json", nil)
		return false
	}
	return true
}
