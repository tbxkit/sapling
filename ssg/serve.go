package ssg

import (
	"bytes"
	"fmt"
	"mime"
	"os"
	"path"
	"sync"
	"sync/atomic"

	"github.com/gin-contrib/gzip"
	"github.com/gin-gonic/gin"
	"github.com/spf13/afero"
)

const liveReloadScript = `<script>(function(){
	var es = new EventSource("/__sapling/events");
	es.onmessage = function(e) { if (e.data === "reload") { location.reload(); } };
})();</script>`

// Serve builds sourceDir into memory and serves it on port, rebuilding
// (into a fresh in-memory filesystem, swapped in atomically) whenever a
// source file changes, and pushing a live-reload signal to connected
// browsers over SSE. It blocks until the server exits. opts.Minify is
// always treated as false regardless of what's passed in — a dev server
// should show unminified output — but opts.ExtraStatic is respected, so an
// application can serve the same extra asset sources it builds with.
func Serve(sourceDir string, port int, opts Options) error {
	opts.Minify = false
	s := &devServer{sourceDir: sourceDir, opts: opts, bcast: newBroadcaster()}
	if err := s.rebuild(); err != nil {
		return fmt.Errorf("initial build failed: %w", err)
	}

	watcher, err := Watch(sourceDir, func() {
		if err := s.rebuild(); err != nil {
			fmt.Fprintf(os.Stderr, "sapling: rebuild failed: %v\n", err)
			return
		}
		fmt.Println("sapling: rebuilt")
		s.bcast.broadcast("reload")
	})
	if err != nil {
		return err
	}
	defer watcher.Close()

	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery())
	r.Use(gzip.Gzip(gzip.DefaultCompression, gzip.WithExcludedPaths([]string{"/__sapling/events"})))
	r.GET("/__sapling/events", s.handleEvents)
	r.NoRoute(s.serveFile)

	addr := fmt.Sprintf(":%d", port)
	fmt.Printf("Sapling dev server watching %s at http://localhost%s\n", sourceDir, addr)
	return r.Run(addr)
}

type devServer struct {
	sourceDir string
	opts      Options
	fsVal     atomic.Value // afero.Fs
	bcast     *broadcaster
}

func (s *devServer) rebuild() error {
	fs := afero.NewMemMapFs()
	if err := BuildFS(s.sourceDir, fs, "/", s.opts); err != nil {
		return err
	}
	s.fsVal.Store(fs)
	return nil
}

func (s *devServer) currentFs() afero.Fs {
	return s.fsVal.Load().(afero.Fs)
}

func (s *devServer) serveFile(c *gin.Context) {
	fs := s.currentFs()
	urlPath := c.Request.URL.Path
	if urlPath == "" {
		urlPath = "/"
	}

	// BuildFS always writes pretty URLs as "<path>/index.html", so any
	// request with no file extension (including "/") is directory-like
	// and maps to its index.html. This has to be decided from the URL
	// shape up front, not by trying ReadFile(urlPath) first and falling
	// back on error: afero's MemMapFs happily "reads" a directory path
	// as a successful, empty file instead of erroring, so an error-based
	// fallback never triggers and silently serves an empty body.
	if path.Ext(urlPath) == "" {
		urlPath = path.Join(urlPath, "index.html")
	}
	data, err := afero.ReadFile(fs, urlPath)
	if err != nil {
		c.Data(404, "text/plain; charset=utf-8", []byte("404 page not found: "+urlPath))
		return
	}

	ct := mime.TypeByExtension(path.Ext(urlPath))
	switch {
	case ct != "":
		// use as-is
	case path.Ext(urlPath) == "" || path.Ext(urlPath) == ".html":
		ct = "text/html; charset=utf-8"
	default:
		ct = "application/octet-stream"
	}
	if len(ct) >= 9 && ct[:9] == "text/html" {
		data = injectLiveReload(data)
	}

	c.Header("Cache-Control", "no-store")
	c.Data(200, ct, data)
}

func injectLiveReload(html []byte) []byte {
	marker := []byte("</body>")
	idx := bytes.LastIndex(html, marker)
	if idx == -1 {
		return append(html, []byte(liveReloadScript)...)
	}
	out := make([]byte, 0, len(html)+len(liveReloadScript))
	out = append(out, html[:idx]...)
	out = append(out, []byte(liveReloadScript)...)
	out = append(out, html[idx:]...)
	return out
}

func (s *devServer) handleEvents(c *gin.Context) {
	ch := s.bcast.subscribe()
	defer s.bcast.unsubscribe(ch)

	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")
	c.Header("Connection", "keep-alive")
	c.Writer.Flush()

	ctx := c.Request.Context()
	for {
		select {
		case msg, ok := <-ch:
			if !ok {
				return
			}
			fmt.Fprintf(c.Writer, "data: %s\n\n", msg)
			c.Writer.Flush()
		case <-ctx.Done():
			return
		}
	}
}

// broadcaster fans a message out to every subscribed channel without
// blocking on slow/stalled subscribers.
type broadcaster struct {
	mu      sync.Mutex
	clients map[chan string]struct{}
}

func newBroadcaster() *broadcaster {
	return &broadcaster{clients: map[chan string]struct{}{}}
}

func (b *broadcaster) subscribe() chan string {
	ch := make(chan string, 1)
	b.mu.Lock()
	b.clients[ch] = struct{}{}
	b.mu.Unlock()
	return ch
}

func (b *broadcaster) unsubscribe(ch chan string) {
	b.mu.Lock()
	delete(b.clients, ch)
	b.mu.Unlock()
	close(ch)
}

func (b *broadcaster) broadcast(msg string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	for ch := range b.clients {
		select {
		case ch <- msg:
		default:
		}
	}
}
