package brand

import (
	"bytes"
	"io/fs"
	"regexp"
	"testing"
)

// The signatures of the font formats, so a Git LFS pointer committed in place
// of a font fails here instead of reaching a browser.
var signatures = map[string][]byte{
	".woff2": []byte("wOF2"),
	".ttf":   {0x00, 0x01, 0x00, 0x00},
}

func TestEveryFontOfTheTypographyIsAFontFileOfTheMirror(t *testing.T) {
	css, err := fs.ReadFile(DesignSystem, "design-system/typography.css")
	if err != nil {
		t.Fatal(err)
	}
	urls := regexp.MustCompile(`url\("\./(assets/fonts/[^"]+)"\)`).FindAllSubmatch(css, -1)
	if len(urls) == 0 {
		t.Fatal("typography.css names no font")
	}
	for _, url := range urls {
		name := string(url[1])
		font, err := fs.ReadFile(DesignSystem, "design-system/"+name)
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		signature, known := signatures[regexp.MustCompile(`\.[a-z0-9]+$`).FindString(name)]
		if !known || !bytes.HasPrefix(font, signature) {
			t.Errorf("%s is not a font file of a known format", name)
		}
	}
}
