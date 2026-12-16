//go:build js && wasm

// Command wasm is the WASM entrypoint for the lifebar library: thin
// syscall/js glue exposing the root package to a browser (or any JS host)
// as the global OpenKakutouLifebar, so a web app can read a fight.def, place
// its elements and step the life meter without a Go toolchain of its own.
//
// Every function is stateless (see
// .vibe/decisions/004-stateless-wasm-glue-with-meter-state-as-json.md) and
// returns an object { <name>: JSON string | null, error: string | null }
// with exactly one non-null field; load returns { lifebar, warnings, error }.
// write is the exception: its def is a Uint8Array, not a JSON string.
// A wrong argument count, malformed JSON or a panic sets error, never
// throws. JSON field names are the json tags of the root package's types.
//
//	load(defBytes)                    parse a fight.def (Uint8Array)
//	document(defBytes)                ReadDocument: the sections and key lines of a fight.def
//	write(defBytes, documentJSON)     Write: defBytes with the changes of the document; defBytes is empty for a new file
//	place(requestsJSON)               Screen.Place for each request
//	clips(requestsJSON)               Bar.Clips for each request
//	teamLayout(lifebarJSON, mode, n)  Lifebar.Layout; mode is single, simul, turns or tag
//	stepMeters(requestsJSON)          Meter.Step for each request
//
// It adds no behavior: all of it lives in the root package, tested apart
// from this file. smoke.mjs checks this file by loading the built module
// the way a JS consumer does.
package main

import (
	"encoding/json"
	"fmt"
	"syscall/js"

	"github.com/openkakutou/character/air"
	"github.com/openkakutou/lifebar"
)

const globalName = "OpenKakutouLifebar"

var teamModes = map[string]lifebar.TeamMode{
	"single": lifebar.Single,
	"simul":  lifebar.Simul,
	"turns":  lifebar.Turns,
	"tag":    lifebar.Tag,
}

func main() {
	js.Global().Set(globalName, js.ValueOf(map[string]any{
		"load":       export("load", 1, []string{"lifebar", "warnings"}, load),
		"document":   export("document", 1, []string{"document"}, document),
		"write":      export("write", 2, []string{"def"}, write),
		"place":      export("place", 1, []string{"placements"}, place),
		"clips":      export("clips", 1, []string{"clips"}, clips),
		"teamLayout": export("teamLayout", 3, []string{"layout"}, teamLayout),
		"stepMeters": export("stepMeters", 1, []string{"meters"}, stepMeters),
	}))

	// Registered js.Func callbacks do not keep the Go runtime alive.
	select {}
}

// export wraps body as a JS function taking argc arguments. On a wrong
// argument count, an error or a panic it returns the fields as null and
// the error message, so the page never sees an exception.
func export(name string, argc int, fields []string, body func(args []js.Value) (map[string]any, error)) js.Func {
	return js.FuncOf(func(this js.Value, args []js.Value) (result any) {
		fail := func(err error) any {
			out := map[string]any{"error": fmt.Sprintf("%s.%s: %v", globalName, name, err)}
			for _, f := range fields {
				out[f] = nil
			}
			return out
		}
		defer func() {
			// A panic escaping a js.Func would tear down the page's WASM
			// instance.
			if r := recover(); r != nil {
				result = fail(fmt.Errorf("invalid argument: %v", r))
			}
		}()
		if len(args) != argc {
			return fail(fmt.Errorf("expected %d arguments, got %d", argc, len(args)))
		}
		out, err := body(args)
		if err != nil {
			return fail(err)
		}
		out["error"] = nil
		return out
	})
}

// field encodes v as the JSON string of one result field.
func field(v any) (string, error) {
	data, err := json.Marshal(v)
	if err != nil {
		return "", fmt.Errorf("encoding result: %w", err)
	}
	return string(data), nil
}

// decode reads the JSON string argument i into v.
func decode(args []js.Value, i int, name string, v any) error {
	if err := json.Unmarshal([]byte(args[i].String()), v); err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	return nil
}

// bytesArg copies the Uint8Array argument i.
func bytesArg(args []js.Value, i int, name string) ([]byte, error) {
	size := args[i].Get("length").Int()
	data := make([]byte, size)
	if copied := js.CopyBytesToGo(data, args[i]); copied != size {
		return nil, fmt.Errorf("%s: copied %d of %d bytes", name, copied, size)
	}
	return data, nil
}

func load(args []js.Value) (map[string]any, error) {
	def, err := bytesArg(args, 0, "defBytes")
	if err != nil {
		return nil, err
	}
	lb, warnings := lifebar.Parse(string(def))
	if warnings == nil {
		warnings = []lifebar.Warning{}
	}
	lifebarJSON, err := field(lb)
	if err != nil {
		// Parse keeps huge values as Ikemen GO does (1e39 is +Inf), which
		// JSON cannot carry.
		return nil, fmt.Errorf("the file holds a number JavaScript's JSON cannot carry (infinite or not a number): %w", err)
	}
	warningsJSON, err := field(warnings)
	if err != nil {
		return nil, err
	}
	return map[string]any{"lifebar": lifebarJSON, "warnings": warningsJSON}, nil
}

