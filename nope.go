package main

import (
	"embed"
	"net/http"
	"strconv"
)

//go:embed nope.svg
var nopeFiles embed.FS
var nopeSvg []byte
var nopeSvg_size int

func init() {
	nopeSvg, _ = nopeFiles.ReadFile("nope.svg")
	nopeSvg_size = len(nopeSvg)
}

func nope(w http.ResponseWriter, st int) {
	w.Header().Set("Content-Type", "image/svg+xml")
	w.Header().Set("Content-Length", strconv.Itoa(nopeSvg_size))
	w.WriteHeader(st)
	w.Write(nopeSvg)
}
