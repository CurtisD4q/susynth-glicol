package glicol

import (
	"regexp"
	"sort"
	"strings"
	"unicode"
)

// Nodes is every node name Glicol 0.13.4 knows, as its grammar has them.
var Nodes = map[string]bool{
	"sin": true, "saw": true, "squ": true, "tri": true, "noise": true, "noiz": true, "imp": true,
	"sig": true, "constsig": true, "points": true, "adc": true,
	"seq": true, "choose": true, "speed": true, "arrange": true, "psampler": true,
	"sp": true, "sampler": true, "sawsynth": true, "squsynth": true, "trisynth": true,
	"psynth": true, "p_synth": true, "pattern_synth": true, "msgsynth": true, "msg_synth": true,
	"bd": true, "sn": true, "hh": true,
	"mul": true, "add": true, "pan": true, "balance": true, "mix": true, "sendpass": true, "get": true,
	"lpf": true, "hpf": true, "rhpf": true, "onepole": true,
	"delayn": true, "delayms": true, "apfmsgain": true, "apfgain": true, "plate": true, "reverb": true,
	"envperc": true, "adsr": true,
	"expr": true, "eval": true, "meta": true, "script": true,
}

// ruleWords says what each of Glicol's grammar rules is, in plain words.
var ruleWords = map[string]string{
	"EOI":          "the end of the line",
	"block":        "a chain's name and a colon (such as o:)",
	"reference":    "a chain's name (such as ~lfo)",
	"node":         "a node (such as sin, seq or mul)",
	"number":       "a number",
	"float":        "a number with a point (such as 300.0)",
	"integer":      "a whole number",
	"symbol":       `a sample's name (such as \kick)`,
	"chain":        "a chain (such as sin 440 >> mul 0.1)",
	"line":         "a chain's name and a colon (such as o:)",
	"note":         "a note (a MIDI number) or _ for a rest",
	"rest":         "_ for a rest",
	"note_ref":     "~ and one letter (such as ~a)",
	"compound":     "a step of the sequence",
	"code":         "code between backticks",
	"pattern":      "a quoted pattern",
	"event":        "a quoted event",
	"bar":          "a fraction (such as 1/4)",
	"time":         "a time",
	"point":        "a point (such as 1/4 => 0.5)",
	"value_time":   "a value and a time (such as 60@0.5)",
	"comment":      "a comment",
	"eval_content": "an expression",

	"loose_match":     ".. (every chain whose name begins so)",
	"points":          "points (such as [1/4 => 0.5])",
	"point_node":      "points (such as [1/4 => 0.5])",
	"math_expression": "/ or * and a number",
	"is_looping":      "! to play it round and round",
	"sign":            "+ or -",
	"ms":              "a time in milliseconds (such as 10_ms)",
	"second":          "a time in seconds (such as 0.1_s)",

	"pattern_event_body": "a value and a time (such as 60@0.5)",
	"compound_notes":     "the steps of the sequence",
	"node_name":          "a node's name",
	"eval_sentence":      "an assignment (such as x := in * 2;)",
	"assign_to":          "a name to give a value to",
	"assign_value":       "an expression",
	"value_char":         "an expression",
	"valid_token":        "an expression",
	"return":             "an expression",
	"inner":              "code between backticks",
	"char":               "code between backticks",
}

var expected = regexp.MustCompile(`^expected \[([^\]]*)\](?:, and not \[([^\]]*)\])?$`)

// Explain puts one of Glicol's own messages into plain words, and says what
// was found where it stopped. line is the line the error is on, col its
// column from 1 (0 when Glicol gave none).
func Explain(msg, line string, col int) string { return explain(msg, line, "", col) }

// explain is Explain with the lines after the one the error is on.
func explain(msg, line, after string, col int) string {
	m := expected.FindStringSubmatch(msg)
	if m == nil {
		return msg
	}
	if strings.TrimSpace(m[1]) == "loose_match" {
		return nameAlone(line, col)
	}
	want := words(m[1])
	var b strings.Builder
	if len(want) == 0 {
		b.WriteString("Glicol cannot read this")
	} else {
		b.WriteString("Glicol expected ")
		b.WriteString(orList(want))
	}
	if found := tokenAt(line, col); found != "" && !(found == ruleWords["EOI"] && strings.Contains(b.String(), found)) {
		b.WriteString(", and found ")
		b.WriteString(found)
	}
	if hint := hintFor(line, after, col); hint != "" {
		b.WriteString(". ")
		b.WriteString(hint)
	}
	return b.String()
}

