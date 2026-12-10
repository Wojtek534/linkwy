package static

import (
	"crypto/sha256"
	"encoding/hex"
	"io/fs"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// vendored is every file of another project the program serves, with the sum of the release the README names.
// A file that is changed, added or dropped without this list fails the test: nothing is vendored unseen.
func vendored() map[string]string {
	return map[string]string{
		"vendor/editor.min.js":           "ecbbc9294742d5450d1ea40096e86eb5a27a52419cc928641b5abccd1eaea406",
		"vendor/htmx.min.js":             "d6fdc75f204e6bdefa99b69bf1e6d4ac69b8a364f77929f45c13476b4000f717",
		"vendor/alpine-csp.min.js":       "48c170c92032e527cbae71b8ce75cf1f96ca06fa869a6120ef0fe438d8e92c36",
		"vendor/alpine-persist.min.js":   "a5dcd888712ef90663b9aedb131515344cf7a7842cd520e75240824a2d105da4",
		"vendor/alpine-sort.min.js":      "94f402ccd0537f9aa356b9b6a4c9b3fa346886cfd07e09792d005b3061dadbac",
		"vendor/alpine-focus.min.js":     "ea7e215444f5110619549621cd0760cedfe273f708b144d4e658a87b702555f9",
		"vendor/alpine-collapse.min.js":  "c7661d4e2cf0465e3cd693190debb5f592ac72dcc4cfe650581273767558b27b",
		"vendor/alpine-anchor.min.js":    "ab491df26e53b7ff6e502e0fa403b1960ce742a1e4498f209d8247ecf3e9e486",
		"vendor/alpine-intersect.min.js": "6de6b96962a0240c3cb00c4e57a0a6cb8236c31c54d388b4d3b2348392245cad",
	}
}

func TestFiles_VendoredFilesAreTheReleasesNamed(t *testing.T) {
	want := vendored()
	entries, err := fs.ReadDir(Files, "vendor")
	require.NoError(t, err)
	assert.Len(t, entries, len(want), "vendor/ holds a file this list does not name, or lacks one it names")
	for name, sum := range want {
		content, err := fs.ReadFile(Files, name)
		require.NoError(t, err)
		got := sha256.Sum256(content)
		assert.Equal(t, sum, hex.EncodeToString(got[:]), name)
	}
}

func TestFiles_HoldTheStylesheetAndTheFont(t *testing.T) {
	for _, name := range []string{
		"css/app.css",
		"font/IBMPlexSans-Regular.woff2", "font/IBMPlexSans-Medium.woff2", "font/IBMPlexSans-SemiBold.woff2", "font/IBMPlexSans-Italic.woff2",
		"font/Lilex-Regular.woff2", "font/Lilex-Bold.woff2",
	} {
		info, err := fs.Stat(Files, name)
		require.NoError(t, err, name)
		assert.Positive(t, info.Size(), name)
	}
}
