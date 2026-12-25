#!/usr/bin/env node
// smoke.mjs is a Node.js verification harness for the WASM entrypoint built
// from this directory (see main.go): it loads the module the way a browser
// consumer would, calls the exposed global functions and reads back the
// results, without a browser. It is not part of `go test`, since syscall/js
// glue cannot run under the plain Go toolchain, and it gates the release:
// it exits non-zero when any assertion fails. The expected values are the
// ones the Go suite pins (layout_test.go, meter_test.go).
//
// Usage: node cmd/wasm/smoke.mjs [path/to/lifebar.wasm]
// (defaults to ./lifebar.wasm, relative to the repo root)

import { execSync } from "node:child_process";
import { readFileSync } from "node:fs";
import path from "node:path";
import { fileURLToPath } from "node:url";

const repoRoot = path.resolve(path.dirname(fileURLToPath(import.meta.url)), "..", "..");
const wasmPath = path.resolve(process.argv[2] || path.join(repoRoot, "lifebar.wasm"));

const goroot = execSync("go env GOROOT").toString().trim();
await import(`file://${path.join(goroot, "lib", "wasm", "wasm_exec.js")}`);

const go = new globalThis.Go();
const { instance } = await WebAssembly.instantiate(readFileSync(wasmPath), go.importObject);
go.run(instance); // does not return: keeps the Go runtime (and its registered functions) alive

const lifebarApi = globalThis.OpenKakutouLifebar;

function assert(condition, message) {
	if (!condition) {
		console.error(`FAIL: ${message}`);
		process.exitCode = 1;
	} else {
		console.log(`ok - ${message}`);
	}
}

function assertEqual(actual, expected, message) {
	const matches = JSON.stringify(actual) === JSON.stringify(expected);
	if (!matches) {
		console.error(`FAIL: ${message}: got ${JSON.stringify(actual)}, want ${JSON.stringify(expected)}`);
		process.exitCode = 1;
	} else {
		console.log(`ok - ${message}`);
	}
}

function assertError(result, field, message) {
	assert(result[field] === null, `${message}: ${field} is null`);
	assert(typeof result.error === "string" && result.error.length > 0, `${message}: error is a non-empty string (got: ${result.error})`);
}

const defBytes = new Uint8Array(readFileSync(path.join(repoRoot, "testdata", "ikemen-default-fight.def")));

// --- load ---
const loaded = lifebarApi.load(defBytes);
assert(loaded.error === null, `load: nominal reports no error (got: ${loaded.error})`);
const lifebar = JSON.parse(loaded.lifebar);
assertEqual(lifebar.localcoord, [1280, 720], "load: the default fight.def is 1280x720");
assert(Array.isArray(JSON.parse(loaded.warnings)), "load: warnings is a JSON array");

// One section Ikemen GO's loader skips yields one warning (parse_test.go
// TestParse_WarnsOnlyOnSectionsIkemenIgnores: [Foo] on line 3).
const warned = lifebarApi.load(new TextEncoder().encode("[Info]\n\n[Foo]\n"));
assert(warned.error === null, `load: a skipped section reports no error (got: ${warned.error})`);
assertEqual(JSON.parse(warned.warnings), [{ section: "Foo", line: 3, reason: "" }], "load: the skipped section is one warning");

// A number JSON cannot carry (1e39 overflows to +Inf) is reported, not thrown.
const infinite = lifebarApi.load(new TextEncoder().encode("[Lifebar]\nmid.mult = 1e39\n"));
assertError(infinite, "lifebar", "load: infinite number");
assert(infinite.warnings === null, "load: infinite number: warnings is null");
assert(/infinite or not a number/.test(infinite.error), `load: infinite number: error says so (got: ${infinite.error})`);
assert(lifebarApi.load(defBytes).error === null, "load: module still works after an infinite number");

assertError(lifebarApi.load(), "lifebar", "load: missing argument");
assert(lifebarApi.load().warnings === null, "load: missing argument: warnings is null");
assert(lifebarApi.load(defBytes).error === null, "load: module still works after an error");

