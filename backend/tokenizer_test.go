package backend

import (
	"testing"

	"github.com/pkoukk/tiktoken-go"
)

func TestTiktokenLoadsOffline(t *testing.T) {
	t.Setenv("TIKTOKEN_CACHE_DIR", t.TempDir()) // empty cache: a download would be required without the offline loader

	for _, name := range []string{"cl100k_base", "o200k_base"} {
		enc, err := tiktoken.GetEncoding(name)
		if err != nil {
			t.Fatalf("GetEncoding(%q): %v", name, err)
		}
		if n := len(enc.Encode("hello world", nil, nil)); n != 2 {
			t.Errorf("%s: got %d tokens for \"hello world\", want 2", name, n)
		}
	}
}
