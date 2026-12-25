" The tests of the functions: run in Vim or Neovim by go test ./test. Writes
" the failures to $GODA_KASANE_RESULT and quits.
set nocompatible encoding=utf-8
scriptencoding utf-8
execute 'set runtimepath^=' . fnameescape(expand('<sfile>:p:h:h'))
execute 'set runtimepath+=' . fnameescape($GODA_KASANE_GODA)
let g:goda_kasane#binary = $GODA_KASANE_BIN

function! s:sent() abort
  return goda#request('kasane', 'sent')
endfunction

function! s:test_romaji() abort
  let list = ['foo', 'かんたんに探す', 'kantan']
  let [matched, positions, scores] = goda_kasane#matchfuzzypos(list, 'kantan')
  call assert_equal(['かんたんに探す', 'kantan'], sort(copy(matched)))
  call assert_equal([0, 1, 2, 3], positions[index(matched, 'かんたんに探す')])
  call assert_equal(v:t_number, type(scores[0]))
  call assert_true(scores[0] >= scores[1], string(scores))
  call assert_equal(matched, goda_kasane#matchfuzzy(list, 'kantan'))
  " The rules of the configuration.
  call assert_equal([['かきゃく'], [[0, 1, 2]]],
        \ goda_kasane#matchfuzzypos(['か', 'かきゃく'], 'cacna')[:1])
endfunction

" What the functions of the editor do with the same arguments.
function! s:test_as_the_editor() abort
  let dicts = [#{t: 'abc'}, #{u: 'b'}, 'b', 1, [1]]
  for args in [
        \ [['abc', 'xyz'], 'b'],
        \ [['abc', 'xyz'], 'q'],
        \ [['abc'], ''],
        \ [['abc'], '  '],
        \ [[], 'a'],
        \ [['abc', 1, {'a': 1}], 'b'],
        \ [['cab b', 'abc'], 'a b', #{matchseq: 1}],
        \ [[#{t: 'abc'}], 'b', #{key: 't'}],
        \ [[#{t: 'abc'}], 'b', #{text_cb: {v -> v.t}}],
        \ [['b'], 'b', #{limit: 0}],
        \ ]
    call assert_equal(call('matchfuzzypos', args)[:1],
          \ call('goda_kasane#matchfuzzypos', args)[:1], string(args))
    call assert_equal(call('matchfuzzy', args),
          \ call('goda_kasane#matchfuzzy', args), string(args))
  endfor
  for args in [[dicts, 'b', #{key: 't'}], [['abc', 'cab b'], 'a b']]
    call assert_equal(sort(call('matchfuzzy', args)),
          \ sort(call('goda_kasane#matchfuzzy', args)), string(args))
  endfor
  for args in [['x', 'b'], [{}, 'b'], [[], []], [[], 'b', 1],
        \ [['b'], 'b', #{key: 1}], [['b'], 'b', #{limit: 'x'}]]
    let errors = []
    for name in ['matchfuzzypos', 'goda_kasane#matchfuzzypos']
      try
        call call(name, args)
        call add(errors, '')
      catch
        call add(errors, matchstr(v:exception, 'E\d\+'))
      endtry
    endfor
    call assert_match('^E', errors[0], string(args))
    call assert_equal(errors[0], errors[1], string(args))
  endfor
endfunction

function! s:test_limit() abort
  let list = map(range(3000), '"item " . v:val')
  call assert_equal(3000, len(goda_kasane#matchfuzzy(list, 'item')))
  let [matched, positions, scores] = goda_kasane#matchfuzzypos(list, 'item', #{limit: 2})
  call assert_equal([2, 2, 2], [len(matched), len(positions), len(scores)])
endfunction

" The items themselves are returned, not copies.
function! s:test_items_are_the_same() abort
  let item = #{text: 'abc'}
  call assert_true(goda_kasane#matchfuzzy([item], 'abc', #{key: 'text'})[0] is item)
endfunction

function! s:test_all_occurrences() abort
  let list = ['かんたんな foo かんたんに']
  call assert_equal([[0, 1, 2, 3]], goda_kasane#matchfuzzypos(list, 'kantan')[1])
  call assert_equal([[0, 1, 2, 3, 10, 11, 12, 13]],
        \ goda_kasane#matchfuzzypos(list, 'kantan', #{all_occurrences: v:true})[1])
endfunction

" A character with its composing ones counts as the editor counts it.
function! s:test_composing() abort
  for text in ["か\u3099きb", "e\u0301b", "👨\u200d👩b", '🇯🇵b', '👍🏽b', '漢字b']
    call assert_equal(matchfuzzypos([text], 'b')[1],
          \ goda_kasane#matchfuzzypos([text], 'b')[1], text)
  endfor
endfunction

" The texts are sent when they changed only.
function! s:test_sent_once() abort
  let list = [#{text: 'abc'}, #{text: 'xyz'}]
  let opts = #{key: 'text'}
  call goda_kasane#matchfuzzy(list, 'a', opts)
  let sent = s:sent()
  call goda_kasane#matchfuzzy(list, 'ab', opts)
  call goda_kasane#matchfuzzypos(copy(list), 'abc', opts)
  call goda_kasane#matchfuzzy(['abc', 'xyz'], 'x')
  call assert_equal(sent, s:sent())
  " Changed in place: an item, and what is in an item.
  call add(list, #{text: 'abd'})
  call assert_equal(['abc', 'abd'], s:texts(goda_kasane#matchfuzzy(list, 'ab', opts)))
  let list[1].text = 'xab'
  call assert_equal(['abc', 'abd', 'xab'], s:texts(goda_kasane#matchfuzzy(list, 'ab', opts)))
  call assert_equal(sent + 2, s:sent())
  let strings = ['abc', 'xyz']
  call goda_kasane#matchfuzzy(strings, 'a')
  let strings[1] = 'xab'
  call assert_equal(['abc', 'xab'], sort(goda_kasane#matchfuzzy(strings, 'ab')))
endfunction

function! s:texts(items) abort
  return sort(map(copy(a:items), 'v:val.text'))
endfunction

" A binary started again has the texts sent to it.
function! s:test_restart() abort
  let list = ['abc', 'xyz']
  call goda_kasane#matchfuzzy(list, 'a')
  call goda#stop('kasane')
  call assert_equal(['abc'], goda_kasane#matchfuzzy(list, 'ab'))
  call assert_equal(1, s:sent())
endfunction

let s:ran = 0
for s:name in map(split(execute('function /_test_'), "\n"), 'matchstr(v:val, ''<SNR>\d\+_test_\w\+'')')
  let s:ran += 1
  let s:before = len(v:errors)
  try
    call call(s:name, [])
  catch
    call add(v:errors, v:throwpoint . ': ' . v:exception)
  endtry
  let s:failed = remove(v:errors, s:before, -1)
  call extend(v:errors, map(s:failed, 'substitute(s:name, ".*_test_", "", "") . ": " . v:val'))
endfor
call writefile(v:errors + ['# ' . s:ran], $GODA_KASANE_RESULT)
qall!
