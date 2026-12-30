package view

import (
	"fmt"
	"math"
	"strconv"
	"unicode/utf16"
	"unicode/utf8"
)

// DecodeState reads the JSON of a State into s, as encoding/json writes it (the
// json tags of the State types): a field the JSON leaves out, or gives as null,
// is zero, a key it does not know is skipped, and a team's mode is its name,
// single, simul, turns or tag. It does what encoding/json does in about a
// fiftieth of the time, which a lifebar drawn every frame in WebAssembly needs:
// reflection there costs more than the composition itself.
func DecodeState(data []byte, s *State) error {
	*s = State{MaxDraws: [2]int{NoDrawLimit, NoDrawLimit}, RoundTicks: NoClock, FadeOutTicks: NoClock}
	d := decoder{data: data}
	d.state(s)
	d.skipSpace()
	if d.err == nil && d.pos != len(d.data) {
		d.fail("unexpected data after the state")
	}
	return d.err
}

// UnmarshalJSON is DecodeState, so encoding/json reads a State the same way.
func (s *State) UnmarshalJSON(data []byte) error { return DecodeState(data, s) }

type decoder struct {
	data []byte
	pos  int
	err  error
}

func (d *decoder) fail(format string, args ...any) {
	if d.err == nil {
		d.err = fmt.Errorf("view: state JSON at byte %d: %s", d.pos, fmt.Sprintf(format, args...))
	}
}

func (d *decoder) skipSpace() {
	for d.pos < len(d.data) {
		switch d.data[d.pos] {
		case ' ', '\t', '\n', '\r':
			d.pos++
		default:
			return
		}
	}
}

// peek is the next byte after the spaces, 0 at the end.
func (d *decoder) peek() byte {
	d.skipSpace()
	if d.pos >= len(d.data) {
		return 0
	}
	return d.data[d.pos]
}

// accept consumes c when it is next.
func (d *decoder) accept(c byte) bool {
	if d.err == nil && d.peek() == c {
		d.pos++
		return true
	}
	return false
}

func (d *decoder) expect(c byte) {
	if d.err != nil {
		return
	}
	if !d.accept(c) {
		d.fail("want %q", c)
	}
}

// null consumes a null and says so.
func (d *decoder) null() bool {
	if d.err != nil || d.peek() != 'n' {
		return false
	}
	if d.pos+4 > len(d.data) || string(d.data[d.pos:d.pos+4]) != "null" {
		d.fail("bad literal")
		return true
	}
	d.pos += 4
	return true
}

// object calls field for each key of the object next, which reads the value
// and says whether it knew the key; a key it does not know is skipped.
func (d *decoder) object(field func(key []byte) bool) {
	if d.err != nil || d.null() {
		return
	}
	d.expect('{')
	if d.accept('}') {
		return
	}
	for d.err == nil {
		key := d.rawString()
		d.expect(':')
		if d.err == nil && !field(key) {
			d.skip()
		}
		if d.accept(',') {
			continue
		}
		d.expect('}')
		return
	}
}

// array calls element for each element of the array next, with its index.
func (d *decoder) array(element func(i int)) {
	if d.err != nil || d.null() {
		return
	}
	d.expect('[')
	if d.accept(']') {
		return
	}
	for i := 0; d.err == nil; i++ {
		element(i)
		if d.accept(',') {
			continue
		}
		d.expect(']')
		return
	}
}

// skip reads over a value of any kind.
func (d *decoder) skip() {
	switch c := d.peek(); {
	case d.err != nil:
	case c == '{':
		d.object(func([]byte) bool { return false })
	case c == '[':
		d.array(func(int) { d.skip() })
	case c == '"':
		d.rawString()
	case c == 't' || c == 'f' || c == 'n':
		d.literal()
	default:
		d.number()
	}
}

func (d *decoder) literal() {
	for _, word := range []string{"true", "false", "null"} {
		if d.pos+len(word) <= len(d.data) && string(d.data[d.pos:d.pos+len(word)]) == word {
			d.pos += len(word)
			return
		}
	}
	d.fail("bad literal")
}

