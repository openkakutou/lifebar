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
//	write(defBytes, documentJSON)     Write: defBytes with the changes of the document; defBytes is empty for a new file; an entry to add may carry "after", the line of the entry it follows
//	place(requestsJSON)               Screen.Place for each request
//	clips(requestsJSON)               Bar.Clips for each request
//	teamLayout(lifebarJSON, mode, n)  Lifebar.Layout; mode is single, simul, turns or tag
//	stepMeters(requestsJSON)          Meter.Step for each request
//	loadSpriteSheet(sffBytes)         the sprites of an .sff sheet (size, axis, palette), as sff's OpenKakutouSff.load
//	resolveSprites(sffBytes, requests, overrideBytes)
//	                                  the RGBA pixels of [group, image] sprites, as sff's OpenKakutouSff.resolveSprites
//	openView(defPath, files)          open a lifebar to compose: files is an object of Uint8Array by path, the .def and the files it names (sheet, fonts); returns { view, info }
//	openViewWith(defPath, files, optionsJSON)  openView under a screenpack: {"motifLocalcoord":[1280,720]}, the localcoord a lifebar with no [Info] localcoord takes
//	composeView(view, stateJSON, tick)  the draw list of a view.State at a tick, as the compact JSON of view.List.AppendJSON
//	viewGlyph(view, font, bank, codepoint)  the RGBA pixels of a glyph of a font of the lifebar, like one resolveSprites entry
//	viewFonts(view)                   the fonts the view draws: number, size, spacing, offset, banks, glyphs
//	viewCallTimes(view, call, stateJSON)  when a call (1 round, 2 fight, 3 KO, 4 double KO, 5 time over, 6 win, 7 draw) starts and how long it is drawn, -1 for no end
//	viewSample(view, font, bank, text)  where each glyph of text goes in that font, and the size of the whole
//	closeView(view)                   forget an opened view
//
// openView, composeView, viewGlyph and closeView are not stateless: a view holds
// the sprite sizes and the glyphs read once, and the life meters' state, which
// is what makes one list a frame of 2 ms or less (see
// .vibe/decisions/006-compose-the-lifebar-in-the-view-package.md). The page owns
// the handle and must close it.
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
	"io/fs"
	"path"
	"syscall/js"
	"testing/fstest"

	"github.com/openkakutou/character/air"
	"github.com/openkakutou/lifebar"
	"github.com/openkakutou/lifebar/view"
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

		"openView":      export("openView", 2, []string{"view", "info"}, openView),
		"openViewWith":  export("openViewWith", 3, []string{"view", "info"}, openViewWith),
		"composeView":   export("composeView", 3, []string{"list"}, composeView),
		"viewGlyph":     js.FuncOf(viewGlyph),
		"viewFonts":     export("viewFonts", 1, []string{"fonts"}, viewFonts),
		"viewCallTimes": export("viewCallTimes", 3, []string{"start", "length"}, viewCallTimes),
		"viewSample":    export("viewSample", 4, []string{"glyphs", "width", "height"}, viewSample),
		"closeView":     export("closeView", 1, []string{"closed"}, closeView),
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

// openedView is a view the page holds: the lifebar's composer, the list and
// the buffer its replies are built in, reused from one call to the next.
type openedView struct {
	view  *view.View
	state view.State
	list  view.List
	reply []byte
}

var (
	openedViews = map[int]*openedView{}
	nextView    = 1
)

// viewInfo is what openView tells the page about the lifebar it opened: the
// sheet its sprite ops are in (a path among the files it gave), whether the
// lifebar draws its own round calls, and the files that could not be loaded.
type viewInfo struct {
	Sheet string `json:"sheet"`
	Calls bool   `json:"calls"`
	// MugenVersion and IkemenVersion are [Info]'s as written; FinishCallDelay the
	// ticks to add to the start of the KO, double KO and time over calls.
	MugenVersion    string            `json:"mugenVersion"`
	IkemenVersion   string            `json:"ikemenVersion"`
	FinishCallDelay int               `json:"finishCallDelay"`
	Problems        []viewFileProblem `json:"problems"`
}

type viewFileProblem struct {
	Key            string `json:"key"`
	Name           string `json:"name"`
	Error          string `json:"error"`
	RefusesLifebar bool   `json:"refusesLifebar"`
}

// openFiles is the files object of the page, bytes by path, as a file system.
func openFiles(files js.Value) (fs.FS, error) {
	fsys := fstest.MapFS{}
	keys := js.Global().Get("Object").Call("keys", files)
	for i := range keys.Length() {
		name := keys.Index(i).String()
		data, err := bytesArg([]js.Value{files.Get(name)}, 0, name)
		if err != nil {
			return nil, err
		}
		clean := path.Clean(name)
		if !fs.ValidPath(clean) {
			return nil, fmt.Errorf("files: %q is not a path inside the lifebar's folder", name)
		}
		fsys[clean] = &fstest.MapFile{Data: data}
	}
	return fsys, nil
}

func openView(args []js.Value) (map[string]any, error) {
	return openViewWith(append(args[:2:2], js.ValueOf("{}")))
}

// viewOptions is the host's word on the lifebar's surroundings: the screenpack's localcoord.
type viewOptions struct {
	MotifLocalcoord [2]int `json:"motifLocalcoord"`
}