// --- document and write: a save leaves the file as it was, an edit changes one line ---
const documented = lifebarApi.document(defBytes);
assert(documented.error === null, `document: nominal reports no error (got: ${documented.error})`);
const written = lifebarApi.write(defBytes, documented.document);
assert(written.error === null, `write: nominal reports no error (got: ${written.error})`);
assert(Buffer.from(written.def).equals(Buffer.from(defBytes)), "write: an unedited document gives the original bytes");

const edited = JSON.parse(documented.document);
const editedEntry = edited.sections[0].entries[0];
editedEntry.value = "smoke-edit";
const rewritten = lifebarApi.write(defBytes, JSON.stringify(edited));
assert(rewritten.error === null, `write: an edit reports no error (got: ${rewritten.error})`);
const originalLines = Buffer.from(defBytes).toString("latin1").split("\n");
const rewrittenLines = Buffer.from(rewritten.def).toString("latin1").split("\n");
const changedLines = originalLines.flatMap((line, i) => (line === rewrittenLines[i] ? [] : [i + 1]));
assertEqual(rewrittenLines.length, originalLines.length, "write: an edit keeps the number of lines");
assertEqual(changedLines, [editedEntry.line], "write: an edit changes only its own line");
assert(rewrittenLines[editedEntry.line - 1].includes("smoke-edit"), "write: the edited line holds the new value");

editedEntry.value = "a ; b";
assertError(lifebarApi.write(defBytes, JSON.stringify(edited)), "def", "write: a value with a semicolon");
const fresh = lifebarApi.write(new Uint8Array(0), JSON.stringify({ sections: [{ name: "Info", line: 0, entries: [{ key: "a", value: "1", line: 0 }] }] }));
assert(fresh.error === null, `write: a new document reports no error (got: ${fresh.error})`);
assertEqual(Buffer.from(fresh.def).toString("utf8"), "[Info]\na = 1\n", "write: a new document from an empty original");
assertError(lifebarApi.write(defBytes, "{"), "def", "write: malformed JSON");
assertError(lifebarApi.document(), "document", "document: missing argument");
assert(lifebarApi.write(defBytes, documented.document).error === null, "write: module still works after an error");

// --- place: layout_test.go TestPlace_UsesAxisOffsetAndFrameShift ---
const placeRequest = {
	localcoord: [640, 480],
	doubleRes: false,
	game: [320, 240],
	pixels: [320, 240],
	element: { layout: { offset: [10, 4], facing: 1, vFacing: 1, scale: [1, 1] } },
	frame: { x: 2, y: 1 },
	sprite: { axis: [3, 5], size: [20, 8] },
	pos: [100, 0],
};
const placed = lifebarApi.place(JSON.stringify([placeRequest]));
assert(placed.error === null, `place: nominal reports no error (got: ${placed.error})`);
assertEqual(JSON.parse(placed.placements), [{ x: 54.5, y: 0, w: 10, h: 4, flipX: false, flipY: false, anchorX: 56, anchorY: 2.5 }], "place: placement");
assertError(lifebarApi.place("not json"), "placements", "place: malformed JSON");
assertError(lifebarApi.place(), "placements", "place: missing argument");

// --- clips: layout_test.go TestClips_AscendingTrailStartsAfterFront ---
const clipsRequest = {
	localcoord: [320, 240],
	doubleRes: false,
	game: [320, 240],
	pixels: [320, 240],
	bar: { rangeX: [0, 99] },
	top: 0.5,
	mid: 0.8,
};
const clipped = lifebarApi.clips(JSON.stringify([clipsRequest]));
assert(clipped.error === null, `clips: nominal reports no error (got: ${clipped.error})`);
assertEqual(
	JSON.parse(clipped.clips),
	[{ front: { x: 0, y: 0, w: 50, h: 240 }, trail: { x: 50, y: 0, w: 30, h: 240 } }],
	"clips: front and trail",
);
assertError(lifebarApi.clips("{"), "clips", "clips: malformed JSON");