func document(args []js.Value) (map[string]any, error) {
	def, err := bytesArg(args, 0, "defBytes")
	if err != nil {
		return nil, err
	}
	documentJSON, err := field(lifebar.ReadDocument(string(def)))
	if err != nil {
		return nil, err
	}
	return map[string]any{"document": documentJSON}, nil
}

// write returns def as a Uint8Array, since the caller's next step is saving
// it as a file.
func write(args []js.Value) (map[string]any, error) {
	original, err := bytesArg(args, 0, "defBytes")
	if err != nil {
		return nil, err
	}
	var doc lifebar.Document
	if err := decode(args, 1, "documentJSON", &doc); err != nil {
		return nil, err
	}
	written, err := lifebar.Write(original, doc)
	if err != nil {
		return nil, err
	}
	def := js.Global().Get("Uint8Array").New(len(written))
	js.CopyBytesToJS(def, written)
	return map[string]any{"def": def}, nil
}

// screenRequest is what the glue needs to rebuild a Screen: the lifebar's
// localcoord and doubleres, with the game and view sizes.
type screenRequest struct {
	Localcoord [2]int `json:"localcoord"`
	DoubleRes  bool   `json:"doubleRes"`
	Game       [2]int `json:"game"`
	Pixels     [2]int `json:"pixels"`
}

func (r screenRequest) screen() lifebar.Screen {
	lb := lifebar.Lifebar{Localcoord: r.Localcoord, DoubleRes: r.DoubleRes}
	return lb.Screen(r.Game, r.Pixels)
}

type placeRequest struct {
	screenRequest
	Element lifebar.Element   `json:"element"`
	Frame   air.Frame         `json:"frame"`
	Sprite  lifebar.SpriteBox `json:"sprite"`
	Pos     [2]int            `json:"pos"`
}

func place(args []js.Value) (map[string]any, error) {
	var requests []placeRequest
	if err := decode(args, 0, "requestsJSON", &requests); err != nil {
		return nil, err
	}
	placements := make([]lifebar.Placement, len(requests))
	for i, r := range requests {
		placements[i] = r.screen().Place(r.Element, r.Frame, r.Sprite, r.Pos)
	}
	placementsJSON, err := field(placements)
	if err != nil {
		return nil, err
	}
	return map[string]any{"placements": placementsJSON}, nil
}

type clipsRequest struct {
	screenRequest
	Bar lifebar.Bar `json:"bar"`
	Top float32     `json:"top"`
	Mid float32     `json:"mid"`
}

type clipsResult struct {
	Front lifebar.Rect `json:"front"`
	Trail lifebar.Rect `json:"trail"`
}

func clips(args []js.Value) (map[string]any, error) {
	var requests []clipsRequest
	if err := decode(args, 0, "requestsJSON", &requests); err != nil {
		return nil, err
	}
	results := make([]clipsResult, len(requests))
	for i, r := range requests {
		results[i].Front, results[i].Trail = r.Bar.Clips(r.screen(), r.Top, r.Mid)
	}
	clipsJSON, err := field(results)
	if err != nil {
		return nil, err
	}
	return map[string]any{"clips": clipsJSON}, nil
}

func teamLayout(args []js.Value) (map[string]any, error) {
	var lb lifebar.Lifebar
	if err := decode(args, 0, "lifebarJSON", &lb); err != nil {
		return nil, err
	}
	name := args[1].String()
	mode, ok := teamModes[name]
	if !ok {
		return nil, fmt.Errorf("mode: unknown %q, want single, simul, turns or tag", name)
	}
	layoutJSON, err := field(lb.Layout(mode, args[2].Int()))
	if err != nil {
		return nil, err
	}
	return map[string]any{"layout": layoutJSON}, nil
}

// stepRequest is one meter step. A null Meter starts a new round.
type stepRequest struct {
	Meter *lifebar.Meter     `json:"meter"`
	Life  lifebar.PlayerLife `json:"life"`
	Tick  lifebar.LifeTick   `json:"tick"`
}

func stepMeters(args []js.Value) (map[string]any, error) {
	var requests []stepRequest
	if err := decode(args, 0, "requestsJSON", &requests); err != nil {
		return nil, err
	}
	meters := make([]lifebar.Meter, len(requests))
	for i, r := range requests {
		meters[i] = lifebar.NewMeter()
		if r.Meter != nil {
			meters[i] = *r.Meter
		}
		meters[i].Step(r.Life, r.Tick)
	}
	metersJSON, err := field(meters)
	if err != nil {
		return nil, err
	}
	return map[string]any{"meters": metersJSON}, nil
}
