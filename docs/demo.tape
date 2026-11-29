# Records docs/demo.gif. Run from the repo root: go build && vhs docs/demo.tape
Output docs/demo.gif

Set Shell "bash"
Set FontSize 18
Set Width 1000
Set Height 240
Set Padding 20
Set TypingSpeed 40ms

# Seed a state file with two stopwatches that already have time on them.
# They load paused, so start both before showing.
Hide
Type `S=$(mktemp -u) && printf '%s' '{"watches":[{"name":"Compose the Quixote","elapsed_ns":5264263210000000,"running":false},{"name":"Foobar concept project","elapsed_ns":17892470000000,"running":false}],"cursor":0}' > $S && clear && ./multistop -state $S`
Enter
Sleep 500ms
Space
Down
Space
Sleep 200ms
Show

Sleep 1.5s

# Pause "Foobar concept project"
Space
Sleep 1.5s

# Add a third stopwatch and start it
Type "n"
Sleep 700ms
Type "repo cleanup"
Sleep 700ms
Enter
Space
Sleep 3s

Hide
Type "q"
