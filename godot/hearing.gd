extends "res://job_props.gd"

const SHALE := "354061"
const RIME := "8dbbe3"
const IVORY := "f1dec2"
const BRASS := "dca460"
const BRONZE := "a55c40"
const INK := "201d32"
const OAK := "704555"
const VELVET := "6f2444"
const WAX := "bc4252"
const COPIES := {"hearing_osa": 1, "hearing_mer": 2, "hearing_accuser": 4}

var tube: MeshInstance3D
var ornament: MeshInstance3D
var mouth: MeshInstance3D
var ear: MeshInstance3D
var bars: MeshInstance3D
var press: MeshInstance3D
var listening: MeshInstance3D
var reading: MeshInstance3D
var shutter: MeshInstance3D
var pages := {}


static func cue(v: Dictionary) -> String:
	if v.get("open", false):
		return "Listening room" if int(v.route) == 1 else "Reading room"
	if v.get("released", false):
		return "Tor is free"
	if v.get("sealed", false):
		return "Deliver the order to Tor"
	if v.get("carried", false):
		return "Fit the tube at the hatch"
	if v.get("fitted", false) and not v.get("tested", false):
		return "Listen at the witness chair"
	return ""


func place(site: Dictionary, mat: Material) -> void:
	var id: String = site.id
	var prop := _site(site)
	var c := Carving.new(id)
	match id:
		"hearing_chair":
			_chair(c, prop, mat)
		"hearing_cell":
			_hatch(c, prop, mat)
		"hearing_room":
			_hall(c, prop, mat)
		"hearing_seal":
			_seal(c, prop, mat)
		"hearing_board", "hearing_tube":
			_desk(c, 1.34)
			var ivory := Carving.new(id + "_ivory")
			_horn(ivory, Vector3(-.44, 1.01, 0), Vector3.RIGHT, IVORY)
			var display := _part(prop, ivory, mat)
			if id == "hearing_board":
				ornament = display
				_book(c, Vector3(-.12, .89, .25))
			else:
				tube = display
				c.slab(Vector3(0, .89, 0), Vector3(1.19, .055, .5), VELVET)
				for x in [-.37, .11]:
					c.slab(Vector3(x, .97, 0), Vector3(.09, .12, .28), BRASS)
		_:
			if not COPIES.has(id):
				prop.queue_free()
				return
			_desk(c, .92)
			_book(c, Vector3(0, .89, 0))
			var mark := Carving.new(id + "_seal")
			mark.beam(Vector3(.16, .95, .1), Vector3(.16, 1., .1), .09, WAX, .085, 9)
			mark.slab(Vector3(.16, 1.01, .1), Vector3(.064, .02, .064), BRASS, PI / 4.)
			pages[COPIES[id]] = _part(prop, mark, mat)
	_commit(prop, c, mat)


func _desk(c: Carving, width: float) -> void:
	c.slab(Vector3.UP * .81, Vector3(width, .12, .79), OAK)
	c.slab(Vector3.UP * .74, Vector3(width - .05, .032, .75), BRASS)
	for side in [-1., 1.]:
		var foot := Vector3(side * width * .36, 0, 0)
		c.slab(foot + Vector3.UP * .37, Vector3(.15, .74, .55), SHALE)
		c.slab(foot + Vector3.UP * .05, Vector3(.23, .1, .65), INK)


func _book(c: Carving, pos: Vector3) -> void:
	c.slab(pos, Vector3(.68, .046, .46), VELVET)
	for side in [-1., 1.]:
		c.slab(pos + Vector3(.15 * side, .04, 0), Vector3(.29, .04, .4), IVORY)
		for row in 5:
			c.slab(pos + Vector3(.15 * side, .063, .048 * row - .11), Vector3(.2, .008, .012), INK)
	c.slab(pos + Vector3(.03, .067, .13), Vector3(.03, .012, .31), WAX)


func _horn(c: Carving, start: Vector3, axis: Vector3, color: String) -> void:
	var neck := start + axis * .45
	var lip := start + axis * .82
	c.beam(start, neck, .048, color, .069, 9)
	c.beam(neck, lip, .07, color, .22, 12)
	c.beam(lip, lip + axis * .05, .238, BRASS, .244, 12)
	c.beam(lip + axis * .05, lip + axis * .06, .202, INK, .202, 12)
	for k in [0., .32, .45]:
		var point: Vector3 = start + axis * k
		c.beam(point, point + axis * .036, .086, BRASS, .086, 9)


func _chair(c: Carving, prop: MeshInstance3D, mat: Material) -> void:
	c.beam(Vector3.ZERO, Vector3.UP * .14, .78, SHALE, .72, 12)
	c.slab(Vector3.UP * .61, Vector3(.94, .15, .81), OAK)
	c.slab(Vector3.UP * .72, Vector3(.82, .11, .72), VELVET)
	c.slab(Vector3(0, 1.23, -.34), Vector3(.77, 1., .12), VELVET)
	c.arch(Vector3(0, 1.67, -.34), .35, .068, .14, [BRASS, IVORY], 13)
	for x in [-.415, .415]:
		c.beam(Vector3(x, .1, -.34), Vector3(x, 1.72, -.34), .066, OAK)
		c.beam(Vector3(x, .1, .33), Vector3(x, .99, .33), .058, BRONZE)
		c.beam(Vector3(x, 1., -.34), Vector3(x, 1., .39), .069, BRASS)
		c.beam(Vector3(x, 1.71, -.34), Vector3(x, 1.95, -.34), .108, RIME, .008, 6)
	var pipe := Carving.new("chair_horn")
	pipe.beam(Vector3(.58, .13, 0), Vector3(.58, 1.26, 0), .065, BRONZE)
	_horn(pipe, Vector3(.58, 1.26, 0), Vector3(.29, .4, 1).normalized(), IVORY)
	ear = _part(prop, pipe, mat)


