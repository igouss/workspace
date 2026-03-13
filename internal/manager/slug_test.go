package manager

import "testing"

func TestSlug(t *testing.T) {
	cases := []struct {
		input string
		want  string
	}{
		{"os.old", "os_old"},
		{"ai-code-review", "ai_code_review"},
		{"MyProject", "myproject"},
		{"workspace", "workspace"},
		{"foo  bar", "foo_bar"},        // multiple spaces → single _
		{"---", "_"},                   // all non-alnum
		{"Hello World!", "hello_world_"}, // trailing punctuation
	}

	for _, tc := range cases {
		got := slug(tc.input)
		if got != tc.want {
			t.Errorf("slug(%q) = %q, want %q", tc.input, got, tc.want)
		}
	}
}
