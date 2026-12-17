package main

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"regexp"
	"strconv"
	"sync/atomic"
	"time"
)

type request struct {
	Previous  int64  `json:"previous"`
	Action    string `json:"action"`
	User      int64  `json:"user_id"`
	Namespace int64  `json:"namespace_id"`
	Grant     grant  `json:"grant"`
}
type reply struct {
	SessionApproval  bool    `json:"session_approval,omitempty"`
	NativeQueries    bool    `json:"native_queries,omitempty"`
	ExtendedDuration bool    `json:"extended_duration,omitempty"`
	State            string  `json:"state,omitempty"`
	Info             *status `json:"info,omitempty"`
	Error            string  `json:"error,omitempty"`
}

var linkPattern = regexp.MustCompile("^fscm-gpt://pair/(4[01][0-9]{3})/([a-f0-9]{64})/?$")

// A fresh key comes from the OS activation URI for each click. No bearer or
// login session goes into the URI. Require authenticated messages both ways.
type channel struct {
	host     string
	seal     cipher.AEAD
	done     chan struct{}
	finished atomic.Bool
	handle   func(request) reply
}

func newChannel(port string, key []byte, handle func(request) reply) *channel {
	b, _ := aes.NewCipher(key)
	a, _ := cipher.NewGCM(b)
	return &channel{host: "127.0.0.1:" + port, seal: a, done: make(chan struct{}), handle: handle}
}

func (ch *channel) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	deny := func() { w.WriteHeader(403) }
	if r.Host != ch.host || r.URL.RequestURI() != "/v1" || r.Header.Get("Origin") != origin {
		deny()
		return
	}
	h := w.Header()
	h.Set("Cache-Control", "no-store")
	h.Set("Access-Control-Allow-Origin", origin)
	h.Set("Access-Control-Allow-Methods", "POST")
	h.Set("Access-Control-Allow-Headers", "content-type")
	h.Set("Access-Control-Allow-Private-Network", "true")
	if r.Method == "OPTIONS" {
		w.WriteHeader(204)
		return
	}
	if r.Method != "POST" || r.Header.Get("Content-Type") != "application/octet-stream" {
		deny()
		return
	}
	buf, e := io.ReadAll(http.MaxBytesReader(w, r.Body, 8192))
	if e != nil || len(buf) < 28 {
		deny()
		return
	}
	msg, e := ch.seal.Open(nil, buf[:12], buf[12:], []byte("request"))
	var in request
	if e != nil || json.Unmarshal(msg, &in) != nil || in.User <= 0 || in.Namespace <= 0 || ch.finished.Load() {
		deny()
		return
	}
	final := in.Action != "ready"
	if final {
		if !ch.finished.CompareAndSwap(false, true) {
			deny()
			return
		}
		defer close(ch.done)
	}
	out := ch.handle(in)
	out.ExtendedDuration = in.Action == "ready"
	out.NativeQueries = out.State == "verified"
	out.SessionApproval = out.NativeQueries
	if !final && out.Error != "" && ch.finished.CompareAndSwap(false, true) {
		defer close(ch.done)
	}
	data, _ := json.Marshal(out)
	nonce := make([]byte, 12)
	rand.Read(nonce)
	// Bind the answer to this request's random nonce.
	w.Header().Set("Content-Type", "application/octet-stream")
	_, _ = w.Write(ch.seal.Seal(nonce, nonce, data, buf[:12]))
}

// Some Windows machines reserve large contiguous blocks of ports. The
// browser tries these same three choices until the authenticated ready reply.
func (ch *channel) serve() {
	_, port, _ := net.SplitHostPort(ch.host)
	n, _ := strconv.Atoi(port)
	var ln net.Listener
	for _, offset := range []int{0, 8000, 16000} {
		ch.host = "127.0.0.1:" + strconv.Itoa(n-offset)
		if listener, e := net.Listen("tcp4", ch.host); e == nil {
			ln = listener
			break
		}
	}
	if ln == nil {
		return
	}
	srv := &http.Server{Handler: ch, ReadTimeout: 5 * time.Second, WriteTimeout: 25 * time.Second, IdleTimeout: 3 * time.Second, MaxHeaderBytes: 8192}
	go srv.Serve(ln)
	select {
	case <-ch.done:
	case <-time.After(90 * time.Second):
	}

	// Allow the final response to flush before exiting.
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	_ = srv.Shutdown(ctx)
}