// nameAlone is what is said where Glicol has read a name and can only go on
// with the .. that may follow one, which it calls loose_match. That is not
// what was meant. Either a line begins with a name and has no colon after
// it, or something earlier in the chain was not read as a node, and Glicol
// took what follows for the name of the next chain.
func nameAlone(line string, col int) string {
	r := []rune(line)
	at := min(max(col-1, 0), len(r))
	before := string(r[:at])
	if !strings.Contains(before, ":") {
		said, name := "Glicol expected a colon after the chain's name", strings.TrimSpace(before)
		if name != "" {
			said += " “" + name + "”"
		}
		if found := tokenAt(line, col); found != "" {
			said += ", and found " + found
		}
		if at < len(r) && !unicode.IsSpace(r[at]) && !strings.ContainsRune(">;,|", r[at]) {
			return said + ". A name has small letters, digits and _ in it, and no more"
		}
		switch {
		case sonicPi[name]:
			return said + ". " + isSonicPi
		case Nodes[name]:
			return said + ". A line begins with a name for the chain and a colon (such as o: " + name + " …)"
		}
		return said
	}
	i := at
	for i > 0 && !unicode.IsSpace(r[i-1]) {
		i--
	}
	said := "Glicol cannot read this"
	if word := string(r[i:at]); word != "" {
		said = "Glicol cannot read “" + word + "” here"
	}
	// the node it is in: a misspelt one is the mistake
	_, node, _ := strings.Cut(before, ":")
	if k := strings.LastIndex(node, ">>"); k >= 0 {
		node = node[k+2:]
	}
	f := strings.FieldsFunc(node, func(c rune) bool { return unicode.IsSpace(c) || c == ',' || c == '|' })
	if len(f) > 1 && isWord(f[0]) && !Nodes[f[0]] {
		return said + ". " + noNode(f[0])
	}
	return said
}

// sonicPi are the words that tell a line of Sonic Pi.
var sonicPi = map[string]bool{"live_loop": true, "play": true, "sleep": true, "use_bpm": true}

const isSonicPi = "That is Sonic Pi; a Glicol chain is a name, a colon and nodes joined by >>"

// noNode says that Glicol has no node called w, and which was meant, if one
// is close.
func noNode(w string) string {
	if near := nearest(w); near != "" {
		return "There is no node called " + w + "; did you mean " + near + "?"
	}
	return "There is no node called " + w
}

func words(list string) []string {
	var out []string
	seen := map[string]bool{}
	rules := strings.Split(list, ",")
	for _, r := range rules {
		r = strings.TrimSpace(r)
		w := ruleWords[r] // one with no words is a name of the grammar's own, which says nothing
		if w == "" && Nodes[r] {
			w = r
		}
		if r == "loose_match" && len(rules) > 1 {
			continue // it may follow any name, and is not what was meant
		}
		if w != "" && !seen[w] {
			seen[w] = true
			out = append(out, w)
		}
	}
	// The end of the line reads best last.
	sort.SliceStable(out, func(i, j int) bool { return out[j] == ruleWords["EOI"] && out[i] != out[j] })
	return out
}

func orList(ws []string) string {
	switch len(ws) {
	case 1:
		return ws[0]
	case 2:
		return ws[0] + " or " + ws[1]
	}
	return strings.Join(ws[:len(ws)-1], ", ") + " or " + ws[len(ws)-1]
}

// tokenAt is the word at column col (from 1) of line, quoted, or "" when
// there is none.
func tokenAt(line string, col int) string {
	r := []rune(line)
	if col < 1 || col > len(r)+1 {
		return ""
	}
	i := col - 1
	if i >= len(r) || strings.TrimSpace(string(r[i:])) == "" {
		return "the end of the line"
	}
	for i < len(r) && unicode.IsSpace(r[i]) {
		i++
	}
	j := i
	for j < len(r) && !unicode.IsSpace(r[j]) {
		j++
	}
	return "“" + string(r[i:j]) + "”"
}

