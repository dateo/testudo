package guacstage

import (
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"time"
)

// Prune deletes the recordings in dir older than days, then the oldest
// until they take at most mb megabytes (0: no cap). A recording is every
// file of a grant's directory (the screen, the typescript and its timing);
// an emptied directory goes too. It returns how many files it deleted.
func Prune(dir string, days, mb int, now time.Time) (int, error) {
	type file struct {
		path string
		size int64
		mod  time.Time
	}
	var files []file
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			if os.IsNotExist(err) {
				return filepath.SkipDir
			}
			return err
		}
		if d.Type().IsRegular() {
			if info, err := d.Info(); err == nil {
				files = append(files, file{path, info.Size(), info.ModTime()})
			}
		}
		return nil
	})
	if err != nil {
		return 0, err
	}
	sort.Slice(files, func(i, j int) bool { return files[i].mod.Before(files[j].mod) })
	var total int64
	for _, f := range files {
		total += f.size
	}
	limit := int64(mb) << 20
	removed := 0
	for _, f := range files {
		old := days > 0 && now.Sub(f.mod) > time.Duration(days)*24*time.Hour
		over := mb > 0 && total > limit
		if !old && !over {
			break
		}
		if err := os.Remove(f.path); err != nil && !os.IsNotExist(err) {
			return removed, err
		}
		total -= f.size
		removed++
		if parent := filepath.Dir(f.path); parent != dir {
			_ = os.Remove(parent) // only when empty
		}
	}
	return removed, nil
}