// --- teamLayout: Lifebar.Layout picks the section for the mode and size ---
const modes = [
	["simul", 2, lifebar.simul],
	["simul", 3, lifebar.simul3P],
	["simul", 4, lifebar.simul4P],
	["turns", 2, lifebar.turns],
	["tag", 2, lifebar.tag],
	["tag", 3, lifebar.tag3P],
	["tag", 4, lifebar.tag4P],
];
for (const [mode, fighters, expected] of modes) {
	const layout = lifebarApi.teamLayout(loaded.lifebar, mode, fighters);
	assert(layout.error === null, `teamLayout: ${mode} of ${fighters} reports no error (got: ${layout.error})`);
	assertEqual(JSON.parse(layout.layout), expected, `teamLayout: ${mode} of ${fighters} is the lifebar's own section`);
}
const single = lifebarApi.teamLayout(loaded.lifebar, "single", 2);
assertEqual(JSON.parse(single.layout).life, lifebar.life, "teamLayout: single is the base layout");
assertError(lifebarApi.teamLayout(loaded.lifebar, "arcade", 2), "layout", "teamLayout: unknown mode");
assertError(lifebarApi.teamLayout("{", "single", 2), "layout", "teamLayout: malformed JSON");
assertError(lifebarApi.teamLayout(loaded.lifebar), "layout", "teamLayout: missing arguments");
// A string for the fighter count makes syscall/js panic: the glue recovers it.
const wrongType = lifebarApi.teamLayout(loaded.lifebar, "single", "x");
assertError(wrongType, "layout", "teamLayout: wrong argument type");
assert(
	/^OpenKakutouLifebar\.teamLayout: invalid argument: /.test(wrongType.error),
	`teamLayout: wrong argument type: error names the function and the invalid argument (got: ${wrongType.error})`,
);
assert(lifebarApi.load(defBytes).error === null, "teamLayout: module still works after a recovered panic");

// --- stepMeters: the first tick starts from the tick's life; a hit pulls
// top to the middle of the gap and mid to the life (zero PlayerLife steps by 1) ---
const first = lifebarApi.stepMeters(JSON.stringify([{ meter: null, life: {}, tick: { life: 1 } }]));
assert(first.error === null, `stepMeters: nominal reports no error (got: ${first.error})`);
const [firstState] = JSON.parse(first.meters);
assert(firstState.top === 1 && firstState.mid === 1, "stepMeters: first tick from null holds top 1 and mid 1");

const second = lifebarApi.stepMeters(JSON.stringify([{ meter: firstState, life: {}, tick: { life: 0.5, getHit: true } }]));
assert(second.error === null, `stepMeters: second tick reports no error (got: ${second.error})`);
const [secondState] = JSON.parse(second.meters);
assert(secondState.top === 0.75 && secondState.mid === 0.5, `stepMeters: a hit to life 0.5 moves top to 0.75 and mid to 0.5 (got: ${secondState.top}, ${secondState.mid})`);
assertError(lifebarApi.stepMeters("[{"), "meters", "stepMeters: malformed JSON");
assertError(lifebarApi.stepMeters(JSON.stringify([{ meter: { top: "high" }, life: {}, tick: {} }])), "meters", "stepMeters: malformed state");

// --- loadSpriteSheet and resolveSprites: tiny.sff holds one 25x25 sprite,
// group 9000 image 0 (values read from the sff WASM v0.8.0 the apps ship
// today, not from this file's code) ---
const sffBytes = new Uint8Array(readFileSync(path.join(repoRoot, "testdata", "files", "tiny.sff")));
const sheet = lifebarApi.loadSpriteSheet(sffBytes);
assert(sheet.error === null, `loadSpriteSheet: nominal reports no error (got: ${sheet.error})`);
assertEqual(
	JSON.parse(sheet.spriteGroups),
	[{ index: 9000, sprites: [{ group: 9000, image: 0, width: 25, height: 25, axisX: 0, axisY: 0, palette: 0 }] }],
	"loadSpriteSheet: lists the one sprite with its size, axis and palette",
);
assertError(lifebarApi.loadSpriteSheet(new TextEncoder().encode("garbage")), "spriteGroups", "loadSpriteSheet: malformed sffBytes");
assertError(lifebarApi.loadSpriteSheet(), "spriteGroups", "loadSpriteSheet: missing argument");