func _hatch(c: Carving, prop: MeshInstance3D, mat: Material) -> void:
	c.slab(Vector3(0, .42, 0), Vector3(1.58, .84, .45), SHALE)
	c.arch(Vector3.UP * 1.56, .6, .19, .42, [SHALE, INK], 15)
	for x in [-.69, .69]:
		c.slab(Vector3(x, 1.18, 0), Vector3(.2, .78, .42), INK)
		c.slab(Vector3(x, 1.54, 0), Vector3(.27, .12, .49), BRASS)
	var port := Carving.new("cell_grille")
	for i in 5:
		var x := (i - 2) * .23
		port.beam(Vector3(x, .83, 0), Vector3(x, 1.58 + sqrt(.36 - x * x), 0), .032, BRONZE)
	port.slab(Vector3(0, 1.14, .03), Vector3(1.24, .08, .07), BRASS)
	bars = _part(prop, port, mat)
	var pipe := Carving.new("cell_horn")
	pipe.beam(Vector3(0, .05, .31), Vector3(0, 1., .31), .054, BRONZE)
	_horn(pipe, Vector3(0, 1., .31), Vector3(0, .34, 1).normalized(), IVORY)
	mouth = _part(prop, pipe, mat)


func _seal(c: Carving, prop: MeshInstance3D, mat: Material) -> void:
	_desk(c, 1.)
	c.slab(Vector3(0, .89, .03), Vector3(.68, .02, .5), IVORY)
	for x in [-.33, .33]:
		c.beam(Vector3(x, .88, -.16), Vector3(x, 1.5, -.16), .069, BRONZE)
	c.slab(Vector3(0, 1.45, -.04), Vector3(.81, .15, .43), SHALE)
	var die := Carving.new("scribe_die")
	die.beam(Vector3.UP * 1.21, Vector3.UP * 1.97, .082, BRASS)
	die.beam(Vector3.UP * 1.18, Vector3.UP * 1.31, .17, WAX)
	die.beam(Vector3(-.41, 1.94, 0), Vector3(.41, 1.94, 0), .046, OAK)
	press = _part(prop, die, mat)


func _hall(c: Carving, prop: MeshInstance3D, mat: Material) -> void:
	c.slab(Vector3.UP * .08, Vector3(4.4, .16, 2.12), SHALE)
	c.slab(Vector3(0, .17, .26), Vector3(1.39, .023, 1.57), VELVET)
	c.arch(Vector3(0, 1.7, -.64), 1.6, .18, .45, [SHALE, BRASS, SHALE], 19)
	for side in [-1., 1.]:
		var base := Vector3(1.69 * side, 0, -.64)
		c.beam(base, base + Vector3.UP * 1.75, .19, SHALE, .15, 9)
		c.beam(base + Vector3.UP * 1.61, base + Vector3.UP * 1.75, .25, BRASS)
		c.slab(Vector3(side * 1.2, .58, -.3), Vector3(.72, .86, .76), OAK)
		c.slab(Vector3(side * 1.2, 1.03, -.3), Vector3(.84, .09, .85), BRASS)
	var slats := Carving.new("closed_hall")
	for i in 9:
		var x := (i - 4) * .34
		slats.slab(Vector3(x, .87, -.62), Vector3(.32, 1.74, .08), OAK)
	slats.slab(Vector3(0, 1.16, -.56), Vector3(3.11, .14, .09), INK)
	slats.slab(Vector3(0, 1.08, -.47), Vector3(.24, .28, .13), BRASS)
	shutter = _part(prop, slats, mat)
	var pipes := Carving.new("listening_room")
	var library := Carving.new("reading_room")
	for side in [-1., 1.]:
		var shelf := Vector3(1.2 * side, 1.08, -.34)
		pipes.beam(shelf, shelf + Vector3.UP * 1.25, .066, BRONZE)
		for j in 3:
			var rise := .53 + j * .36
			var stem := shelf + Vector3(0, rise, 0)
			_horn(pipes, stem, Vector3(.62 * side * (1 - j), .33, 1).normalized(), BRONZE)
			var row := shelf + Vector3.UP * (.38 * j)
			library.slab(row, Vector3(.82, .06, .45), OAK)
			for k in 6:
				var book_color: String = [OAK, RIME, VELVET, INK][(j + k) % 4]
				var spine := row + Vector3(.115 * k - .29, .18, .01)
				library.slab(spine, Vector3(.1, .3, .35), book_color)
				library.slab(spine + Vector3(0, .04, .18), Vector3(.09, .04, .015), BRASS)
		library.slab(shelf + Vector3.UP * 1.14, Vector3(.86, .06, .51), OAK)
		library.slab(shelf + Vector3(0, -.09, .75), Vector3(.81, .07, .53), SHALE)
		_book(library, shelf + Vector3(0, -.03, .75))
	listening = _part(prop, pipes, mat)
	reading = _part(prop, library, mat)


func refresh(v: Dictionary, _still: bool) -> void:
	visible = not v.is_empty()
	if not visible:
		return
	if tube:
		tube.visible = not v.carried and not v.fitted
	if ornament:
		ornament.visible = v.ivory
	if mouth:
		mouth.visible = v.fitted
		bars.visible = not v.released
	if ear:
		ear.visible = v.fitted
	if press:
		press.position.y = -.26 if v.sealed else 0.
	for key in pages:
		pages[key].visible = bool(int(v.sheets) & key)
	if shutter:
		shutter.visible = not v.released
		listening.visible = v.released and int(v.route) == 1
		reading.visible = v.released and int(v.route) == 2
