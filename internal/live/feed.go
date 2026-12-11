package live

import (
	"slices"
	"sync"
	"time"

	"github.com/susynth/susynth-glicol/internal/glicol"
	"github.com/susynth/susynth-glicol/internal/glicolvm"
)

// feed is the Glicol that is heard, as the engine sees it: an
// engine.ChainFeed. Everything Glicol does happens on the thread that
// renders, inside Chains; the rest of the program only leaves word here of
// what it should do with the next block.
type feed struct {
	mu sync.Mutex
	vm *glicolvm.VM // nil until Glicol has started

	on      bool     // playing
	clear   bool     // forget the code and start the clock again, before the next block
	code    *string  // new code for the next block
	samples []sample // the samples it names
	has     map[string]bool
	order   []string
	bpm     float64
	sentBPM float64
	waitBar bool
	sentBar bool
	sentAny bool

	err      error // Glicol itself failed
	silenced int64 // samples that were not numbers, not yet reported
	seen     int64
	timing   Timing

	names []string
	bufs  [][]float32
}

func (f *feed) setVM(vm *glicolvm.VM) {
	f.mu.Lock()
	if f.vm != nil {
		f.vm.Close()
	}
	f.vm, f.sentAny, f.seen, f.err, f.has = vm, false, 0, nil, nil
	f.mu.Unlock()
}

func (f *feed) close() {
	f.mu.Lock()
	if f.vm != nil {
		f.vm.Close()
		f.vm = nil
	}
	f.on = false
	f.mu.Unlock()
}

func (f *feed) setBPM(bpm float64) {
	f.mu.Lock()
	f.bpm = bpm
	f.mu.Unlock()
}

func (f *feed) setWaitBar(wait bool) {
	f.mu.Lock()
	f.waitBar = wait
	f.mu.Unlock()
}

// setCode leaves code for the next block, with the samples it names. The
// order its chains are written in is the order of the tracks.
func (f *feed) setCode(code string, samples []sample) {
	f.mu.Lock()
	f.code, f.order, f.samples = &code, glicol.Heard(code), samples
	f.mu.Unlock()
}

// start begins playing with the next block, from the top of Glicol's
// clock. It is also what engine.PlayThen calls, with the engine locked (as
// Chains is called), so the two clocks start on the same sample.
func (f *feed) start() {
	f.mu.Lock()
	if !f.on {
		f.on, f.clear = true, true
	}
	f.mu.Unlock()
}

func (f *feed) stop() {
	f.mu.Lock()
	f.on, f.code = false, nil
	f.mu.Unlock()
}

func (f *feed) takeErr() error {
	f.mu.Lock()
	defer f.mu.Unlock()
	err := f.err
	f.err = nil
	return err
}

func (f *feed) takeSilenced() int64 {
	f.mu.Lock()
	defer f.mu.Unlock()
	n := f.silenced
	f.silenced = 0
	return n
}

func (f *feed) takeTiming() Timing {
	f.mu.Lock()
	defer f.mu.Unlock()
	t := f.timing
	f.timing = Timing{}
	return t
}

// Chains is engine.ChainFeed: the next n frames of every heard chain.
func (f *feed) Chains(n int) ([]string, [][]float32) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.vm == nil || !f.on {
		return nil, nil
	}
	began := time.Now()
	err := f.prepare()
	took := time.Since(began)
	f.timing.TakeMax = max(f.timing.TakeMax, took)
	var names []string
	var bufs [][]float32
	if err == nil {
		names, bufs, err = f.vm.Chains(n)
	}
	if err != nil {
		// Glicol failed and cannot go on. The sound stops here; the
		// sequencer starts another Glicol.
		f.err, f.on, f.code = err, false, nil
		f.timing.Crashes++
		return nil, nil
	}
	f.timing.Blocks++
	f.timing.BlockMax = max(f.timing.BlockMax, time.Since(began)-took)
	if nn := f.vm.NotNumbers(); nn != f.seen {
		f.silenced += nn - f.seen
		f.seen = nn
	}
	// Glicol gives the chains by name; the tracks follow the code.
	f.names, f.bufs = f.names[:0], f.bufs[:0]
	for _, want := range f.order {
		if i := slices.Index(names, want); i >= 0 {
			f.names, f.bufs = append(f.names, want), append(f.bufs, bufs[i])
		}
	}
	for i, name := range names {
		if !slices.Contains(f.order, name) {
			f.names, f.bufs = append(f.names, name), append(f.bufs, bufs[i])
		}
	}
	return f.names, f.bufs
}

// prepare does what was asked for since the last block.
func (f *feed) prepare() error {
	if f.clear {
		f.clear = false
		if err := f.vm.Clear(); err != nil {
			return err
		}
	}
	if !f.sentAny || f.waitBar != f.sentBar {
		if err := f.vm.WaitForBar(f.waitBar); err != nil {
			return err
		}
		f.sentBar = f.waitBar
	}
	if !f.sentAny || f.bpm != f.sentBPM {
		if err := f.vm.SetBPM(f.bpm); err != nil {
			return err
		}
		f.sentBPM = f.bpm
	}
	f.sentAny = true
	if f.code != nil {
		code := *f.code
		f.code = nil
		if f.has == nil {
			f.has = map[string]bool{}
		}
		for _, sm := range f.samples {
			if !f.has[sm.name] {
				if err := f.vm.AddSample(sm.name, sm.left, sm.right, sm.rate); err != nil {
					return err
				}
				f.has[sm.name] = true
			}
		}
		f.samples = nil
		// The trial Glicol has already taken this code, so a refusal here
		// is not expected; if there is one, what plays carries on.
		if err := f.vm.Update(code); err != nil {
			if _, refused := err.(*glicolvm.Error); !refused {
				return err
			}
		}
	}
	return nil
}
