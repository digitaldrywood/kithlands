package main

import (
	"compress/gzip"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"strconv"
	"strings"
	"sync"
)

// Godot Web delegates to Fetch, which decompresses before handing the body
// to Godot. Only clients opting into manual decoding can use gzip. Reuse across
// ticks without retaining a completed response writer in the pool.
var fieldWriters = sync.Pool{New: func() any {
	z, _ := gzip.NewWriterLevel(io.Discard, gzip.BestSpeed)
	return z
}}

func acceptsFieldGzip(header string) bool {
	for token := range strings.SplitSeq(header, ",") {
		encoding, params, err := mime.ParseMediaType(strings.TrimSpace(token))
		if err != nil || encoding != "gzip" {
			continue
		}
		if q, ok := params["q"]; ok {
			n, err := strconv.ParseFloat(q, 64)
			return err == nil && n > 0 && n <= 1
		}
		return true
	}
	return false
}
func writeField(w http.ResponseWriter, r *http.Request, frame fieldFrame) error {
	w.Header().Add("Vary", "Accept-Encoding, X-Field-Compression, "+sectionHeader)
	var message any = frame
	version, validators, _ := strings.Cut(r.Header.Get(sectionHeader), "/")
	if !frame.Creating && (version == "1" || version == "2" || version == "3" || version == "4" || version == "5") {
		packet, err := encodeSections(frame, version, validators)
		if err != nil {
			return err
		}
		message = packet
	}
	if r.Header.Get("X-Field-Compression") != "gzip" || !acceptsFieldGzip(r.Header.Get("Accept-Encoding")) {
		return json.NewEncoder(w).Encode(message)
	}
	w.Header().Set("Content-Encoding", "gzip")
	z := fieldWriters.Get().(*gzip.Writer)
	z.Reset(w)
	err := errors.Join(json.NewEncoder(z).Encode(message), z.Close())
	z.Reset(io.Discard)
	fieldWriters.Put(z)
	return err
}
