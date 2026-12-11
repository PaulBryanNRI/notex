package backend

import (
	"github.com/pkoukk/tiktoken-go"
	tiktoken_loader "github.com/pkoukk/tiktoken-go-loader"
)

// Serve tiktoken BPE vocabularies from files embedded in the binary instead of
// downloading them from openaipublic.blob.core.windows.net on first use, so
// token counting (e.g. langchaingo's llms.CountTokens) works fully offline.
func init() {
	tiktoken.SetBpeLoader(tiktoken_loader.NewOfflineLoader())
}
