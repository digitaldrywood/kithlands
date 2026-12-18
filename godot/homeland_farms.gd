extends "res://wild_carving.gd"
## The village keeps mother stock apart from the wild picking on its track.
## The working bed and training posts stay in place between harvests.
const LAND := preload("res://homeland_terrain.gd")
# Offset across the edge of the actual gathering lane. Local +Z faces it.
const CROFT := {
	"alden": ["apple", Vector2(-6.2, 0)],
	"rook": ["apple", Vector2(0, -6.15)],
	"mira": ["well", Vector2(6.2, 0)],
	"brin": ["redcap", Vector2(5.65, 0)],
	"kest": ["apiary", Vector2(0, 5.65)],
	"fenn": ["moss", Vector2(-5.65, 0)],
	"vara": ["well", Vector2(0, -5.3)],
	"oren": ["blossom", Vector2(-6.2, 0)],
	"sol": ["marsh", Vector2(0, 5.3)]
}
const WOOD := ["593527", "7d4c30", "a06740", "b07a51"]
const ASH := ["30282e", "514048", "745346", "9c6943"]
const SHELL := ["2e505e", "477c81", "7faba2", "dcc9a2"]
const CORD := "e1bb79"
const GOLD := "e39135"


func mount(
	region: Node3D, id: String, land: Dictionary, shore: PackedVector2Array, houses: Array[Vector2]
) -> void:
	for site in land.hollows:
		if site.hollow != CROFT[id][0]:
			continue
		var offset: Vector2 = CROFT[id][1]
		var p := Vector2(site.x, site.z) + offset
		var yaw := atan2(-offset.x, -offset.y)
		var frame := Transform3D(
			Basis(Y, yaw), Vector3(p.x, region.footing.dressing.height(p), p.y)
		)
		# Slope and water edges use footings sunk into the actual triangle mesh.
		for x in range(-2, 3):
			var u: Vector3 = frame * (X * x)
			houses.append(Vector2(u.x, u.z))
			for z in [-.75, 0., .75]:
				var pt := frame * Vector3(x, 0, z)
				frame.origin.y = maxf(
					frame.origin.y, LAND.height_at(Vector2(pt.x, pt.z) - land.center, shore)
				)
		var yield_art := new(id + "-yield")
		_furnish(id, site.hollow, yield_art)
		var bed := MeshInstance3D.new()
		bed.name = "Croft"
		bed.mesh = finish()
		bed.transform = frame
		bed.visibility_range_end = 35.
		bed.material_override = region.materials.Craft
		region._scenery(bed)
		# Inherit visibility directly from the server-driven harvest prop without
		# inheriting its scale or lateral display offset.
		var prop: MeshInstance3D = region.harvest[site.id]
		var fruit := MeshInstance3D.new()
		fruit.name = "Produce"
		fruit.mesh = yield_art.finish()
		fruit.transform = prop.transform.affine_inverse() * frame
		fruit.material_override = region.materials.Craft
		fruit.visibility_range_end = 35.
		prop.add_child(fruit)
		return


func _furnish(id: String, kind: String, ripe: RefCounted) -> void:
	var plank := SHELL if id == "fenn" else ASH if id in ["rook", "brin"] else WOOD
	var bed_color := "365b65" if id == "fenn" else "372426"
	var side := 1.72 if kind in ["apple", "moss", "marsh"] else .67
	_foundation(id)
	for x: float in [-2.24, 0., 2.24]:
		for z: float in [-.73, .73]:
			var p := Vector3(x, 0, z)
			var top := side if z < 0 else .49
			beam(p - Y * 2.14, p + Y * top, .105, plank[1], .085, 6)
			beam(p + Y * (top - .14), p + Y * (top - .045), .115, CORD, .107)
			if top > 1:
				beam(p + Y * .5, p + Y * 1.1 + X * (.48 if x < 2 else -.48), .046, plank[2])
	for z: float in [-.69, .69]:
		for j in 2:
			slab(Vector3(0, .075 + j * .18, z), Vector3(4.49, .172, .12), plank[j + 1])
		if z < 0 and side > 1:
			for h: float in [.96, 1.58]:
				beam(Vector3(-2.42, h, z), Vector3(2.42, h, z), .05, plank[3])
	for x: float in [-2.18, 2.18]:
		slab(X * x + Y * .16, Vector3(.12, .37, 1.46), plank[1])
	slab(Y * .16, Vector3(4.32, .26, 1.3), bed_color)
	for j in 3:
		slab(Y * .29 + Z * (j - 1) * .43, Vector3(4.28, .068, .31), bed_color)
	if kind == "apple":
		for x: float in [-1.56, -.52, .52, 1.56]:
			for j in 12:
				var q := Vector3(x + rng.randf_range(-.44, .44), .31, rng.randf_range(-.23, .47))
				_leaf(q, j * 2.4, .178, .08, .083, "bd7037" if id == "rook" else "769543")
			_espalier(X * x + Y * .31 - Z * .32, ripe, id == "rook")
	elif kind == "apiary":
		for x: float in [-1.55, 0., 1.55]:
			_skep(X * x + Y * .32, ripe)
	elif kind == "redcap":
		for z: float in [-.33, .31]:
			beam(-X * 2.13 + Y * .46 + Z * z, X * 2.13 + Y * .46 + Z * z, .21, "684435", .19, 9)
			for x in 7:
				var p := X * (x * .57 - 1.74) + Z * z + Y * .62
				_cap(p, .65, ripe)
				_cap(p + X * .21, .41, ripe)
	else:
		for j in 2:
			for i in 9:
				var base := (
					Vector3((i - 4) * .465, .31, (j - .5) * .59) + X * rng.randf_range(-.042, .042)
				)
				_herb(base, kind, id, ripe)