// hintFor says what is most likely meant, for the mistakes made most. after
// is the code after the line.
func hintFor(line, after string, col int) string {
	tok := strings.Trim(tokenAt(line, col), "“”")
	// A misspelt node reads to Glicol as a chain's name ("lfp" for lpf), so
	// it stops on the number after it: the word before is the mistake.
	if prev := wordBefore(line, col); prev != "" && !Nodes[prev] && (tok == "the end of the line" || !isWord(tok)) {
		if near := nearest(prev); near != "" {
			return "There is no node called " + prev + "; did you mean " + near + "?"
		}
	}
	switch {
	case tok == "the end of the line":
		return ""
	case strings.HasPrefix(tok, "##"):
		if r := []rune(line); strings.Contains(string(r[col-1:])[strings.Index(string(r[col-1:]), "##")+2:]+"\n"+after, "#") {
			// it is whole, and Glicol was given it: running it failed, or
			// there was nothing to run it with
			return "This is JavaScript (##...#), and it was not run: Glicol does not read it"
		}
		return "This is JavaScript (##...#) with no closing #: glicol.org runs it from ## to the next #"
	case strings.HasPrefix(tok, "#"):
		return "Comments in Glicol start with //"
	case strings.HasPrefix(tok, ":"):
		return `Glicol has no :symbols: a sample is \name, a note is a MIDI number`
	case sonicPi[tok]:
		return isSonicPi
	case isWord(tok) && !Nodes[tok]:
		return noNode(tok)
	}
	return ""
}

// wordBefore is the word just before column col (from 1), when it follows
// >> and is not a ~name: a node's place.
func wordBefore(line string, col int) string {
	r := []rune(line)
	i := min(max(col-1, 0), len(r))
	for i > 0 && unicode.IsSpace(r[i-1]) {
		i--
	}
	j := i
	for j > 0 && (unicode.IsLetter(r[j-1]) || unicode.IsDigit(r[j-1]) || r[j-1] == '_') {
		j--
	}
	if j == i || !strings.HasSuffix(strings.TrimRightFunc(string(r[:j]), unicode.IsSpace), ">>") {
		return ""
	}
	return string(r[j:i])
}

func isWord(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if !(unicode.IsLetter(r) || r == '_' || unicode.IsDigit(r)) {
			return false
		}
	}
	return unicode.IsLetter([]rune(s)[0])
}

// nearest is the node name closest to w, if one is close.
func nearest(w string) string {
	best, bd := "", 3
	for n := range Nodes {
		if d := distance(w, n); d < bd || (d == bd && best != "" && n < best) {
			best, bd = n, d
		}
	}
	if bd > 2 || (bd == 2 && len(w) < 4) {
		return ""
	}
	return best
}

func distance(a, b string) int {
	ra, rb := []rune(a), []rune(b)
	prev, pprev := make([]int, len(rb)+1), make([]int, len(rb)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(ra); i++ {
		cur := make([]int, len(rb)+1)
		cur[0] = i
		for j := 1; j <= len(rb); j++ {
			cost := 1
			if ra[i-1] == rb[j-1] {
				cost = 0
			}
			cur[j] = min(prev[j]+1, cur[j-1]+1, prev[j-1]+cost)
			// two letters the wrong way round are one mistake
			if i > 1 && j > 1 && ra[i-1] == rb[j-2] && ra[i-2] == rb[j-1] {
				cur[j] = min(cur[j], pprev[j-2]+1)
			}
		}
		pprev, prev = prev, cur
	}
	return prev[len(rb)]
}

// advice is what to write in place of a node Glicol's engine refuses,
// said after its own reason.
var advice = map[string]string{
	"sendpass": "use the ~chain itself where it is wanted, or mix ~a ~b",
}

// Advise adds, to the engine's refusal of a node ("sendpass: why"), what
// to write instead, where there is something.
func Advise(msg string) string {
	msg = arithmetic(msg)
	if node, _, ok := strings.Cut(msg, ": "); ok && advice[node] != "" {
		return msg + ". Instead: " + advice[node]
	}
	return msg
}

// sum is where the engine says why the sum of an expr or eval cannot be
// done, in the names its library has for it: (Undefined("n")).
var sum = regexp.MustCompile(`(does not read as arithmetic|cannot be worked out) \((\w+)(?:\("(.*?)"\))?\)`)

// arithmetic puts that why into plain words.
func arithmetic(msg string) string {
	m := sum.FindStringSubmatchIndex(msg)
	if m == nil {
		return msg
	}
	about := ""
	if m[6] >= 0 {
		about = strings.ReplaceAll(msg[m[6]:m[7]], `\"`, `"`)
	}
	why := ""
	switch msg[m[4]:m[5]] {
	case "Undefined":
		why = "nothing in it is called " + about
	case "UnparsedTokensRemaining":
		why = "it makes no sense from “" + about + "” on"
	case "InvalidValue":
		why = "a number or a name is missing in it, or is not one"
	case "EofWhileParsing", "EOF":
		switch about {
		case "parentheses":
			why = "a ( in it is not closed"
		case "square brackets":
			why = "a [ in it is not closed"
		default:
			why = "it ends too soon"
		}
	case "Expected":
		why = "a comma or a ) is missing in it"
	default:
		return msg
	}
	return msg[:m[3]] + ": " + why + msg[m[1]:]
}
