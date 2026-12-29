package main

import (
	"net/http"
	"net/http/pprof"
)

// servePprof serves the profiles of the running process on their own address.
// They must not be reachable from the outside: use something like
// 127.0.0.1:6060.
func servePprof(addr string) {
	mux := http.NewServeMux()
	mux.HandleFunc("/debug/pprof/", pprof.Index)
	mux.HandleFunc("/debug/pprof/profile", pprof.Profile)
	mux.HandleFunc("/debug/pprof/trace", pprof.Trace)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Error().Err(err).Str("addr", addr).Msg("failed to serve pprof")
	}
}
