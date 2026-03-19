package compress

import (
	"strings"
	"testing"
)

func TestNormalizeWhitespace(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{
			"trailing spaces",
			"hello   \nworld  \n",
			"hello\nworld",
		},
		{
			"multiple blank lines",
			"a\n\n\n\n\nb",
			"a\nb",
		},
		{
			"decorative lines",
			"title\n==========\ncontent",
			"title\ncontent",
		},
		{
			"progress bar",
			"downloading\n[####      ] 40%\ndone",
			"downloading\ndone",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := NormalizeWhitespace(tt.in)
			got = strings.TrimSpace(got)
			want := strings.TrimSpace(tt.want)
			if got != want {
				t.Errorf("NormalizeWhitespace:\ngot:  %q\nwant: %q", got, want)
			}
		})
	}
}