const sprites = lifebarApi.resolveSprites(sffBytes, [[9000, 0], [999, 999]], null);
assert(Array.isArray(sprites) && sprites.length === 2, "resolveSprites: returns one result per request");
const [foundSprite, missingSprite] = sprites;
assert(foundSprite.error === null, `resolveSprites: real sprite reports no error (got: ${foundSprite.error})`);
assert(foundSprite.pixels instanceof Uint8Array && foundSprite.pixels.length === 25 * 25 * 4, "resolveSprites: real sprite returns 25x25 RGBA pixels");
assert(foundSprite.width === 25 && foundSprite.height === 25, "resolveSprites: real sprite reports 25x25");
assert(missingSprite.pixels === null && missingSprite.width === 0 && missingSprite.height === 0, "resolveSprites: missing sprite returns null pixels and 0x0");
assert(
	typeof missingSprite.error === "string" && missingSprite.error.startsWith("sprite not found: "),
	`resolveSprites: missing sprite error is distinguishable (got: ${missingSprite.error})`,
);
const emptyOverride = lifebarApi.resolveSprites(sffBytes, [[9000, 0]], new Uint8Array(0));
assert(emptyOverride[0].pixels === null && typeof emptyOverride[0].error === "string", "resolveSprites: an empty override palette is an error, not a silent fallback");
const undefinedOverride = lifebarApi.resolveSprites(sffBytes, [[9000, 0]], undefined);
assert(undefinedOverride[0].pixels.every((b, i) => b === foundSprite.pixels[i]), "resolveSprites: undefined override matches the sprite's own palette");
const garbageSprites = lifebarApi.resolveSprites(new TextEncoder().encode("garbage"), [[9000, 0]], null);
assert(garbageSprites[0].pixels === null && typeof garbageSprites[0].error === "string", "resolveSprites: malformed sffBytes reports an error per request");
const noArgs = lifebarApi.resolveSprites();
assert(Array.isArray(noArgs) && typeof noArgs[0].error === "string", "resolveSprites: missing arguments report an error");
const badRequest = lifebarApi.resolveSprites(sffBytes, [[9000]], null);
assert(badRequest[0].pixels === null && typeof badRequest[0].error === "string", "resolveSprites: a request that is not a [group, image] pair reports an error");
// A number for requests makes syscall/js panic: the glue recovers it into an error entry.
const wrongRequests = lifebarApi.resolveSprites(sffBytes, 5, null);
assert(Array.isArray(wrongRequests) && typeof wrongRequests[0].error === "string", `resolveSprites: a panic is answered with an error entry (got: ${JSON.stringify(wrongRequests)})`);

// --- openView, composeView, viewGlyph, closeView: a lifebar of one sprite (the
// 25x25 tiny.sff sprite as player 1's life background at 8,8) and the timer in
// num1.fnt (9x13 glyphs), the expected positions being the ones view's Go tests
// pin (a 10 centered at 160,22 in this font is its 1 at 150.5 and its 0 at 160.5) ---
const viewDef = new TextEncoder().encode(
	"[Info]\nlocalcoord = 320,240\n[Files]\nsff = tiny.sff\nfont1 = num1.fnt\n" +
		"[Lifebar]\np1.pos = 8,8\np1.bg0.spr = 9000,0\n[Time]\npos = 160,22\ncounter.font = 1,0,0\n",
);
const viewFiles = {
	"lb/fight.def": viewDef,
	"lb/tiny.sff": sffBytes,
	"lb/num1.fnt": new Uint8Array(readFileSync(path.join(repoRoot, "testdata", "files", "num1.fnt"))),
};
const opened = lifebarApi.openView("lb/fight.def", viewFiles);
assert(opened.error === null, `openView: nominal reports no error (got: ${opened.error})`);
assert(Number.isInteger(opened.view), "openView: returns a handle");
const viewInfo = JSON.parse(opened.info);
assertEqual(viewInfo, { sheet: "lb/tiny.sff", calls: false, mugenVersion: "", ikemenVersion: "", finishCallDelay: 10, problems: [] }, "openView: tells the sheet, no calls, no problem");