func _leaf(p: Vector3, angle: float, length: float, rise: float, w: float, c: String) -> void:
	var d := X.rotated(Y, angle) * length
	var across := Z.rotated(Y, angle) * w
	var tip := p + d + Y * rise
	var mid := p.lerp(tip, .47) + Y * w
	for sign_z: float in [-1., 1.]:
		var wing := mid + across * sign_z - Y * w * .45
		quad(p, wing, tip, mid, c)
		quad(p, mid, tip, wing, c)


func _espalier(p: Vector3, ripe: RefCounted, burnt: bool) -> void:
	var bark := "522627" if burnt else "633b25"
	var leaf := ["ba3222", "ed5d21", "752027"] if burnt else ["497028", "87a732", "a6b243"]
	beam(p, p + Y * 1.43 - Z * .28, .084, bark, .032, 6)
	for level in 3:
		for side: float in [-1., 1.]:
			var start := p + (Y - Z * .2) * (.37 + level * .37)
			var end := start + X * side * .39 + Y * .24
			beam(start, end, .037, bark, .019, 4)
			for i in 5:
				_leaf(start.lerp(end, i * .25), i * 2.41, .23, .11, .11, leaf[i % 3])
			var a := end - X * side * .12
			beam(a, a - Y * .129, .018, bark, .015, 4)
			ripe.crag(
				a - Y * .23,
				Vector3(.119, .219, .119),
				["be3420", "f05f26", "ffb234"] if burnt else ["a51d29", "d63824", "ff9441"],
				6,
				.48
			)


func _skep(p: Vector3, ripe: RefCounted) -> void:
	for j in 9:
		var r := .52 - .32 * pow(j / 8., 3.)
		beam(
			p + Y * j * .126,
			p + Y * (j + .94) * .126,
			r,
			"ac6526" if j % 2 else "e1a24e",
			r * .969,
			11
		)
	for i in 8:
		var a := X.rotated(Y, i * PI / 4.)
		beam(p + a * .53, p + Y * .82 + a * .426, .025, "694428", .019, 4)
	slab(p + Z * .52 + Y * .24, Vector3(.24, .13, .08), "362422")
	slab(p + Z * .53 + Y * .16, Vector3(.42, .05, .29), WOOD[2])
	for i in 3:
		var q := p + Z * .5 + X * (i - 1) * .19 + Y * .49
		ripe.beam(q, q + Z * .102, .109, "ffb627", .099, 6)


func _cap(p: Vector3, k: float, ripe: RefCounted) -> void:
	beam(p, p + Y * .44 * k, .09 * k, "e1af83", .072 * k, 5)
	ripe.beam(p + Y * .37 * k, p + Y * .49 * k, .34 * k, "f39a4c", .31 * k, 8)
	ripe.beam(p + Y * .49 * k, p + Y * .7 * k, .31 * k, "bb4825", .115 * k, 8)


func _herb(p: Vector3, kind: String, id: String, ripe: RefCounted) -> void:
	var h := rng.randf_range(.52, .97)
	var color := "7dad60"
	if kind == "marsh":
		h *= 1.62
		color = "6f9b77"
	elif kind == "moss":
		h *= 1.46
		color = "59bfab"
	elif id == "vara":
		color = "77a5bd"
	var tip := p + Y * h + X * rng.randf_range(-.1, .1)
	beam(p, tip, .022, color, .013, 4)
	for i in 6:
		var start := p.lerp(tip, i * .113)
		if kind == "marsh":
			_leaf(start, i * 2.4, .19, .62, .053, color)
		else:
			_leaf(start, i * 2.4, .28, .19, .109, color if i % 2 else "416f69")
	if kind == "moss":
		ripe.crag(tip - Y * .09, Vector3(.128, .31, .128), ["da7130", "ffb843", "fff2b3"], 6, .38)
		for i in 4:
			_leaf(tip - Y * .12, i * PI * .5, .15, .14, .062, "84e7c8")
	elif kind == "marsh":
		ripe.beam(tip - Y * .11, tip + Y * .19, .065, "7d4736", .056, 6)
	elif kind == "blossom":
		for i in 6:
			ripe._leaf(tip, i * PI / 3, .198, .105, .071, "e7deff")
		ripe.beam(tip, tip + Y * .098, .081, GOLD, .054, 6)
	else:
		for j in 3:
			ripe.beam(
				tip + Y * j * .079,
				tip + Y * (j + 1) * .078,
				.092 - j * .016,
				"b497e2" if id == "mira" else "cef0ff",
				.042,
				6
			)


