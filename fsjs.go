package filesystemhtml

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

// escapeJS escapes a string for safe inclusion in a JavaScript string literal.
func escapeJS(s string) string {
	var b strings.Builder
	for _, r := range s {
		switch r {
		case '"', '\\', '\b', '\f', '\n', '\r', '\t':
			switch r {
			case '"':
				b.WriteString(`\"`)
			case '\\':
				b.WriteString(`\\`)
			case '\b':
				b.WriteString(`\b`)
			case '\f':
				b.WriteString(`\f`)
			case '\n':
				b.WriteString(`\n`)
			case '\r':
				b.WriteString(`\r`)
			case '\t':
				b.WriteString(`\t`)
			}
		default:
			if r < 0x20 || (r >= 0xD800 && r <= 0xDFFF) {
				b.WriteString(fmt.Sprintf("\\u%04x", r))
			} else if !utf8.ValidRune(r) {
				b.WriteString(`\ufffd`)
			} else {
				b.WriteRune(r)
			}
		}
	}
	return b.String()
}

func insertfilejs() string {
	var directories []FSEntry
	for _, f := range ServingFiles.ReadAll() {
		if f.IsDir {
			directories = append(directories, f)
		}
	}

	return filejqueryjs() + folderjqueryjs(directories)
}

func filejqueryjs() string {
	const (
		FSJS = `
	$('file').click( function(e) {
		e.preventDefault();
		// prefix is 'file_'
		var node = this.id;
		node = node.slice(5);
		$.getJSON('/checkauthorizationfor/'+node, function (data) {
			console.log(data);
			if (data == 'authorized') {
				window.location.href='/getfile/'+node; 
			} else { 
				$('#validateusers').dialog( "open" );
			}
		});
	});
`
	)
	return FSJS
}

func folderjqueryjs(directories []FSEntry) string {
	const (
		FSJS = `
	// clicks for %d (%s)
		$("#contentsof_%d").hide();
		$("#folderopen_%d").hide();
		$("#folderclosed_%d").show();
		function toggler_%d() {
			$("#contentsof_%d").toggle();
			$("#folderopen_%d").toggle();
			$("#folderclosed_%d").toggle();
		}
		$("#%d").click( function() {
			toggler_%d();
		});
		$("#folderopen_%d").click( function() {
			toggler_%d();
			});
		$("#folderclosed_%d").click( function() {
			toggler_%d();
			});
`
	)

	var newjs []string
	for _, d := range directories {
		newjs = append(newjs, fmt.Sprintf(FSJS, d.Inode, escapeJS(d.Name),
			d.Inode, d.Inode, d.Inode,
			d.Inode, d.Inode, d.Inode, d.Inode,
			d.Inode, d.Inode,
			d.Inode, d.Inode,
			d.Inode, d.Inode))
	}
	return strings.Join(newjs, "")
}