const state = JSON.stringify({ seconds: 10 });
const composed = lifebarApi.composeView(opened.view, state, 0);
assert(composed.error === null, `composeView: nominal reports no error (got: ${composed.error})`);
const list = JSON.parse(composed.list);
assertEqual(list.ops[0], [0, 9000, 0, 8, 8, 25, 25, 0], "composeView: the life background is the sheet's sprite at the bar's position");
assert(
	list.ops.some((op) => JSON.stringify(op) === JSON.stringify([2, 1, 0, 49, 150.5, 10, 9, 13])) &&
		list.ops.some((op) => JSON.stringify(op) === JSON.stringify([2, 1, 0, 48, 160.5, 10, 9, 13])),
	"composeView: the timer prints 10 as two glyphs of font 1 centered on the timer's position",
);
assertEqual(list.texts, [], "composeView: a lifebar font draws no built-in text");
assert(
	list.layers.length > 0 && list.layers[0][1] === 0 && list.layers[list.layers.length - 1][2] === list.ops.length && list.layers.every(([layer]) => layer >= -1 && layer <= 2),
	`composeView: the layers cut the ops from the first to the last, each on a layer -1 to 2 (got: ${JSON.stringify(list.layers)})`,
);

assert(
	list.owners.length > 0 && list.owners[0][2] === 0 && list.owners[list.owners.length - 1][3] === list.ops.length && list.owners.every(([kind, side]) => typeof kind === "string" && side >= -1 && side <= 1),
	`composeView: the owners cut the ops from the first to the last, each a section and a side (got: ${JSON.stringify(list.owners)})`,
);
assert(list.owners.some(([kind, side]) => kind === "lifebar" && side === 0) && list.owners.some(([kind, side]) => kind === "time" && side === -1), "composeView: the life bar of side 0 and the timer, shared by both, are owners");

const glyph = lifebarApi.viewGlyph(opened.view, 1, 0, 49);
assert(glyph.error === null && glyph.width === 9 && glyph.height === 13 && glyph.pixels.length === 9 * 13 * 4, `viewGlyph: the glyph of 1 is 9x13 RGBA (got: ${glyph.error} ${glyph.width}x${glyph.height})`);
assert(typeof lifebarApi.viewGlyph(opened.view, 1, 0, 0x4e2d).error === "string", "viewGlyph: a glyph the font lacks is an error");
assert(typeof lifebarApi.viewGlyph(9999, 1, 0, 49).error === "string", "viewGlyph: an unknown view is an error");

const motifOpened = lifebarApi.openViewWith("fight.def", { "fight.def": new TextEncoder().encode("[Lifebar]\np1.pos = 10,10\n") }, JSON.stringify({ motifLocalcoord: [1280, 720] }));
assert(motifOpened.error === null && typeof motifOpened.view === "number", `openViewWith: opens a lifebar under a screenpack (got: ${motifOpened.error})`);
assert(typeof lifebarApi.openViewWith("fight.def", {}, "{}").error === "string", "openViewWith: a missing lifebar is an error");
const versionOpened = lifebarApi.openView("fight.def", { "fight.def": new TextEncoder().encode("[Info]\nmugenversion = 1.0\n[Lifebar]\n") });
const versionInfo = JSON.parse(versionOpened.info);
assert(versionInfo.mugenVersion === "1.0" && versionInfo.ikemenVersion === "" && versionInfo.finishCallDelay === 10, `openView: the versions and the delay of the finish calls (got: ${versionOpened.info})`);
const times = lifebarApi.viewCallTimes(opened.view, 2, "{}");
assert(times.error === null && Number.isInteger(times.start) && Number.isInteger(times.length), `viewCallTimes: the fight call has a start and a length (got: ${times.error} ${times.start} ${times.length})`);
assert(typeof lifebarApi.viewCallTimes(9999, 2, "{}").error === "string", "viewCallTimes: an unknown view is an error");
// The way the round was won shows with the win call, 5 ticks ahead of it here (win.time).
const winDef = new TextEncoder().encode("[Info]\nlocalcoord = 320,240\n[Files]\nsff = tiny.sff\n[Lifebar]\n[Round]\nwin.time = 5\nwin.displaytime = 20\np1.perfect.bg.spr = 9000,0\np1.perfect.displaytime = 8\n");
const win = lifebarApi.openView("lb/fight.def", { "lb/fight.def": winDef, "lb/tiny.sff": sffBytes });
const spritesOfWin = (elapsed, perfect) =>
	JSON.parse(lifebarApi.composeView(win.view, JSON.stringify({ round: 1, winner: 0, roundWin: { type: 0, perfect }, calls: [{ call: 6, elapsed }] }), 1).list).ops.filter(([code]) => code === 0).length;