func deadfall() -> ArrayMesh:
	var cut := Vector3(.56, .135, .54)
	var end := Vector3(-.69, .091, .12)
	var along := cut.direction_to(end)
	var across := along.cross(Y).normalized()
	beam(cut, end, .159, WOOD[0], .098, 10)
	for i in 9:
		var normal := across.rotated(along, i * .38)
		var start := cut + normal * .147 + along * rng.randf_range(-.045, .06)
		beam(start, end + normal * .088, .024, WOOD[i % 3], .018, 4)
	beam(cut, cut - along * .018, .13, CORD, .126, 10)
	beam(cut - along * .018, cut - along * .026, .089, WOOD[3], .088, 9)
	var joint := cut.lerp(end, .61)
	var fork := joint + Vector3(-.17, .22, .16)
	beam(joint, fork, .081, WOOD[1], .057)
	beam(fork, fork + Vector3(-.21, .11, .04), .057, WOOD[0], .023)
	beam(fork, fork + Y * .06, .045, CORD, .012, 4)
	return finish()


func _foundation(id: String) -> void:
	# Basalt piers over the caldera, pale dry stone under the frost nursery,
	# and old mine sleepers under the inoculated logs.
	if id in ["rook", "vara", "brin"]:
		var stones := (
			["55434b", "463740", "73584f"] if id != "vara" else ["60798b", "8dabb3", "d8e5df"]
		)
		for i in 6:
			var foot := X * (i - 2.5) * .795
			slab(
				foot - Y * .95,
				Vector3(.791, 2.08, 1.81),
				stones[i % 2],
				rng.randf_range(-.021, .021)
			)
			slab(foot + Y * .18, Vector3(.788, .16, 1.77), stones[2], rng.randf_range(-.021, .021))
			if id == "rook":
				for side: float in [-1., 1.]:
					var vent := foot + Z * .91 * side - Y * .05
					slab(vent, Vector3(.49, .31, .051), "311c25")
					for j in 3:
						slab(vent + X * (j - 1) * .116, Vector3(.045, .235, .084), "dc5329")
		return
	if id == "kest":
		for x: float in [-1.55, 0., 1.55]:
			for j in 5:
				slab(Y * .31 + X * x + Z * (j - 2) * .31, Vector3(1.4, .092, .29), WOOD[j % 3 + 1])
		return
	if id == "fenn":
		# Paired shell valves on the front lip filter the nursery water.
		for i in 11:
			var point := X * (i - 5) * .409 + Z * .79
			for tooth in range(-2, 3):
				var v := Y.rotated(Z, tooth * .32)
				beam(point, point + v * .284 + Z * .053, .018, SHELL[2 + i % 2], .055, 4)
		for i in 9:
			var p := Vector3((i - 4) * .47, 1.58, -.71)
			beam(p, p - Y * .59, .016, "d5e3a5", .011, 4)
			beam(p, p - Y * .59 + X * .47, .013, SHELL[2], .011, 4)
		return
	if id == "mira":
		for i in 9:
			var q := X * (i - 4) * .456 + Z * (.275 if i % 2 else -.275)
			beam(q - Y * .67, q + Y * .09, .307, "915139", .309, 7)
			beam(q + Y * .06, q + Y * .35, .308, "c17947", .345, 8)
		return
	for sign_z: float in [-1., 1.]:
		for i: int in [-1, 1]:
			var p := Z * sign_z * .74 + X * 1.12 * i - Y * .28
			beam(p - X * .99 - Y * .36, p + X * .99 + Y * .36, .069, WOOD[1])
			beam(p + X * .99 - Y * .36, p - X * .99 + Y * .36, .069, WOOD[2])
			if id == "sol":
				for j in range(-3, 4):
					beam(p + X * j * .28, p + X * j * .28 + Y * .71, .045, "aa9055", .048, 6)
	if id == "oren":
		for sign_x: float in [-1., 1.]:
			for i in 8:
				var p := X * (2.12 * sign_x) + Z * (i - 4) * .174 + Y * .29
				_leaf(p, PI * .53 * i, .42, .22, .136, "6e9653" if i % 2 else "93bd73")
