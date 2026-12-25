" goda-kasane.vim: matchfuzzy() and matchfuzzypos() on kasane, a Japanese
" fuzzy search engine.
" The arguments and results are those of the functions of the editor (see
" |goda_kasane|). Everything under goda_kasane#internal# is internal.

function! goda_kasane#matchfuzzypos(list, str, dict = {}) abort
  return goda_kasane#internal#match(a:list, a:str, a:dict, v:true)
endfunction

function! goda_kasane#matchfuzzy(list, str, dict = {}) abort
  return goda_kasane#internal#match(a:list, a:str, a:dict, v:false)[0]
endfunction

" Build the binary from g:goda_kasane#config_dir. goda.vim builds it by itself
" when it is missing or outdated: this is for a rebuild while it runs, and
" what its errors say to call.
function! goda_kasane#build() abort
  call goda_kasane#internal#build()
endfunction
