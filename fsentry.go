package filesystemhtml

import (
	"fmt"
	"io/fs"
	"strings"
)

type FSEntry struct {
	Inode     uint64
	Mode      fs.FileMode
	Name      string
	RelPath   string
	Level     int
	Genealogy []string
	Parents   map[uint64]bool
	Users     map[string]bool
	IsDir     bool
	Size      string // for files
	NoIndent  bool
	Contents  map[uint64]bool // for directories
	IsHidden  bool
}

func (f *FSEntry) FindParent() FSEntry {
	myparentname := strings.Join(f.Genealogy[0:len(f.Genealogy)-1], "/")
	return findparentfromname(myparentname)
}

func (f *FSEntry) PopulateParentMap() {
	// only call this before checking a download
	// otherwise you waste cycles
	myparentname := strings.Join(f.Genealogy[0:len(f.Genealogy)-1], "/")
	for _ = range f.Genealogy {
		p := findparentfromname(myparentname)
		f.Parents[p.Inode] = true
		myparentname = strings.Join(p.Genealogy[0:len(p.Genealogy)-1], "/")
	}
}

func (f *FSEntry) MyRelativePath() string {
	return strings.Join(f.Genealogy, "/")
}

func (f *FSEntry) IsUniversalRead() bool {
	return f.Mode&0o004 != 0
}

func (f *FSEntry) IsChildOfReadableParents() bool {
	mypath := f.Genealogy
	var parents []FSEntry
	for i := range mypath {
		parents = append(parents, findparentfromname(strings.Join(mypath[0:i], "/")))
	}

	canread := true
	for _, parent := range parents {
		if !parent.IsUniversalRead() {
			canread = false
		}
	}
	return canread
}

//var DocIcons = map[string]string{
//	".mp4":  "video_file",
//	".m4v":  "video_file",
//	".avi":  "video_file",
//	".flv":  "video_file",
//	".wmv":  "video_file",
//	".mp3":  "audio_file",
//	".ogg":  "audio_file",
//	".wav":  "audio_file",
//	".aac":  "audio_file",
//	".pdf":  "picture_as_pdf",
//	".doc":  "file_present",
//	".docx": "file_present",
//	".txt":  "article",
//	".jpg":  "image",
//	".jpeg": "image",
//	".png":  "image",
//	".gif":  "image",
//  ".gz":  "folder_zip",
//  ".zip":  "folder_zip",
//}

var DocIcons = map[string]string{
	".mp4":  "EB87",
	".m4v":  "EB87",
	".avi":  "EB87",
	".flv":  "EB87",
	".wmv":  "EB87",
	".mp3":  "EB82",
	".ogg":  "EB82",
	".wav":  "EB82",
	".aac":  "EB82",
	".pdf":  "E415",
	".doc":  "EA0E",
	".docx": "EA0E",
	".txt":  "EF42",
	".jpg":  "E3F4",
	".jpeg": "E3F4",
	".png":  "E3F4",
	".gif":  "E3F4",
	".gz":   "EB2C",
	".zip":  "EB2C",
}

func (s *FSEntry) SetFileIcon() string {
	const (
		DEFAULT = "EAF3" // "file_open"
		HTM     = `&nbsp;<span class="material-icons">&#x%s;</span>&nbsp;`
	)

	icon := DEFAULT

	for k, v := range DocIcons {
		sfx := strings.HasSuffix(s.Name, k)
		if sfx {
			icon = v
			break
		}
	}
	return fmt.Sprintf(HTM, icon)
}
