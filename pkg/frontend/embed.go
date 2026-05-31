package frontend

import (
	"io/fs"
	"os"
)

var embeddedOverride fs.FS

func UseEmbeddedFS(fs fs.FS) {
	embeddedOverride = fs
}

func GetDistFS() fs.FS {
	if embeddedOverride != nil {
		return embeddedOverride
	}
	return os.DirFS("../../web/dist")
}