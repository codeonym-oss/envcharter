# The README's and the docs home page's demo.
Output docs/_static/demo.gif
Set Shell bash
Set FontSize 17
Set Width 1160
Set Height 620
Set Padding 24
Set Theme "Catppuccin Mocha"
Set TypingSpeed 40ms
Set CursorBlink false

Hide
Type "export PATH=/vhs/bin:$PATH PS1='$ ' && cp -r docs/examples/shop /tmp/shop && cd /tmp/shop && clear" Enter
Sleep 500ms
Show
Type "tail -12 api.spec.env    # the contract, committed" Sleep 400ms Enter Sleep 4s
Hide
Type "clear" Enter Sleep 300ms
Show
Type "envcharter generate" Sleep 400ms Enter Sleep 4s
Type "envcharter fill" Sleep 400ms Enter Sleep 1500ms
Type "sk_test_too_short" Sleep 300ms Enter Sleep 2s
Hide
Type "sk_test_0123456789abcdef" Enter
Show
Sleep 1s
Type "envcharter check" Sleep 400ms Enter Sleep 3s
Hide
Type "clear" Enter Sleep 300ms
Show
Type "# One command rotates a password and every copy of it" Sleep 400ms Enter
Type "envcharter rotate db.env:POSTGRES_PASSWORD --files-only" Sleep 400ms Enter Sleep 4s
Type "envcharter check" Sleep 400ms Enter Sleep 4s
