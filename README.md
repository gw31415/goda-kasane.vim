# goda-kasane.vim

ローマ字で日本語を探せる `matchfuzzypos()` と `matchfuzzy()` です。検索エンジンの
[kasane](https://github.com/gw31415/kasane) を
[goda.vim](https://github.com/Shougo/goda.vim) で Vim と Neovim につなぎます。

```vim
echo goda_kasane#matchfuzzy(['検索の結果', 'かんたんに探す', 'foo'], 'kensa')
" => ['検索の結果']
```

引数と戻り値は標準の関数と同じなので、`matchfuzzypos()` を使うところや、照合する
関数を差し替えられるプラグインでそのまま使えます。

- 続けて呼ぶ間は、一覧が変わったときだけ検索エンジンに送ります。長い一覧を1文字
  打つたびに絞り込む使い方に向きます
- Vim 9.1 以降、Neovim 0.11 以降

## インストール

goda.vim と一緒に入れます。ビルドに Go と C コンパイラが要ります
(Linux amd64/arm64、macOS arm64)。

```vim
Plug 'Shougo/goda.vim'
Plug 'gw31415/goda-kasane.vim'
```

1. 設定モジュール(`main.go` を持つ自分の Go モジュール)を作ります。dotfiles に
   置いておくと便利です。

   ```sh
   mkdir -p ~/.vim/goda-kasane && cd ~/.vim/goda-kasane   # Neovim: ~/.config/nvim/goda-kasane
   go mod init goda-kasane-config
   go get github.com/gw31415/goda-kasane.vim@latest
   ```

2. 漢字の読みに使う辞書(Lindera IPADIC)を取ってきます。無くても動きますが、
   ローマ字で探せるのはかなだけになります。

   ```sh
   curl -LO https://github.com/lindera/lindera/releases/download/v7.2.0/lindera-ipadic-7.2.0.zip
   unzip lindera-ipadic-7.2.0.zip -d ~/.local/share
   ```

3. `main.go` を書いて `go mod tidy` を実行します。辞書は絶対パスで書きます。

   ```go
   package main

   import (
   	"github.com/Shougo/goda.vim/host"
   	gk "github.com/gw31415/kasane/go"

   	"github.com/gw31415/goda-kasane.vim/kasane"
   )

   func main() {
   	host.Main(kasane.Plugin(gk.Options{
   		ReadingDictionary: "/home/you/.local/share/lindera-ipadic",
   		// ローマ字表を変えるとき (例: ca → か)
   		RomajiRules: []gk.RomajiRule{
   			{Op: gk.RomajiReplace, Key: "ca", Kana: []string{"か"}},
   		},
   	}))
   }
   ```

最初に呼んだときに goda.vim がバイナリをビルドします。kasane の設定は
[kasane の Go バインディングの README](https://github.com/gw31415/kasane/tree/main/go)
にあります。ローマ字表を JSON などの別ファイルに置き、`main.go` が起動時に読むように
すれば、表を変えてもビルドし直さずに済みます。

## 使う例

[goda-anymotion.vim](https://github.com/gw31415/goda-anymotion.vim)(画面の中の好きな
場所へ飛ぶ):

```vim
let g:goda_anymotion#engine = 'goda_kasane#matchfuzzypos'
let g:goda_anymotion#engine_params = #{all_occurrences: v:true}
let g:goda_anymotion#unit = 'line'
```

## ドキュメント

[`:help goda_kasane`](doc/goda_kasane.txt)。標準の関数との違いもここにあります。

テストは `go test -count=1 ./...` です(入っている Vim と Neovim で動かします)。

## License

MIT
