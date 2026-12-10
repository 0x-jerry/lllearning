// Filesystem watching: MyGo's file watcher reports batches already debounced
// and deduplicated, so this only wraps it in the shape the workspace drains.
package workspace

import (
	"context"
	"time"

	"github.com/egoist/mygo"
)

// FileWatchOptions configures a watch.
type FileWatchOptions struct {
	Recursive bool
	Ignore    func(path string) bool
}

// FileWatcher is a running recursive watch. Close stops it.
type FileWatcher struct {
	inner *mygo.FileWatcher
}

// WatchFiles starts watching root. Next blocks for the next batch of changed
// paths, relative to root.
func WatchFiles(ctx context.Context, root string, opts FileWatchOptions) (*FileWatcher, error) {
	mo := mygo.FileWatchOptions{
		Recursive: opts.Recursive,
		Debounce:  250 * time.Millisecond,
	}
	if opts.Ignore != nil {
		mo.Ignore = func(path string, _ bool) bool { return opts.Ignore(path) }
	}
	w, err := mygo.WatchFiles(ctx, root, mo)
	if err != nil {
		return nil, err
	}
	return &FileWatcher{inner: w}, nil
}

// Next blocks for the next batch of relative paths. It returns an error once
// the watch has stopped.
func (w *FileWatcher) Next(ctx context.Context) ([]string, error) {
	events, err := w.inner.Next(ctx)
	if err != nil {
		return nil, err
	}
	paths := make([]string, 0, len(events))
	seen := map[string]bool{}
	for _, e := range events {
		if seen[e.Path] {
			continue
		}
		seen[e.Path] = true
		paths = append(paths, e.Path)
	}
	return paths, nil
}

// Close stops the watch.
func (w *FileWatcher) Close() error { return w.inner.Close() }

// ignoreFn keeps the vendored and hidden directories out of the watch.
func ignoreFn(root string) func(path string) bool {
	return func(path string) bool {
		return IsIgnoredPath(path, root)
	}
}
