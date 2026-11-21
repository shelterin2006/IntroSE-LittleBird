// Package media serves development fixture audio and images referenced by seeded questions.
package media

import (
	"io/fs"
	"net/http"
	"os"
	"path"
	"strings"

	"littlebird/server/shared/httpx"
)

// mediaTypes are the only file extensions served, with explicit content types. Raster images only:
// SVG and HTML can carry script and are never served.
var mediaTypes = map[string]string{
	".wav":  "audio/wav",
	".mp3":  "audio/mpeg",
	".ogg":  "audio/ogg",
	".m4a":  "audio/mp4",
	".png":  "image/png",
	".jpg":  "image/jpeg",
	".jpeg": "image/jpeg",
	".webp": "image/webp",
}

// Fixtures serves regular audio and image files from one directory. Request paths are relative to
// the mount point (strip the prefix first). It never lists directories, never serves other file
// types and, through os.Root, cannot follow symlinks or ".." out of the directory. Anything else
// answers 404.
type Fixtures struct {
	root *os.Root
	fsys fs.FS
}

// FixtureHandler opens dir for serving. Call Close when the handler is no longer used.
func FixtureHandler(dir string) (*Fixtures, error) {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, err
	}
	return &Fixtures{root: root, fsys: root.FS()}, nil
}

// Close releases the directory handle.
func (f *Fixtures) Close() error { return f.root.Close() }

func (f *Fixtures) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimPrefix(r.URL.Path, "/")
	contentType, ok := mediaTypes[strings.ToLower(path.Ext(name))]
	if !ok || !fs.ValidPath(name) {
		httpx.NotFound(w, r)
		return
	}
	if info, err := fs.Stat(f.fsys, name); err != nil || !info.Mode().IsRegular() {
		httpx.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	http.ServeFileFS(w, r, f.fsys, name)
}