// number is the bytes of the number next.
func (d *decoder) number() []byte {
	d.skipSpace()
	start := d.pos
	for d.pos < len(d.data) {
		c := d.data[d.pos]
		if c >= '0' && c <= '9' || c == '-' || c == '+' || c == '.' || c == 'e' || c == 'E' {
			d.pos++
			continue
		}
		break
	}
	if start == d.pos {
		d.fail("want a value")
	}
	return d.data[start:d.pos]
}

func (d *decoder) int(into *int) {
	if d.err != nil || d.null() {
		return
	}
	n, err := strconv.ParseInt(string(d.number()), 10, 64)
	if err != nil && d.err == nil {
		d.fail("want an integer")
		return
	}
	*into = int(n)
}

// float32s fills into with the numbers of a JSON array, the missing ones left 0.
func (d *decoder) float32s(into []float32) {
	d.array(func(i int) {
		var f float64
		d.float(&f)
		if i < len(into) {
			into[i] = float32(f)
		}
	})
}

func (d *decoder) float(into *float64) {
	if d.err != nil || d.null() {
		return
	}
	f, err := strconv.ParseFloat(string(d.number()), 64)
	if err != nil || math.IsInf(f, 0) {
		d.fail("want a number")
		return
	}
	*into = f
}

func (d *decoder) bool(into *bool) {
	if d.err != nil || d.null() {
		return
	}
	switch {
	case d.pos+4 <= len(d.data) && string(d.data[d.pos:d.pos+4]) == "true":
		*into = true
		d.pos += 4
	case d.pos+5 <= len(d.data) && string(d.data[d.pos:d.pos+5]) == "false":
		*into = false
		d.pos += 5
	default:
		d.fail("want true or false")
	}
}

func (d *decoder) string(into *string) {
	if d.err != nil || d.null() {
		return
	}
	*into = string(d.rawString())
}

// rawString is the bytes of the string next, unescaped. A string without
// escape is a view of the data: copy it to keep it.
func (d *decoder) rawString() []byte {
	d.expect('"')
	if d.err != nil {
		return nil
	}
	start := d.pos
	for d.pos < len(d.data) && d.data[d.pos] != '"' && d.data[d.pos] != '\\' {
		d.pos++
	}
	if d.pos < len(d.data) && d.data[d.pos] == '"' {
		out := d.data[start:d.pos]
		d.pos++
		return out
	}
	return d.escapedString(start)
}

// escapedString reads on a string with escapes, from its start.
func (d *decoder) escapedString(start int) []byte {
	out := append([]byte(nil), d.data[start:d.pos]...)
	for d.pos < len(d.data) {
		c := d.data[d.pos]
		d.pos++
		switch {
		case c == '"':
			return out
		case c != '\\':
			out = append(out, c)
		default:
			out = d.escape(out)
		}
	}
	d.fail("unterminated string")
	return nil
}

func (d *decoder) escape(out []byte) []byte {
	if d.pos >= len(d.data) {
		d.fail("unterminated string")
		return out
	}
	c := d.data[d.pos]
	d.pos++
	switch c {
	case '"', '\\', '/':
		return append(out, c)
	case 'b':
		return append(out, '\b')
	case 'f':
		return append(out, '\f')
	case 'n':
		return append(out, '\n')
	case 'r':
		return append(out, '\r')
	case 't':
		return append(out, '\t')
	case 'u':
		r := d.hex4()
		if utf16.IsSurrogate(r) && d.pos+1 < len(d.data) && d.data[d.pos] == '\\' && d.data[d.pos+1] == 'u' {
			d.pos += 2
			r = utf16.DecodeRune(r, d.hex4())
		}
		return utf8.AppendRune(out, r)
	}
	d.fail("bad escape")
	return out
}

func (d *decoder) hex4() rune {
	if d.pos+4 > len(d.data) {
		d.fail("bad escape")
		return utf8.RuneError
	}
	n, err := strconv.ParseUint(string(d.data[d.pos:d.pos+4]), 16, 32)
	if err != nil {
		d.fail("bad escape")
		return utf8.RuneError
	}
	d.pos += 4
	return rune(n)
}

// ints reads an array of numbers into into, the extra ones skipped.
func (d *decoder) ints(into []int) {
	d.array(func(i int) {
		if i < len(into) {
			d.int(&into[i])
			return
		}
		d.skip()
	})
}

