package filesystemhtml

import (
	"cmp"
	"fmt"
	"github.com/dustin/go-humanize"
	"github.com/e-gun/safestack"
	"github.com/radovskyb/watcher"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"time"
)

var (
	AbsPath      string
	ServingFiles = makeservinslice()
	ServingDirs  = makeservingmap()
	ServeFileMap = makeservingmap()
	FSResponse   = makefsresp()
	FSDir        string
	NeedReload   = safestack.NewSafeStack([]bool{})
	nameIndex    map[string]FSEntry // name -> FSEntry for O(1) parent lookup
)

func WatchFS(done chan struct{}) {
	w := watcher.New()

	NeedReload.NewMax(1)
	NeedReload.Push(false)

	go func() {
		for {
			select {
			case <-w.Event:
				NeedReload.Push(true)
			case err := <-w.Error:
				log.Fatalln(err)
			case <-w.Closed:
				fmt.Println("watcher closed")
				return
			}
		}
	}()

	// Watch this folder for changes.
	if err := w.AddRecursive(FSDir); err != nil {
		// nb: crazy inner folder permissions can kill this: 640, e.g, when you need 750 for the 'x'
		fmt.Printf("WatchFS() can not open FServeDir: %s\n", FSDir)
		return
	}

	ReloadFSInfo(w)
	close(done) // signal main() that initial scan is done

	go func() {
		for {
			time.Sleep(time.Second * 1)
			y, _ := NeedReload.Peek()
			// fmt.Printf("WatchFS() need reload: %v\n", y)
			if y {
				NeedReload.Push(false)
				ReloadFSInfo(w)
			}
		}
	}()

	// Start the watching process; note that .Start() blocks and WatchFS() ends here and never returns
	if e := w.Start(time.Second * 1); e != nil {
		log.Fatalln(e)
	}
}

func ReloadFSInfo(w *watcher.Watcher) {
	entries := buildwatcherentries(w)
	nameIndex = buildNameIndex(entries)
	ServingFiles.WriteAll(entries)
	ServingFiles.SortByName()

	fm, dm := buildFileAndDirMaps(entries)
	ServeFileMap.WriteAll(fm)
	ServingDirs.WriteAll(dm)
	populaterestrictions()
	FSResponse.Set(fsdeephtml(), insertfilejs())
}

func findparentfromname(n string) FSEntry {
	if e, ok := nameIndex[n]; ok && e.IsDir {
		return e
	}
	return FSEntry{}
}

func buildNameIndex(entries []FSEntry) map[string]FSEntry {
	idx := make(map[string]FSEntry, len(entries))
	for _, f := range entries {
		if f.IsDir {
			idx[f.MyRelativePath()] = f
		}
	}
	return idx
}

// buildFileAndDirMaps builds both file and directory maps in a single pass.
func buildFileAndDirMaps(entries []FSEntry) (map[uint64]FSEntry, map[uint64]FSEntry) {
	fm := make(map[uint64]FSEntry, len(entries))
	dm := make(map[uint64]FSEntry, len(entries))
	for _, f := range entries {
		if f.IsDir {
			dm[f.Inode] = f
		} else {
			fm[f.Inode] = f
		}
	}
	return fm, dm
}

func populaterestrictions() {
	for _, d := range ServingDirs.ReadAll() {
		newd := checkforuserrestrictionatthislevel(d)
		ServingDirs.WriteOne(newd)
	}
	for _, d := range ServingDirs.ReadAll() {
		newd := checkforuserrestrictionabove(d)
		ServingDirs.WriteOne(newd)
	}
}

func checkforuserrestrictionatthislevel(d FSEntry) FSEntry {
	var restrict []string
	contents := contentsofthisdirectory(d)
	for _, c := range contents {
		if strings.HasPrefix(c.Name, RESTRICTPREFIX) {
			u, _ := strings.CutPrefix(c.Name, RESTRICTPREFIX)
			// fmt.Printf("restricting %s to %s\n", d.Name, u)
			restrict = append(restrict, u)
		}
	}

	for _, u := range restrict {
		d.Users[u] = true
	}
	return d
}

func checkforuserrestrictionabove(d FSEntry) FSEntry {
	for p := range d.Parents {
		ff := ServeFileMap.ReadOne(p)
		for u := range ff.Users {
			d.Users[u] = true
		}
	}
	return d
}

func buildwatcherentries(w *watcher.Watcher) []FSEntry {
	var entries []FSEntry
	for path, f := range w.WatchedFiles() {
		if path == AbsPath[:len(AbsPath)-1] {
			continue
		}
		thisentry := finfintofsentry(path, f)
		entries = append(entries, thisentry)
	}
	slices.SortFunc(entries, func(a, b FSEntry) int { return cmp.Compare(a.RelPath, b.RelPath) })
	return entries
}

func finfintofsentry(p string, f fs.FileInfo) FSEntry {
	var thisentry FSEntry
	thisentry.RelPath = strings.TrimPrefix(p, AbsPath)
	if thisentry.RelPath == p || strings.Contains(thisentry.RelPath, "..") {
		fmt.Printf("finfoToFSEntry() path escape detected for '%s'\n", p)
		return FSEntry{}
	}
	thisentry.Mode = f.Mode()
	thisentry.IsDir = f.Mode().IsDir()
	thisentry.Genealogy = strings.Split(thisentry.RelPath, "/")
	thisentry.Level = len(thisentry.Genealogy)
	thisentry.Name = f.Name()
	fi, e2 := os.Stat(p)
	if e2 != nil {
		// the file disappeared on you...
		fmt.Printf("finfintofsentry() could not os.Stat(path) for '%s'\n", p)
		return FSEntry{}
	}

	stat, ok := fi.Sys().(*syscall.Stat_t)
	if !ok {
		fmt.Printf("finfoToFSEntry() could not get stat info for '%s'\n", p)
		return FSEntry{}
	}
	thisentry.Inode = stat.Ino

	if !thisentry.IsDir {
		thisentry.Size = fmt.Sprintf("%s", humanize.Bytes(uint64(stat.Size)))
	}

	if strings.HasPrefix(thisentry.Name, RESTRICTPREFIX) {
		thisentry.IsHidden = true
	}

	if strings.HasPrefix(thisentry.Name, ".") {
		thisentry.IsHidden = true
	}

	thisentry.Users = make(map[string]bool)
	thisentry.Contents = make(map[uint64]bool)
	thisentry.Parents = make(map[uint64]bool)
	return thisentry
}

func contentsofthisdirectory(d FSEntry) []FSEntry {
	var contents []FSEntry
	safePath := filepath.Clean(AbsPath + d.MyRelativePath())
	if !strings.HasPrefix(safePath, AbsPath) {
		fmt.Printf("contentsofthisdirectory() path escape detected for '%s'\n", safePath)
		return contents
	}

	cnt, err := os.ReadDir(safePath)
	if err != nil {
		fmt.Println(fmt.Sprintf("contentsofthisdirectory() os.ReadDir failed for '%s'", safePath))
		return contents
	}

	for _, fi := range cnt {
		inf, e2 := fi.Info()
		if e2 != nil {
			fmt.Println(fmt.Sprintf("contentsofthisdirectory() fi.Info() failed for '%s'", fi.Name()))
			continue
		}

		ent := finfintofsentry(filepath.Join(safePath, fi.Name()), inf)
		if ent.Inode == 0 {
			continue
		}
		contents = append(contents, ent)
	}

	slices.SortFunc(contents, func(a, b FSEntry) int { return cmp.Compare(a.RelPath, b.RelPath) })
	return contents
}
