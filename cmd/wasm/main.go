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
// resolveSprites is another: it returns an array with one
// { pixels, width, height, error } object per request.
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
//	loadSpriteSheet(sffBytes)         the sprites of an .sff sheet (size, axis, palette), as sff's OpenKakutouSff.load
//	resolveSprites(sffBytes, requests, overrideBytes)
//	                                  the RGBA pixels of [group, image] sprites, as sff's OpenKakutouSff.resolveSprites
//
// It adds no behavior: all of it lives in the root package, tested apart
// from this file. smoke.mjs checks this file by loading the built module
// the way a JS consumer does.
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image/color"
	"syscall/js"

	"github.com/openkakutou/character/air"
	"github.com/openkakutou/lifebar"
	"github.com/openkakutou/sff"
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

		"loadSpriteSheet": export("loadSpriteSheet", 1, []string{"spriteGroups"}, loadSpriteSheet),
		"resolveSprites":  js.FuncOf(resolveSprites),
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

// loadSpriteSheet lists the sprites of an .sff sheet through sff.Load:
// metadata only, as JSON of []sff.SpriteGroup, the same JSON as sff's own
// WASM load.
func loadSpriteSheet(args []js.Value) (map[string]any, error) {
	sffBytes, err := bytesArg(args, 0, "sffBytes")
	if err != nil {
		return nil, err
	}
	groups, err := sff.Load(bytes.NewReader(sffBytes))
	if err != nil {
		return nil, err
	}
	if groups == nil {
		groups = []sff.SpriteGroup{}
	}
	groupsJSON, err := field(groups)
	if err != nil {
		return nil, err
	}
	return map[string]any{"spriteGroups": groupsJSON}, nil
}

// resolveSprites decodes each [group, image] request of requests through
// sff.ResolveSpritePixels, in order, and returns one
// { pixels, width, height, error } object per request. overrideBytes is an
// external .act palette, or undefined/null for each sprite's own palette.
// A wrong argument count, a malformed sheet or override, or a panic gives
// error entries, never an exception.
func resolveSprites(this js.Value, args []js.Value) (result any) {
	defer func() {
		// A panic escaping a js.Func would tear down the page's WASM
		// instance.
		if r := recover(); r != nil {
			result = []any{spriteResult(nil, 0, 0, fmt.Errorf("%s.resolveSprites: invalid argument: %v", globalName, r))}
		}
	}()
	if len(args) != 3 {
		return []any{spriteResult(nil, 0, 0, fmt.Errorf("%s.resolveSprites: expected 3 arguments (sffBytes, requests, overrideBytes), got %d", globalName, len(args)))}
	}
	sffBytes, err := bytesArg(args, 0, "sffBytes")
	if err != nil {
		return []any{spriteResult(nil, 0, 0, fmt.Errorf("%s.resolveSprites: %w", globalName, err))}
	}
	override, overrideErr := overridePalette(args[2])

	count := args[1].Get("length").Int()
	reader := bytes.NewReader(sffBytes)
	results := make([]any, count)
	for i := 0; i < count; i++ {
		if overrideErr != nil {
			results[i] = spriteResult(nil, 0, 0, fmt.Errorf("%s.resolveSprites: overrideBytes: %w", globalName, overrideErr))
			continue
		}
		group, image, err := spriteRequest(args[1].Index(i))
		if err != nil {
			results[i] = spriteResult(nil, 0, 0, fmt.Errorf("%s.resolveSprites: requests[%d]: %w", globalName, i, err))
			continue
		}
		pixels, width, height, err := sff.ResolveSpritePixels(reader, group, image, override)
		results[i] = spriteResult(pixels, width, height, err)
	}
	return results
}

// overridePalette decodes v as an external .act palette, or returns
// (nil, nil) for undefined or null. Any other value, an empty Uint8Array
// included, must decode: no silent fallback to the sprite's own palette.
func overridePalette(v js.Value) (*sff.Palette, error) {
	if v.IsUndefined() || v.IsNull() {
		return nil, nil
	}
	data, err := bytesArg([]js.Value{v}, 0, "overrideBytes")
	if err != nil {
		return nil, err
	}
	palette, err := sff.DecodeExternalPalette(data)
	if err != nil {
		return nil, err
	}
	return &palette, nil
}

// spriteRequest reads one [group, image] pair.
func spriteRequest(v js.Value) (group, image int, err error) {
	if length := v.Get("length").Int(); length != 2 {
		return 0, 0, fmt.Errorf("expected a [group, image] pair (length 2), got length %d", length)
	}
	return v.Index(0).Int(), v.Index(1).Int(), nil
}

// spriteResult builds one resolveSprites entry; pixels, width and height are
// nil, 0 and 0 on error.
func spriteResult(pixels []color.RGBA, width, height int, err error) map[string]any {
	if err != nil {
		return map[string]any{"pixels": nil, "width": 0, "height": 0, "error": err.Error()}
	}
	buf := make([]byte, len(pixels)*4)
	for i, p := range pixels {
		buf[i*4], buf[i*4+1], buf[i*4+2], buf[i*4+3] = p.R, p.G, p.B, p.A
	}
	array := js.Global().Get("Uint8Array").New(len(buf))
	js.CopyBytesToJS(array, buf)
	return map[string]any{"pixels": array, "width": width, "height": height, "error": nil}
}
