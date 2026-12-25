// The configuration module of goda-kasane.vim: copy this directory to
// g:goda_kasane#config_dir ("goda-kasane" in stdpath('config') of Neovim,
// ~/.vim of Vim) and edit it. goda.vim builds it.
package main

import (
	"github.com/Shougo/goda.vim/host"
	gk "github.com/gw31415/kasane/go"

	"github.com/gw31415/goda-kasane.vim/kasane"
)

func main() {
	host.Main(kasane.Plugin(gk.Options{
		// The directory of the dictionary that reads kanji (Lindera IPADIC):
		// without it, romaji reaches kana only.
		//   ReadingDictionary: "/home/you/.local/share/lindera-ipadic",
	}))
}