func (d *decoder) state(s *State) {
	d.object(func(key []byte) bool {
		switch string(key) {
		case "sides":
			d.array(func(i int) {
				if i < len(s.Sides) {
					d.side(&s.Sides[i])
					return
				}
				d.skip()
			})
		case "faces":
			d.array(func(i int) {
				if i < len(s.Faces) {
					d.face(&s.Faces[i])
					return
				}
				d.skip()
			})
		case "seconds":
			d.int(&s.Seconds)
		case "round":
			d.int(&s.Round)
		case "wins":
			d.array(func(i int) {
				if i < len(s.Wins) {
					d.wins(&s.Wins[i])
					return
				}
				d.skip()
			})
		case "winsNeeded":
			d.winsNeeded(&s.WinsNeeded)
		case "mode":
			d.string(&s.Mode)
		case "elapsedTicks":
			d.int(&s.ElapsedTicks)
		case "roundTicks":
			d.int(&s.RoundTicks)
		case "fadeOutTicks":
			d.int(&s.FadeOutTicks)
		case "matchNo":
			d.int(&s.MatchNo)
		case "scores":
			d.float32s(s.Scores[:])
		case "aiLevels":
			d.float32s(s.AILevels[:])
		case "winCounts":
			d.ints(s.WinCounts[:])
		case "draws":
			d.int(&s.Draws)
		case "maxDraws":
			d.ints(s.MaxDraws[:])
		case "persistRounds":
			d.bool(&s.PersistRounds)
		case "combos":
			d.array(func(i int) {
				if i < len(s.Combos) {
					d.combo(&s.Combos[i])
					return
				}
				d.skip()
			})
		case "calls":
			d.array(func(i int) {
				if i < len(s.Calls) {
					d.shown(&s.Calls[i])
					return
				}
				d.skip()
			})
		case "messages":
			d.array(func(i int) {
				if i < len(s.Messages) {
					d.messages(&s.Messages[i])
					return
				}
				d.skip()
			})
		case "winner":
			d.int(&s.Winner)
		case "winnerNames":
			d.names(&s.WinnerNames)
		case "loserNames":
			d.names(&s.LoserNames)
		case "barsHidden":
			d.bool(&s.BarsHidden)
		case "hidden":
			d.parts(&s.Hidden)
		case "roundWin":
			d.win(&s.RoundWin)
		default:
			return false
		}
		return true
	})
}

func (d *decoder) parts(into *Parts) {
	var parts int
	d.int(&parts)
	*into = Parts(parts)
}

func (d *decoder) names(into *[]string) {
	d.array(func(int) {
		var name string
		d.string(&name)
		*into = append(*into, name)
	})
}

func (d *decoder) winsNeeded(into *[2]int) {
	d.ints(into[:])
}

func (d *decoder) side(s *Side) {
	d.object(func(key []byte) bool {
		switch string(key) {
		case "team":
			d.team(&s.Team)
		case "fighters":
			d.array(func(i int) {
				if i < len(s.Fighters) {
					d.fighter(&s.Fighters[i])
					return
				}
				d.skip()
			})
		case "sharedPower":
			d.bool(&s.SharedPower)
		case "members":
			d.array(func(i int) {
				if i < len(s.Members) {
					d.member(&s.Members[i])
					return
				}
				d.skip()
			})
		case "out":
			d.int(&s.Out)
		default:
			return false
		}
		return true
	})
}

// team reads {"mode":"simul","size":2}; an absent mode is single.
func (d *decoder) team(t *Team) {
	d.object(func(key []byte) bool {
		switch string(key) {
		case "mode":
			var name string
			d.string(&name)
			mode, ok := teamModes[name]
			if !ok && d.err == nil {
				d.fail("unknown team mode %q, want single, simul, turns or tag", name)
			}
			t.Mode = mode
		case "size":
			d.int(&t.Size)
		default:
			return false
		}
		return true
	})
}

