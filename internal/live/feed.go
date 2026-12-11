package live

import (
	"slices"
	"sync"
	"time"

	"github.com/susynth/susynth-glicol/internal/engine"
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
	startAt int64    // the sample Glicol's clock starts on (0: the next block)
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
	notes []engine.ChainNote // the notes that start in the last Chains' frames
	// record, when set, is given each block's notes and the sample the
	// block starts on (a render that collects them)
	record func(at int64, notes []engine.ChainNote)
	pad    [][]float32 // the chains of a block Glicol starts part-way through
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
func (f *feed) start() { f.startOn(0) }

// startOn begins playing on sample at of the engine's clock (0: the next
// block), from the top of Glicol's: silence until then.
func (f *feed) startOn(at int64) {
	f.mu.Lock()
	if !f.on {
		f.on, f.clear, f.startAt = true, true, at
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

// Chains is engine.ChainFeed: the n frames from sample at of every heard
// chain.
func (f *feed) Chains(at int64, n int) ([]string, [][]float32) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.notes = f.notes[:0]
	if f.vm == nil || !f.on || f.startAt >= at+int64(n) {
		return nil, nil
	}
	// the block Glicol starts in: silence before its first sample
	lead := 0
	if f.startAt > at {
		lead = int(f.startAt - at)
	}
	f.startAt = 0
	began := time.Now()
	err := f.prepare()
	took := time.Since(began)
	f.timing.TakeMax = max(f.timing.TakeMax, took)
	var names []string
	var bufs [][]float32
	if err == nil {
		names, bufs, err = f.vm.Chains(n - lead)
	}
	if err == nil && lead > 0 {
		bufs = f.padFront(bufs, lead, n)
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
	for _, nt := range f.vm.Notes() {
		f.notes = append(f.notes, engine.ChainNote{Chain: nt.Chain, Frame: lead + nt.Frame, Note: nt.Note, Voice: nt.Voice, Length: nt.Length})
	}
	if f.record != nil && len(f.notes) > 0 {
		f.record(at, f.notes)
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

// Notes is engine.NoteFeed: the notes that start in the frames the last
// Chains call gave. The engine calls it straight after Chains.
func (f *feed) Notes() []engine.ChainNote {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.notes
}

// padFront moves each chain's sound lead frames later in a block of n,
// with silence before it.
func (f *feed) padFront(bufs [][]float32, lead, n int) [][]float32 {
	for len(f.pad) < len(bufs) {
		f.pad = append(f.pad, nil)
	}
	for c, b := range bufs {
		if cap(f.pad[c]) < 2*n {
			f.pad[c] = make([]float32, 2*n)
		}
		p := f.pad[c][:2*n]
		clear(p[:2*lead])
		copy(p[2*lead:], b)
		f.pad[c] = p
	}
	return f.pad[:len(bufs)]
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
