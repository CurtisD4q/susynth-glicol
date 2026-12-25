// Command glicolmod is Glicol's reader as a module: the reader.wasm of the
// Glicol module, which reads a set as the Glicol that is built in does.
//
//	./build.sh go
package main

import (
	"github.com/CurtisD4q/susynth-glicol-module/glicol"
	"github.com/CurtisD4q/susynth/kit/modguest"
)

func init() { modguest.Serve(glicol.Lang) }

func main() {}