assertEqual([spritesOfWin(0, true), spritesOfWin(2, true), spritesOfWin(3, true), spritesOfWin(0, false)], [1, 1, 0, 0], "composeView: a perfect round shows p1.perfect with the win call for its displaytime");
const fontList = lifebarApi.viewFonts(opened.view);
assert(fontList.error === null && JSON.parse(fontList.fonts).some((f) => f.number === 1 && f.banks >= 1 && f.glyphs > 0), `viewFonts: font 1 is listed with its banks (got: ${fontList.error} ${fontList.fonts})`);
const sample = lifebarApi.viewSample(opened.view, 1, 0, "10");
assert(sample.error === null && JSON.parse(sample.glyphs).length === 2 && sample.width > 9 && sample.height >= 13, `viewSample: the two glyphs of "10" are placed (got: ${sample.error} ${sample.glyphs} ${sample.width}x${sample.height})`);
assert(typeof lifebarApi.viewSample(opened.view, 99, 0, "1").error === "string", "viewSample: a font that is not drawn is an error");

const withTeam = lifebarApi.composeView(opened.view, JSON.stringify({ seconds: 10, sides: [{ team: { mode: "simul", size: 2 } }] }), 1);
assert(withTeam.error === null, `composeView: a team given by the name of its mode reports no error (got: ${withTeam.error})`);
assertError(lifebarApi.composeView(opened.view, JSON.stringify({ sides: [{ team: { mode: "ratio" } }] }), 2), "list", "composeView: an unknown team mode");
assertError(lifebarApi.composeView(opened.view, "{", 2), "list", "composeView: malformed state");
assertError(lifebarApi.composeView(9999, state, 0), "list", "composeView: an unknown view");

// A palette effect, a slant and a blend ride on the sprite's op: an element with palfx.add and xshear,
// at a tick the effect has stepped (tick 5), is a tint op, the sprite with its two shifts, and the lifting op.
const effectsDef = new TextEncoder().encode(
	"[Info]\nlocalcoord = 320,240\n[Files]\nsff = tiny.sff\n" +
		"[Lifebar]\np1.pos = 8,8\np1.bg0.spr = 9000,0\np1.bg0.xshear = 2\np1.bg0.palfx.add = 51,0,0\n",
);
const effects = lifebarApi.openView("lb/fight.def", { "lb/fight.def": effectsDef, "lb/tiny.sff": sffBytes });
const effectsList = JSON.parse(lifebarApi.composeView(effects.view, state, 5).list);
assertEqual(
	effectsList.ops.slice(0, 3),
	[[6, 0, 0, 0, 0.2, 0, 0, 1, 1, 1], [0, 9000, 0, 8, 8, 25, 25, 0, 0, -50], [7]],
	"composeView: a palfx and an xshear are a tint op around the sprite, which ends with the shifts of its top and bottom",
);
assertEqual(
	JSON.parse(lifebarApi.composeView(effects.view, state, 0).list).ops[0],
	[0, 9000, 0, 8, 8, 25, 25, 0, 0, -50],
	"composeView: before its first step the palfx adds no tint op, the slant stays",
);
lifebarApi.closeView(effects.view);

// The frame of an action has a blend, a scale and an angle, moving to the next frame's: halfway of
// AS0D256, 1,1,0 to AS256D0, 3,3,180 is an add of 127 and 127 around the sprite at twice its size, turned by
// a quarter around its axis (0,0 of tiny.sff, at 8,8), whose op ends with the slant (0) and the turn.
const turnedDef = new TextEncoder().encode(
	"[Info]\nlocalcoord = 320,240\n[Files]\nsff = tiny.sff\n[Lifebar]\np1.pos = 8,8\np1.bg0.anim = 1\n" +
		"[Begin Action 1]\n9000,0, 0,0, 10, , AS0D256, 1,1, 0\nInterpolate Blend\nInterpolate Scale\nInterpolate Angle\n9000,0, 0,0, 10, , AS256D0, 3,3, 180\n",
);
const turned = lifebarApi.openView("lb/fight.def", { "lb/fight.def": turnedDef, "lb/tiny.sff": sffBytes });
const turnedOps = JSON.parse(lifebarApi.composeView(turned.view, state, 5).list).ops.slice(0, 3);
assertEqual(
	turnedOps.map((op) => op.map((n) => Math.round(n * 1000) / 1000 + 0)),
	[[8, 1, 127, 127], [0, 9000, 0, 8, 8, 50, 50, 0, 0, 0, 0, -1, 1, 0, 0, 16], [9]],
	"composeView: a frame halfway to the next is blended, scaled and turned",
);
lifebarApi.closeView(turned.view);

