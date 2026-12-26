extends "res://wild_carving.gd"

const OAK := "74462e"
const CORD := "dbad66"
const IRON := "455161"


var bed: MeshInstance3D
var _wheels: MeshInstance3D
var _line: MeshInstance3D
var _released := false
var _roll: Tween


func mount(site: Dictionary, wood: Material) -> MeshInstance3D:
	var item := MeshInstance3D.new()
	item.position = Vector3(site.x, 0., site.z)
	match site.id:
		"barley_ford":
			item.position += Vector3(-2.9, 0., -1.6)
			item.rotation.y = -.25
			_dryer()
		"reed_bend":
			item.position += Vector3(2.25, 0., -.7)
			item.rotation.y = -.48
			_creel()
		"ferry_bank":
			item.position += Vector3(4., 0., -2.5)
			item.rotation.y = -.28
			_rigging()
		"quarry_road":
			item.position += Vector3(.1, 0., -1.55)
			item.rotation.y = .15
			_cart(item, wood)
	item.mesh = finish()
	item.material_override = wood
	item.visibility_range_end = 39.
	return item


func _rigging() -> void:
	var axis := Vector3(-.064, 1., .028)
	var crown := axis * 3.08
	var yard := axis * 2.27
	var end := yard + Vector3(-1.54, -.12, 0.)
	beam(-axis * .58, crown, .184, "603620", .11, 9)
	beam(-axis * .48, axis * .38, .237, IRON, .215, 9)
	beam(yard + X * .45, end, .103, OAK, .073)
	beam(axis * 1.52, yard - X * .71 - Y * .055, .069, "966338")
	beam(axis * 2.95, axis * 3.16, .146, "c58b43", .062, 8)
	for h in [.35, .48, 1.53, 2.12, 2.37, 2.85]:
		var band: Vector3 = axis * h
		var radius: float = .212 - .022 * h
		beam(band, band + axis * .082, radius, IRON, radius, 9)
		beam(band + axis * .032, band + axis * .054, radius + .008, "ca9349", radius + .008, 9)
	for i in 3:
		var nick := axis * (.78 + .122 * i)
		var ridge := nick + Z * .151
		beam(nick + Vector3(-.116, -.1, .085), ridge, .009, "b1713b", .022, 4)
		beam(ridge, nick + Vector3(.103, .105, .094), .022, "cc8d52", .005, 4)
	rope(crown - Y * .16, end, .086, .029, CORD)
	var start := axis * 1.97
	var mooring := Vector3(1.28, .85, .69)
	beam(mooring - Y * 1.33, mooring + Y * .21, .145, OAK, .119, 8)
	rope(start, mooring, .38, .04, "b88750")
	for i in 4:
		var band := mooring + Y * (.052 * i - .08)
		beam(band, band + Y * .045, .158, CORD, .158, 8)
	var loose := end + Vector3(.15, -1.34, .23)
	rope(end, loose, .21, .037, CORD)
	for i in 6:
		var strand := X.rotated(Y, i * TAU / 6.)
		beam(loose, loose + strand * .101 - Y * rng.randf_range(.09, .28), .015, "c29963", .004, 4)
	for i in 3:
		var top := end.lerp(yard, .19 + i * .27)
		var edge := X * .179 + Y * .014
		var fold := top + Vector3(.031, -.27, .069)
		var tip := top + Vector3(.083, -.58 if i != 1 else -.78, .17)
		var dye := "e9a64e" if i == 1 else "15838b"
		for face in [-1., 1.]:
			var hem: Vector3 = edge * face
			quad(top - hem, top + hem, fold + hem * .73, fold - hem * .73, dye)
			if i == 0:
				var torn := fold + Vector3(-.025, -.062, .04)
				var fringe := tip + hem * .44 + Y * (.14 if face > 0. else .02)
				var opposite := tip - hem * .44 + Y * (.02 if face > 0. else .14)
				quad(fold - hem * .73, fold + hem * .73, torn, fold - hem * .73, dye)
				quad(torn, fold + hem * .73, fringe, torn, dye)
				quad(fold - hem * .73, torn, opposite, fold - hem * .73, dye)
			else:
				quad(fold - hem * .73, fold + hem * .73, tip, fold - hem * .73, dye)
		beam(top - edge + Z * .071, top + edge + Z * .071, .022, "d8aa67", .022, 5)


func _sprig(base: Vector3, axis: Vector3, color: String, bloom: String) -> void:
	beam(base, base + axis, .018, "7a873e", .01, 4)
	for i in 5:
		var side := X.rotated(Y, i * 2.4)
		var start := base + axis * (.18 + i * .116)
		var middle := start + axis * .11 + side * .115
		beam(start, middle, .015, color, .058, 4)
		beam(middle, middle + axis * .12 + side * .065, .058, color, .005, 4)
	beam(base + axis * .79, base + axis, .055, bloom, .016, 5)


func _dryer() -> void:
	for side in [-1., 1.]:
		var top := Vector3(side * 1.24, 2.13, 0)
		for foot in [-1., 1.]:
			beam(Vector3(side * 1.29, -.09, foot * .53), top, .088, OAK, .061)
		beam(top - Y * .24, top - Y * .12, .121, CORD, .096, 9)
	beam(Vector3(-1.55, 1.93, 0), Vector3(1.55, 1.93, 0), .087, "a97544")
	for i in 6:
		var hook := Vector3((i - 2.5) * .4, 2.04, 0)
		var knot := hook - Y * rng.randf_range(.29, .55)
		beam(hook, knot, .026, CORD)
		beam(knot, knot - Y * .075, .079, "c68336")
		for j in 4:
			var tip := X.rotated(Y, j * 1.57 + i) * .17 - Y * rng.randf_range(.54, .82)
			_sprig(knot, tip, "94b89b" if j % 2 else "659387", "bc92de")
	for i in 4:
		slab(Vector3(.63, .06 + .124 * i, .13), Vector3(.96, .115, .68), "9a673d" if i % 2 else OAK)
	slab(Vector3(.63, .505, .13), Vector3(.85, .035, .58), "352523")