func (d *decoder) fighter(f *Fighter) {
	d.object(func(key []byte) bool {
		switch string(key) {
		case "name":
			d.string(&f.Name)
		case "life":
			d.int(&f.Life)
		case "lifeMax":
			d.int(&f.LifeMax)
		case "power":
			d.object(func(key []byte) bool {
				switch string(key) {
				case "value":
					d.float(&f.Power.Value)
				case "max":
					d.float(&f.Power.Max)
				default:
					return false
				}
				return true
			})
		case "sheet":
			d.int(&f.Sheet)
		case "guard":
			d.gauge(&f.Guard)
		case "stun":
			d.gauge(&f.Stun)
		case "redLife":
			d.int(&f.RedLife)
		case "redLifeOn":
			d.bool(&f.RedLifeOn)
		case "hit":
			var h int
			d.int(&h)
			f.Hit = HitState(h)
		case "hidden":
			d.parts(&f.Hidden)
		default:
			return false
		}
		return true
	})
}

func (d *decoder) gauge(g *Gauge) {
	d.object(func(key []byte) bool {
		switch string(key) {
		case "on":
			d.bool(&g.On)
		case "points":
			d.int(&g.Points)
		case "max":
			d.int(&g.Max)
		default:
			return false
		}
		return true
	})
}

func (d *decoder) member(m *Member) {
	d.object(func(key []byte) bool {
		switch string(key) {
		case "name":
			d.string(&m.Name)
		case "sheet":
			d.int(&m.Sheet)
		default:
			return false
		}
		return true
	})
}

func (d *decoder) face(f *Face) {
	d.object(func(key []byte) bool {
		switch string(key) {
		case "size":
			d.ints(f.Size[:])
		case "axis":
			d.ints(f.Axis[:])
		case "scl":
			d.float(&f.Scl)
		default:
			return false
		}
		return true
	})
}

func (d *decoder) wins(into *[]Win) {
	d.array(func(int) {
		var w Win
		d.win(&w)
		*into = append(*into, w)
	})
}

func (d *decoder) win(w *Win) {
	d.object(func(key []byte) bool {
		switch string(key) {
		case "type":
			var t int
			d.int(&t)
			w.Type = WinType(t)
		case "perfect":
			d.bool(&w.Perfect)
		case "clutch":
			d.bool(&w.Clutch)
		default:
			return false
		}
		return true
	})
}

func (d *decoder) combo(c *Combo) {
	d.object(func(key []byte) bool {
		switch string(key) {
		case "shown":
			d.bool(&c.Shown)
		case "hits":
			d.int(&c.Hits)
		case "damage":
			d.int(&c.Damage)
		case "x":
			d.float(&c.X)
		case "percent":
			d.float(&c.Percent)
		case "changed":
			d.int(&c.Changed)
		default:
			return false
		}
		return true
	})
}

func (d *decoder) shown(s *Shown) {
	d.object(func(key []byte) bool {
		switch string(key) {
		case "call":
			var c int
			d.int(&c)
			s.Call = Call(c)
		case "elapsed":
			d.int(&s.Elapsed)
		default:
			return false
		}
		return true
	})
}

func (d *decoder) messages(into *[]Message) {
	d.array(func(int) {
		var m Message
		d.message(&m)
		*into = append(*into, m)
	})
}

func (d *decoder) message(m *Message) {
	d.object(func(key []byte) bool {
		switch string(key) {
		case "start":
			d.int(&m.Start)
		case "text":
			d.string(&m.Text)
		case "hasSprite":
			d.bool(&m.HasSprite)
		case "sprite":
			d.ints(m.Sprite[:])
		case "hasAnim":
			d.bool(&m.HasAnim)
		case "anim":
			d.int(&m.Anim)
		case "notTop":
			d.bool(&m.NotTop)
		case "time":
			d.int(&m.Time)
		case "timeMul":
			d.float(&m.TimeMul)
		case "hasFontNo":
			d.bool(&m.HasFontNo)
		case "fontNo":
			d.int(&m.FontNo)
		case "hasFontBank":
			d.bool(&m.HasFontBank)
		case "fontBank":
			d.int(&m.FontBank)
		case "hasFontAlign":
			d.bool(&m.HasFontAlign)
		case "fontAlign":
			d.int(&m.FontAlign)
		case "hasColor":
			d.bool(&m.HasColor)
		case "color":
			d.ints(m.Color[:])
		case "refresh":
			var r int
			d.int(&r)
			m.Refresh = Refresh(r)
		default:
			return false
		}
		return true
	})
}
