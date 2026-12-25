// A binary of goda-kasane.vim for the tests (go test ./test): the plugin with
// two romaji rules, and "sent", how many times the editor sent its texts.
package main

import (
	"context"
	"sync/atomic"

	"github.com/Shougo/goda.vim/host"
	"github.com/Shougo/goda.vim/sdk"
	gk "github.com/gw31415/kasane/go"

	"github.com/gw31415/goda-kasane.vim/kasane"
)

func main() {
	host.Main(&counting{Plugin: kasane.Plugin(gk.Options{
		RomajiRules: []gk.RomajiRule{
			{Op: gk.RomajiReplace, Key: "ca", Kana: []string{"か"}},
			{Op: gk.RomajiReplace, Key: "cna", Kana: []string{"きゃ"}},
		},
	})})
}

type counting struct {
	sdk.Plugin
	sent atomic.Int64
}

func (c *counting) ScriptVersion() int { return kasane.ScriptVersion }

func (c *counting) Handlers() map[string]sdk.Handler {
	handlers := c.Plugin.Handlers()
	items := handlers["items"]
	handlers["items"] = func(ctx context.Context, h sdk.Host, params []any) (any, error) {
		c.sent.Add(1)
		return items(ctx, h, params)
	}
	handlers["sent"] = func(context.Context, sdk.Host, []any) (any, error) {
		return c.sent.Load(), nil
	}
	return handlers
}