func _creel() -> void:
	for i in 3:
		var base := Vector3(.66 * (i - 1), 0., -.33 if i == 1 else .23)
		var height := .49 + .15 * i
		for row in 9:
			var a := base + Y * height * row / 9.
			beam(a, a + Y * height / 9., .26 + .012 * row, "c28345" if row % 2 else "90603a", .27 + .012 * row, 12)
		for j in 8:
			var side := X.rotated(Y, j * TAU / 8.)
			beam(base + side * .26, base + Y * height + side * .37, .022, CORD, .022, 4)
			_sprig(base + Y * height + side * .18, side * .19 + Y * rng.randf_range(.26, .53), "62ab61", "e8dce0")
	for i in 14:
		var base := Vector3(rng.randf_range(-1.1, 1.1), -.05, -.89)
		var top := base + Y * rng.randf_range(1.16, 2.12) + X * rng.randf_range(-.4, .4)
		beam(base, top, .026, "898e3b", .018, 4)
		beam(top - Y * .32, top, .067, "974424", .048, 6)


func _part(parent: Node3D, wood: Material) -> MeshInstance3D:
	var part := MeshInstance3D.new()
	part.mesh = finish()
	_points.clear()
	_normals.clear()
	_indices.clear()
	_paint.clear()
	part.material_override = wood
	part.visibility_range_end = 39.
	parent.add_child(part)
	return part


func _cart(item: MeshInstance3D, wood: Material) -> void:
	var peg := Vector3(-2.65, .75, .91)
	var snag := Vector3(.23, .58, .85)
	for strand in 3:
		var previous := peg
		for n in range(1, 29):
			var t := n / 28.
			var twist := TAU * (t * 6. + strand / 3.)
			var knot := peg.lerp(snag, t) + Vector3(0., cos(twist), sin(twist)) * .036
			knot.y -= .13 * sin(t * PI)
			beam(previous, knot, .034, "e6b960" if strand == 0 else CORD, .034, 5)
			if n in [20, 21]:
				beam(knot, knot + Vector3(-.2, .12 * strand, .13 * (strand - 1)), .024, CORD, .008)
			previous = knot
	_line = _part(item, wood)
	for side in [-1., 1.]:
		var hub := Vector3(0., 0., side * .75)
		beam(hub - Z * .15, hub + Z * .15, .13, IRON)
		for i in 16:
			var spoke := X.rotated(Z, TAU * i / 16.) * .53
			var next := spoke.rotated(Z, TAU / 16.)
			if i % 2:
				beam(hub, hub + spoke, .044, "ae763d")
			beam(hub + spoke, hub + next, .078, IRON)
	_wheels = _part(item, wood)
	for side in [-1., 1.]:
		for i in 3:
			slab(Vector3(0, .62 + i * .18, side * .59), Vector3(2., .165, .086), "9b5934" if i % 2 else OAK, 0., .19)
		for end in [-.8, .8]:
			slab(Vector3(end, .73 + end * .19, side * .655), Vector3(.091, .79, .08), IRON, 0., .19)
		beam(Vector3(-2.45, .08, side * .46), Vector3(.77, .62, side * .46), .081, OAK)
	slab(Vector3(0, .52, 0), Vector3(2., .12, 1.24), OAK, 0., .19)
	for i in 19:
		var x := rng.randf_range(-.81, .79)
		var p := Vector3(x, .63 + x * .19, rng.randf_range(-.39, .39))
		crag(p, Vector3(.25, rng.randf_range(.35, .64), .21), ["535569", "9a5b3d", "767686", "854428"], 6, .24)
	bed = _part(item, wood)
	_wheels.reparent(bed, false)
	_wheels.position = Vector3(.23, .58, 0.)
	beam(peg - Y * .84, peg + Y * .21, .14, OAK)
	for n in 4:
		var base := peg - Y * n * .067
		beam(base, base + Y * .065, .18, CORD)
	for i in 7:
		var p := Vector3(rng.randf_range(-2.71, -1.11), 0., rng.randf_range(-.2, .86))
		crag(p, Vector3(.25, rng.randf_range(.13, .29), .21), ["535569", "9a5b3d", "767686", "854428"], 6, .24)


func refresh(data: Dictionary, still: bool) -> void:
	for row in data.quests:
		if row.id != "smith":
			continue
		var released: bool = row.get("ready", false) or row.get("done", false)
		if released == _released:
			return
		_released = released
		if _roll and _roll.is_valid():
			_roll.kill()
		if released and not still and data.get("events", []).any(func(hit): return hit.kind == "inspect" and hit.target == "quarry_road"):
			_roll = bed.create_tween()
			_roll.tween_interval(.27)
			_roll.tween_callback(_line.hide)
			_roll.tween_method(_travel, 0., 1.35, 1.15).set_trans(Tween.TRANS_SINE).set_ease(Tween.EASE_IN_OUT)
		else:
			_line.visible = not released
			_travel(1.35 if released else 0.)
		return


func _travel(distance: float) -> void:
	bed.position.x = distance
	_wheels.rotation.z = -distance / .53