// openViewWith is openView with a third argument, the JSON of viewOptions.
func openViewWith(args []js.Value) (map[string]any, error) {
	var options viewOptions
	if err := decode(args, 2, "optionsJSON", &options); err != nil {
		return nil, err
	}
	fsys, err := openFiles(args[1])
	if err != nil {
		return nil, err
	}
	opened, problems, err := view.OpenWith(fsys, path.Clean(args[0].String()), lifebar.Options{MotifLocalcoord: options.MotifLocalcoord})
	if err != nil {
		return nil, err
	}
	info := viewInfo{Sheet: opened.SheetPath(), Calls: opened.HasCalls(), Problems: []viewFileProblem{}}
	info.MugenVersion, info.IkemenVersion = opened.Versions()
	info.FinishCallDelay = opened.FinishCallDelay()
	for _, p := range problems {
		info.Problems = append(info.Problems, viewFileProblem{Key: p.Key, Name: p.Name, Error: p.Err.Error(), RefusesLifebar: p.RefusesLifebar})
	}
	infoJSON, err := field(info)
	if err != nil {
		return nil, err
	}
	handle := nextView
	nextView++
	openedViews[handle] = &openedView{view: opened}
	return map[string]any{"view": handle, "info": infoJSON}, nil
}

func viewOf(arg js.Value) (*openedView, error) {
	handle := arg.Int()
	opened, ok := openedViews[handle]
	if !ok {
		return nil, fmt.Errorf("no open view %d (closed, or never opened)", handle)
	}
	return opened, nil
}

// composeView draws the state of stateJSON at a tick into the view's list and
// answers its compact JSON. The state is read afresh each call: what the
// JSON leaves out is zero.
func composeView(args []js.Value) (map[string]any, error) {
	opened, err := viewOf(args[0])
	if err != nil {
		return nil, err
	}
	if err := view.DecodeState([]byte(args[1].String()), &opened.state); err != nil {
		return nil, fmt.Errorf("stateJSON: %w", err)
	}
	opened.view.Draw(&opened.list, &opened.state, args[2].Int())
	opened.reply = opened.list.AppendJSON(opened.reply[:0])
	return map[string]any{"list": string(opened.reply)}, nil
}

// viewGlyph answers the pixels of one glyph as resolveSprites answers a
// sprite: { pixels, width, height, error }.
func viewGlyph(this js.Value, args []js.Value) (result any) {
	defer func() {
		if r := recover(); r != nil {
			result = spriteResult(nil, 0, 0, fmt.Errorf("%s.viewGlyph: invalid argument: %v", globalName, r))
		}
	}()
	if len(args) != 4 {
		return spriteResult(nil, 0, 0, fmt.Errorf("%s.viewGlyph: expected 4 arguments (view, font, bank, codepoint), got %d", globalName, len(args)))
	}
	opened, err := viewOf(args[0])
	if err != nil {
		return spriteResult(nil, 0, 0, fmt.Errorf("%s.viewGlyph: %w", globalName, err))
	}
	font, bank, codepoint := args[1].Int(), args[2].Int(), rune(args[3].Int())
	pixels, width, height, ok := opened.view.GlyphPixels(font, bank, codepoint)
	if !ok {
		return spriteResult(nil, 0, 0, fmt.Errorf("%s.viewGlyph: font %d has no glyph %q in bank %d", globalName, font, codepoint, bank))
	}
	return spriteResult(pixels, width, height, nil)
}

// viewFonts lists the fonts the view draws (view.FontInfo).
func viewFonts(args []js.Value) (map[string]any, error) {
	opened, err := viewOf(args[0])
	if err != nil {
		return nil, err
	}
	data, err := json.Marshal(opened.view.Fonts())
	if err != nil {
		return nil, err
	}
	return map[string]any{"fonts": string(data)}, nil
}

// viewSample lays text out in a font of the view as the lifebar prints it:
// the glyphs as [codepoint, x, y] (JSON), and the width and height of the whole.
func viewSample(args []js.Value) (map[string]any, error) {
	opened, err := viewOf(args[0])
	if err != nil {
		return nil, err
	}
	font, bank := args[1].Int(), args[2].Int()
	glyphs, width, height, ok := opened.view.FontSample(font, bank, args[3].String())
	if !ok {
		return nil, fmt.Errorf("font %d is not drawn by this view", font)
	}
	data, err := json.Marshal(glyphs)
	if err != nil {
		return nil, err
	}
	return map[string]any{"glyphs": string(data), "width": width, "height": height}, nil
}

// viewCallTimes answers when a call (the library's call number) shows and ends,
// for the state of stateJSON: the ticks it waits and the ticks it is drawn, -1
// when it never ends by itself (view.View.CallTimes).
func viewCallTimes(args []js.Value) (map[string]any, error) {
	opened, err := viewOf(args[0])
	if err != nil {
		return nil, err
	}
	var st view.State
	if err := view.DecodeState([]byte(args[2].String()), &st); err != nil {
		return nil, fmt.Errorf("stateJSON: %w", err)
	}
	start, length := opened.view.CallTimes(view.Call(args[1].Int()), &st)
	return map[string]any{"start": start, "length": length}, nil
}

func closeView(args []js.Value) (map[string]any, error) {
	if _, err := viewOf(args[0]); err != nil {
		return nil, err
	}
	delete(openedViews, args[0].Int())
	return map[string]any{"closed": true}, nil
}