// A message of the [Action] section slides in from twice start.x and halves its way each tick: a sprite
// message of team 1 at 100,50 is at 100-40 = 60 at its first tick and 100-5 = 95 at the fourth (the
// numbers view's Go tests pin); a state without messages draws none, and a file without [Action] drops them.
const actionDef = new TextEncoder().encode(
	"[Info]\nlocalcoord = 320,240\n[Files]\nsff = tiny.sff\n" +
		"[Action]\nteam1.pos = 100,50\nteam1.start.x = -40\nteam1.showspeed = 2\n",
);
const messages = lifebarApi.openView("lb/fight.def", { "lb/fight.def": actionDef, "lb/tiny.sff": sffBytes });
const message = { start: 0, hasSprite: true, sprite: [9000, 0] };
const spritesAt = (view, stateJSON, tick) => JSON.parse(lifebarApi.composeView(view, stateJSON, tick).list).ops.filter((op) => op[0] === 0);
const messageState = JSON.stringify({ seconds: 10, messages: [[message], []] });
assertEqual(
	spritesAt(messages.view, messageState, 0),
	[[0, 9000, 0, 60, 50, 25, 25, 0]],
	"composeView: a sprite message of team 1 is at pos plus twice start.x halved at its first tick",
);
assertEqual(
	spritesAt(messages.view, messageState, 3),
	[[0, 9000, 0, 95, 50, 25, 25, 0]],
	"composeView: a message is at 95 at its fourth tick",
);
assertEqual(spritesAt(messages.view, state, 3), [], "composeView: a state without messages draws none");
lifebarApi.closeView(messages.view);
const noAction = lifebarApi.openView("lb/fight.def", { "lb/fight.def": viewDef, "lb/tiny.sff": sffBytes });
assertEqual(
	JSON.parse(lifebarApi.composeView(noAction.view, state, 3).list).ops,
	JSON.parse(lifebarApi.composeView(noAction.view, messageState, 3).list).ops,
	"composeView: a lifebar without [Action] draws no message",
);
lifebarApi.closeView(noAction.view);

const withoutFont = lifebarApi.openView("lb/fight.def", { "lb/fight.def": viewDef, "lb/tiny.sff": sffBytes });
assert(withoutFont.error === null, "openView: a font missing from the files does not stop the lifebar opening");
const problems = JSON.parse(withoutFont.info).problems;
assert(problems.length === 1 && problems[0].key === "font1" && problems[0].refusesLifebar === false, `openView: reports the missing font (got: ${JSON.stringify(problems)})`);
lifebarApi.closeView(withoutFont.view);
assertError(lifebarApi.openView("lb/none.def", viewFiles), "view", "openView: a .def the files do not hold");
assertError(lifebarApi.openView("lb/fight.def", { "../outside.def": viewDef }), "view", "openView: a path leaving the folder");
assertError(lifebarApi.openView("lb/fight.def"), "view", "openView: missing argument");

assert(lifebarApi.closeView(opened.view).closed === true, "closeView: closes an open view");
assertError(lifebarApi.closeView(opened.view), "closed", "closeView: closing twice");
assertError(lifebarApi.composeView(opened.view, state, 0), "list", "composeView: a closed view");

// The module must still respond after every error above.
assert(lifebarApi.load(defBytes).error === null, "module still works after the error paths");

if (process.exitCode) {
	console.error("\nsmoke test FAILED");
	process.exit(1);
}
console.log("\nsmoke test passed");
process.exit(0);
