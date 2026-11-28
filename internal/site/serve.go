package site

import (
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"path/filepath"
	"strconv"
	"sync/atomic"
	"time"
)

// Serve builds the site, serves it, and rebuilds whenever content/, templates/
// or static/ change. Open pages reload themselves after each rebuild.
func Serve(opt Options, addr string) error {
	opt.Dev = true
	var buildID atomic.Int64

	rebuild := func() {
		if err := Build(opt); err != nil {
			log.Printf("build failed: %v", err)
			return
		}
		buildID.Add(1)
	}
	rebuild()
	// GitHub stats are cached after the first build; skip the API on rebuilds.
	opt.Offline = true

	go func() {
		last := latestChange(opt.Root)
		for range time.Tick(500 * time.Millisecond) {
			if t := latestChange(opt.Root); t.After(last) {
				last = t
				rebuild()
			}
		}
	}()

	mux := http.NewServeMux()
	mux.HandleFunc("/__build", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		fmt.Fprint(w, strconv.FormatInt(buildID.Load(), 10))
	})
	mux.Handle("/", http.FileServer(http.Dir(opt.Out)))
	log.Printf("serving http://%s (drafts: %v)", addr, opt.Drafts)
	return http.ListenAndServe(addr, mux)
}

func latestChange(root string) time.Time {
	var latest time.Time
	for _, dir := range []string{"content", "templates", "static"} {
		filepath.WalkDir(filepath.Join(root, dir), func(_ string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return nil
			}
			if info, err := d.Info(); err == nil && info.ModTime().After(latest) {
				latest = info.ModTime()
			}
			return nil
		})
	}
	return latest
}
