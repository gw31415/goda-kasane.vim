" Internal: the requests to the plugin "kasane" of the binary built from
" g:goda_kasane#config_dir:
"   items(id, texts)        the texts to search from now on
"   match(id, query, opts)  -> [indexes, positions, scores, composed], or null
"                           when the texts of the binary are not those of id

" Bump with kasane.ScriptVersion (Go) when the requests change.
let s:version = 1
let s:goda = goda#configured#new('kasane', #{
      \ version: s:version,
      \ module: 'github.com/gw31415/goda-kasane.vim',
      \ status: v:false,
      \ })
call s:goda.register()

" The texts sent last (a copy: the list of the caller may change in place).
let s:texts = []
let s:id = 0

function! goda_kasane#internal#build() abort
  call s:goda.build()
  call s:goda.register()
endfunction

function! goda_kasane#internal#match(list, str, dict, positions) abort
  " The function of the editor checks the arguments: its errors are ours.
  call matchfuzzypos(type(a:list) == v:t_list ? [] : a:list, a:str, a:dict)
  if empty(a:list) || a:str !~# '\S'
    return [[], [], []]
  endif
  let texts = s:texts_of(a:list, a:dict)
  let opts = #{
        \ limit: get(a:dict, 'limit', 0),
        \ matchseq: has_key(a:dict, 'matchseq') ? v:true : v:false,
        \ all_occurrences: get(a:dict, 'all_occurrences', 0) ? v:true : v:false,
        \ positions: a:positions,
        \ }
  " A binary started again has none of the texts sent before.
  let result = texts ==# s:texts ? s:request(a:str, opts) : v:null
  if result is v:null
    call s:send(texts)
    let result = s:request(a:str, opts)
  endif
  let [indexes, positions, scores, composed] = result
  for i in composed
    let positions[i] = s:chars(texts[indexes[i]], positions[i])
  endfor
  return [map(indexes, 'a:list[v:val]'), positions, scores]
endfunction

function! s:request(str, opts) abort
  return goda#request('kasane', 'match', s:id, a:str, a:opts)
endfunction

function! s:send(texts) abort
  let s:texts = []
  let s:id += 1
  call goda#request('kasane', 'items', s:id,
        \ map(copy(a:texts), 'type(v:val) == v:t_string ? v:val : ""'))
  let s:texts = a:texts
endfunction

" The text of each item, not a String when it has none. A copy.
function! s:texts_of(list, dict) abort
  if has_key(a:dict, 'key')
    let key = a:dict.key
    return map(copy(a:list), 'type(v:val) == v:t_dict ? get(v:val, key) : v:val')
  elseif !empty(get(a:dict, 'text_cb', ''))
    let Text = type(a:dict.text_cb) == v:t_func ? a:dict.text_cb : function(a:dict.text_cb)
    return map(copy(a:list), 'type(v:val) == v:t_dict ? Text(v:val) : v:val')
  endif
  return copy(a:list)
endfunction

" {positions}, code points of {text}, as characters, which the editor counts
" with their composing characters.
function! s:chars(text, positions) abort
  return uniq(map(a:positions, 'charidx(a:text, byteidxcomp(a:text, v:val))'))
endfunction
