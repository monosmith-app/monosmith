package projectstandard

import "testing"

func TestUnescapeHTMLGivesBackTheTextAPersonWrites(t *testing.T) {
	bs := string([]byte{0x5c})
	for in, want := range map[string]string{
		`"` + bs + `u003crootDir` + bs + `u003e/src"`: `"<rootDir>/src"`,
		`"a ` + bs + `u0026` + bs + `u0026 b"`:        `"a && b"`,
		`"` + bs + `u003C` + bs + `u003E"`:            `"<>"`,
		`"plain"`:                                     `"plain"`,
		`"` + bs + bs + `u003c"`:                      `"` + bs + bs + `u003c"`,
		`"` + bs + `u00e9"`:                           `"` + bs + `u00e9"`,
	} {
		if got := string(unescapeHTML([]byte(in))); got != want {
			t.Errorf("unescapeHTML(%s) = %s, want %s", in, got, want)
		}
	}
}
