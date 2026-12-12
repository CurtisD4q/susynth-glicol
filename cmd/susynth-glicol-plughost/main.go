// Command susynth-glicol-plughost is the helper program susynth-glicol will run CLAP and
// VST3 plug-ins in, so a plug-in that crashes ends this program and not
// susynth-glicol, which starts it again and puts it back as it was. susynth-glicol
// starts it; people do not run it themselves. See internal/plughost.
package main

import (
	"fmt"
	"os"

	"github.com/susynth/susynth-glicol/internal/plughost"
)

func main() {
	if len(os.Args) > 1 && (os.Args[1] == "-h" || os.Args[1] == "--help") {
		fmt.Println("susynth-glicol-plughost: the helper susynth-glicol runs plug-ins in. It is started by susynth-glicol; there is nothing to run by hand.")
		return
	}
	out, err := plughost.OwnStdout() // before any plug-in can print to it
	if err != nil {
		fmt.Fprintln(os.Stderr, "susynth-glicol-plughost:", err)
		os.Exit(1)
	}
	if err := plughost.Serve(os.Stdin, out); err != nil {
		fmt.Fprintln(os.Stderr, "susynth-glicol-plughost:", err)
		os.Exit(1)
	}
}
