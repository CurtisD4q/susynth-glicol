package main

import _ "embed"

// manPage is susynth-glicol(1), in roff: `susynth-glicol install` puts it in man1 beside
// the program (~/.local/share/man/man1, or /usr/local/share/man/man1 with
// --system), and `susynth-glicol uninstall` takes it away. Keep it in step with
// usage in main.go, which says the same in short.
//
//go:embed susynth-glicol.1
var manPage string
