extends "res://wild_carving.gd"
## The orchard dries its harvest over a buried kiln. A firebrick wheel and
## three cool flagstone aprons join the actual bridge ends. The bronze grilles,
## seed mosaic and stonework are flush with the server's walking plane.
const PAVERS := ["52515b", "564a50", "454553", "4d4c55", "504547"]
const HEARTH := ["854a35", "713a30", "663a36", "91523b", "774437"]
const RIM := "b67946"
const BRASS := "dfa85a"
const IRON := "312733"
const COAL := "241d28"
const EDGE := 4.38
const NURSERY_SCALE := .64
const VENT_RADIUS := 3.39
# Nest the planter between two bronze seeds. Leave the action point
# at the hub free for the hero and the selection ring.
const BLOOM_OFFSET := Vector3(1.16, 0., -.48)
var fire: RefCounted


static func pave(region: Node3D, chapter: Dictionary) -> void:
	for room in chapter.rooms:
		if room.key not in ["room_2", "refuge"]:
			continue
		var court := new("seeds-" + room.key)
		court._build(region, room.rect.get_center(), chapter.rooms, room.key == "refuge")


func _build(region: Node3D, place: Vector2, rooms: Array, small: bool) -> void:
	fire = preload("res://wild_carving.gd").new("embers")
	# Preserve the nursery's baskets and irrigation furrows. Its smaller
	# seal leads to the first bridge, then repeats at the full-size kiln.
	var scale := NURSERY_SCALE if small else 1.
	# The nursery's original irrigation inlay reaches 10 mm above grade.
	# Bed the new cap above it to avoid glittering slivers on the copper.
	var mid := Vector3(place.x, .014 if small else 0., place.y)
	for room in rooms:
		var lane: Rect2 = room.rect
		if not room.key.begins_with("path_") or not lane.grow(.01).has_point(place):
			continue
		var offset := lane.get_center() - place
		var sections := ceilf((maxf(lane.size.x, lane.size.y) - 14.) / 3.)
		var end := offset.length() - sections * 1.5
		var u := Vector3(offset.x, 0., offset.y).normalized()
		_apron(u, end, scale)
		if not small and u.x:
			# Pair the existing stone shoulders with orchard seed lamps.
			for side: float in [-1., 1.]:
				var stem := u * 8.12 + Z * 3.21 * side
				var world := place + Vector2(stem.x, stem.z)
				if region.distance_to_floor(world, rooms) >= .67:
					_lantern(stem)
		elif not small and u.z < 0.:
			_north_landing(region, place, rooms, lane.size.y)
	_wheel(scale)
	if not small:
		_coal_bed()
		_leaf_drifts()
		var moths := preload("res://ash_silk.gd").new()
		moths.position = mid + BLOOM_OFFSET
		region._scenery(moths)
		region.silkmoths = moths
	var paving := MeshInstance3D.new()
	paving.name = "OrchardKiln"
	paving.mesh = finish()
	paving.material_override = region.materials.NurseryPaving if small else region.materials.KilnPaving
	paving.position = mid
	paving.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
	paving.visibility_range_end = 36.
	region._scenery(paving)
	var glow := StandardMaterial3D.new()
	glow.albedo_color = Color("a5380c")
	glow.emission_enabled = true
	glow.emission = Color("ff6019")
	glow.emission_energy_multiplier = 2.24
	var slots := MeshInstance3D.new()
	slots.name = "KilnHeat"
	slots.mesh = fire.finish()
	slots.material_override = glow
	slots.position = mid
	slots.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
	slots.visibility_range_end = 28.
	region._scenery(slots)
	if not small:
		for s: float in [-1., 1.]:
			region.lamp(place.x + 2.46 * s, place.y - 2.46, Color("ff7329"), 1.26, .53)


# Store a finish per face in the opaque vertex alpha. Keep basalt at 1.
# The region shader reads the same channel for fired clay, iron and bronze.
func quad(a: Vector3, b: Vector3, c: Vector3, d: Vector3, color: String) -> void:
	var start := _paint.size()
	super.quad(a, b, c, d, color)
	var finish_id := 1.
	if color == BRASS or color == RIM:
		finish_id = .25
	elif color == IRON:
		finish_id = .5
	elif color in HEARTH:
		finish_id = .75
	if finish_id < 1.:
		for i in range(start, _paint.size()):
			_paint[i].a = finish_id


func _ray(a: float) -> Vector3:
	return Vector3(cos(a), 0., sin(a))


func _ring(radius: float, edge: float, high: float, paint_key: String, count := 96) -> void:
	for i in count:
		var u := _ray(TAU * i / count)
		var v := _ray(TAU * (i + 1) / count)
		var p := Y * high
		var start := _points.size()
		quad(p + u * radius, p + u * edge, p + v * edge, p + v * radius, paint_key)
		if paint_key == RIM:
			# A rolled lip catches a moving highlight along both sides.
			_normals[start] = (Y - .48 * u).normalized()
			_normals[start + 1] = (Y + .48 * u).normalized()
			_normals[start + 2] = (Y + .48 * v).normalized()
			_normals[start + 3] = (Y - .48 * v).normalized()


func _fan(radius: float, edge: float, count: int, colors: Array, phase := 0.) -> void:
	# Each voussoir has its own chipped edge and a recessed mortar line.
	for i in count:
		var u := _ray(TAU * (i + phase) / count + .003)
		var v := _ray(TAU * (i + 1 + phase) / count - .003)
		_stone(u * radius, u * edge, v * edge, v * radius, colors[rng.randi() % colors.size()])


func _stone(a: Vector3, b: Vector3, c: Vector3, d: Vector3, tint: String) -> void:
	var middle := (a + b + c + d) * .25
	var corners := [a, b, c, d]
	var cap := PackedVector3Array()
	for point: Vector3 in corners:
		cap.append(point.lerp(middle, rng.randf_range(.046, .094)) + Y * .006)
	for i in 4:
		quad(corners[i - 1], corners[i], cap[i], cap[i - 1], tint)
		# Soot collects in the bevel where the stones meet.
		for j in range(_paint.size() - 4, _paint.size() - 2):
			_paint[j] = _paint[j].darkened(.48)
	quad(cap[0], cap[1], cap[2], cap[3], tint)


func _apron(u: Vector3, end: float, scale: float) -> void:
	var v := u.cross(Y)
	var rows := 5 if scale < 1. else 3
	var radius := EDGE * scale
	# Splay the basalt courses to meet the wheel. Stagger interior joints
	# without shifting the actual boundaries of the causeway or its sill.
	for i in rows:
		for j in range(-2, 3):
			var tile := PackedVector3Array()
			for offset: Vector2 in [Vector2.ZERO, Vector2.RIGHT, Vector2.ONE, Vector2.DOWN]:
				var boundary := i + int(offset.x)
				var t := float(boundary) / rows
				var x := j + offset.y - .5
				if absf(x) < 2.:
					x += .064 if boundary % 2 else -.064
				var side := x * lerpf(.84 if scale < 1. else 1.14, 1., t)
				var near := sqrt(maxf(.0, radius * radius - side * side))
				tile.append(u * lerpf(near, end, t) + v * side)
			_stone(tile[0], tile[1], tile[2], tile[3], PAVERS[rng.randi() % PAVERS.size()])
	# Set the bridge into a transverse iron sill with brass anchors.
	var saved := rng.state
	_sill(u, end)
	rng.state = saved
	for side: float in [-1., 1.]:
		var x := 2.42 * (.84 if scale < 1. else 1.14)
		var p := u * sqrt(radius * radius - x * x) + v * x * side + Y * .009
		var q := u * end + v * 2.42 * side + Y * .009
		var w := v * .042
		quad(p - w, q - w, q + w, p + w, RIM)
		_road_drift(p, q, v * side)


func _sill(u: Vector3, end: float) -> void:
	var v := u.cross(Y)
	var sill := u * (end - .137) + Y * .012
	var lip := u * .135
	var ext := v * 2.5
	quad(sill - lip - ext, sill + lip - ext, sill + lip + ext, sill - lip + ext, COAL)
	for slot in range(-4, 5):
		var center := sill + v * slot * .55 + Y * .004
		var half := v * .266
		var edge := u * .116
		quad(center - edge - half, center + edge - half, center + edge + half, center - edge + half, IRON)
		var reach := .48 if slot % 2 == 0 else .29
		var neck := center - u * .105 + Y * .002
		var toe := neck - u * reach - Y * .007
		var wide := v * .123
		var narrow := v * .072
		quad(toe - narrow, neck - wide, neck + wide, toe + narrow, RIM)
		quad(toe - narrow, toe + narrow, toe - u * .082, toe - narrow, BRASS)
		var pin := toe.lerp(neck, .39) + Y * .003
		quad(pin - u * .064, pin - v * .061, pin + u * .064, pin + v * .061, IRON)
		for side: float in [-1., 1.]:
			var key := center + v * side * .162 + Y * .003
			quad(key - u * .075, key - v * .052, key + u * .075, key + v * .052, BRASS)


func _road_drift(p: Vector3, q: Vector3, outside: Vector3) -> void:
	var state := rng.state
	for patch in 2:
		var center := rng.randf_range(.16, .36) + patch * .45
		for i in rng.randi_range(9, 16):
			var t := clampf(rng.randfn(center, .084), .1, .91)
			var base := p.lerp(q, t) - Y * .009
			if i % 3:
				_fallen_leaf(base + outside * clampf(rng.randfn(-.04, .19), -.46, .32), i)
			else:
				var chip := base + outside * rng.randf_range(.14, .39) - Y * .013
				var axis := _ray(rng.randf_range(0., TAU)) * rng.randf_range(.065, .16)
				var side := axis.cross(Y) * rng.randf_range(.48, .88)
				var peak := chip + Y * rng.randf_range(.055, .097)
				quad(chip - side, chip + axis, peak, chip - side, "443137")
				quad(chip + axis, chip + side, peak, chip + axis, IRON)
				quad(chip + side, chip - axis, peak, chip + side, "674138")
				quad(chip - axis, chip - side, peak, chip - axis, COAL)
	rng.state = state


func _wheel(s: float) -> void:
	# Quiet inner disk leaves a party's selection ring and cast tells clear.
	_ring(0., EDGE * s, -.005, COAL)
	_fan(.08 * s, 1.18 * s, 12, PAVERS)
	_fan(1.19 * s, 2.31 * s, 24, HEARTH)
	_fan(2.35 * s, 2.94 * s, 32, PAVERS, .5)
	_fan(2.97 * s, 3.85 * s, 40, PAVERS)
	_fan(3.88 * s, 4.36 * s, 48, HEARTH, .5)
	for r: float in [1.15, 2.29, 2.92, 3.83, 4.31]:
		_ring(r * s, (r + .068) * s, .009, RIM)
	for i in 8:
		var u := _ray(i * PI * .25)
		var v := u.cross(Y)
		var p := u * 1.28 * s + Y * .011
		var q := p + (u * .46 - v * .21) * s
		var r := p + (u * .93 + v * .12) * s
		var tip := p + (u * .40 + v * .24) * s
		var rib := p + u * .44 * s
		quad(rib, p, q, r, BRASS)
		quad(rib, r, tip, p, RIM)
		# Narrow turning leaves flank each copper seed.
		for side: float in [-1., 1.]:
			var a := p + (u * .24 + v * side * .27) * s
			var b := p + (u * .55 + v * side * .41) * s
			var c := p + (u * .86 + v * side * .61) * s
			quad(a, b - v * .091 * s, c, b + v * .094 * s, RIM)
		if i % 2:
			_grate(u, v, s)


# The Last Bloom takes root in a pocket of clinker inside the iron wheel.
# Keep even the raised rim below the foot markers. Both materials are part
# of the existing kiln batches, including the scattered live coals.
func _coal_bed() -> void:
	var origin := BLOOM_OFFSET
	for i in 32:
		var a := _ray(TAU * i / 32.)
		var b := _ray(TAU * (i + 1) / 32.)
		var base := origin + Y * .015
		var left := base + a * .61
		var right := base + b * .61
		quad(base, left, right, base, "211822")
		var u := base + a * .66 + Y * .041
		var v := base + b * .66 + Y * .041
		quad(left, u, v, right, IRON)
		var x := u + a * .068
		var y := v + b * .068
		quad(u, x, y, v, BRASS)
		var r := _bloom_lobe(i)
		var s := _bloom_lobe(i + 1)
		var foot_a := base + a * (r + .045)
		var foot_b := base + b * (s + .045)
		var petal_a := base + a * r + Y * .025
		var petal_b := base + b * s + Y * .025
		quad(x, petal_a, petal_b, y, IRON)
		var state := rng.state
		quad(petal_a, foot_a, foot_b, petal_b, RIM)
		var leaf := i % 4
		if leaf == 1 or leaf == 2:
			var root := x if leaf == 2 else y
			var tip := petal_a if leaf == 2 else petal_b
			var ridge := root.lerp(tip, .46) + Y * .007
			var wing := x.lerp(petal_a, .46) if leaf == 1 else y.lerp(petal_b, .46)
			var edge := ridge.lerp(wing, .56) + Y * .002
			var lift := Y * .003
			if leaf == 1:
				quad(edge, tip + lift, ridge, root + lift, RIM)
			else:
				quad(edge, root + lift, ridge, tip + lift, BRASS)
		rng.state = state
	# A golden-angle scatter avoids rows of identical clinker chips.
	for i in 67:
		var dir := _ray(i * 2.39996)
		var middle := origin + dir * sqrt(i / 67.) * .55 + Y * .016
		var side := dir.cross(Y) * rng.randf_range(.035, .081)
		var end := dir * rng.randf_range(.042, .087)
		var tip := middle + Y * rng.randf_range(.014, .041)
		var tone: String = ["503436", "372733", "6c4134", "382732"][i % 4]
		quad(middle - side, middle + end, tip, middle - side, tone)
		quad(middle + side, middle - end, tip, middle + side, IRON)
		quad(middle - end, middle - side, tip, middle - end, COAL)
		if i % 6 == 1:
			fire.quad(middle + end, middle + side, tip, middle + end, BRASS)
		else:
			quad(middle + end, middle + side, tip, middle + end, tone)


func _bloom_lobe(index: int) -> float:
	return .79 + .14 * sin(PI * .25 * (index % 4))


func _leaf_drifts() -> void:
	for corner in 4:
		var grate := _ray(PI * (.25 + corner * .5))
		var outward := grate.rotated(Y, rng.randf_range(.26, .41))
		var tangent := outward.cross(Y)
		for i in rng.randi_range(14, 26):
			var along := rng.randfn(0., .46)
			var radius := 4.09 - absf(rng.randfn(0., .45))
			var base := outward * radius + tangent * along
			if base.length() > 4.31 or base.length() < 2.74:
				continue
			if absf(base.dot(grate) - VENT_RADIUS) < .53 and absf(base.dot(grate.cross(Y))) < .92:
				continue
			_fallen_leaf(base, i)


func _fallen_leaf(base: Vector3, i: int) -> void:
	var axis := _ray(.64 + rng.randfn(0., .76)) * rng.randf_range(.085, .155)
	var side := axis.cross(Y) * rng.randf_range(.32, .54)
	var shade := base + Y * .012
	var start := shade - axis * .7
	var tip := shade + axis
	quad(start, shade - side, tip, shade + side, COAL)
	var mid := shade + Y * rng.randf_range(.018, .034)
	var point := tip + Y * rng.randf_range(.01, .031)
	var left := shade - side + Y * .006
	var right := shade + side + Y * .005
	var tint: String = ["b54d21", "af3022", "d28126", "803521", "812622"][i % 5]
	start += Y * .005
	quad(start, left, mid, start, tint)
	quad(mid, left, point, mid, tint)
	quad(start, mid, right, start, tint)
	quad(mid, point, right, mid, tint)


func _grate(u: Vector3, v: Vector3, s: float) -> void:
	var p := u * VENT_RADIUS * s + Y * .011
	var x := u * .34 * s
	var z := v * .71 * s
	var dx := x * 1.08
	var dz := z * 1.045
	var b := p - Y * .002
	quad(b - dx - dz, b + dx - dz, b + dx + dz, b - dx + dz, COAL)
	quad(p - x - z, p + x - z, p + x + z, p - x + z, IRON)
	var seed := rng.state
	for sign_x: float in [-1., 1.]:
		var rail := p + x * sign_x + Y * .016
		var bevel := u * .032 * s
		quad(rail - dz - bevel, rail - dz + bevel, rail + dz + bevel, rail + dz - bevel, RIM)
		for sign_z: float in [-1., 1.]:
			var bolt := rail + z * .91 * sign_z
			var crown := bolt + Y * .023
			for face in 6:
				var a := bolt + _ray(face * TAU / 6.) * (.047 * s)
				var next := bolt + _ray((face + 1) * TAU / 6.) * (.047 * s)
				quad(crown, a, next, crown, BRASS)
	for i in range(-2, 4):
		var rib := p + v * ((i - .5) * .226 - .028) * s + Y * .008
		var w := v * .018 * s
		var crown := rib + Y * .024
		quad(rib - x - w, rib + x - w, crown + x, crown - x, IRON)
		quad(crown - x, crown + x, rib + x + w, rib - x + w, IRON)
	rng.state = seed
	# Heat escapes through paired, pointed vents like the veins of an
	# orchard leaf. Leave the iron midrib solid, even at the widest pair.
	for i in range(-2, 3):
		var c := p + v * i * .226 * s + Y * .002
		for side: float in [-1., 1.]:
			var base := c + x * side * .12 - z * .08
			var tip := c + x * side * (.86 - absf(i) * .12) + z * .14
			var mid := base.lerp(tip, .44)
			var w := v * .052 * s
			fire.quad(base, mid - w * side, tip, mid + w * side, BRASS)


func _north_landing(region: Node3D, place: Vector2, rooms: Array, length: float) -> void:
	var stone_state := rng.state
	var heat_state: int = fire.rng.state
	for side: float in [-1., 1.]:
		var stem := Vector3(3.21 * side, 0., 8.12 - length)
		var world := place + Vector2(stem.x, stem.z)
		if region.distance_to_floor(world, rooms) >= .67:
			_lantern(stem, true)
			region.lamp(world.x, world.y, Color("ff913e"), 2.4, 1.29)
	rng.state = stone_state
	fire.rng.state = heat_state


func _lantern(at: Vector3, low := false) -> void:
	var foot := at + Y * .78
	var cup := at + Y * (.95 if low else 1.4)
	var rim := cup + Y * .24
	var throat := cup + Y * .62
	beam(foot, cup, .166, IRON, .115, 8)
	beam(foot, foot + Y * .112, .228, RIM, .184, 8)
	beam(cup - Y * .125, cup, .151, BRASS, .23, 8)
	beam(cup, cup + Y * .086, .261, IRON, .244, 8)
	fire.beam(cup + Y * .074, rim, .183, BRASS, .228, 8)
	fire.beam(rim, throat, .228, BRASS, .022, 8)
	for i in 6:
		var u := _ray(i * TAU / 6.)
		var knuckle := rim + u * .25
		beam(cup + u * .212, knuckle, .035, RIM, .035, 4)
		beam(knuckle, throat + u * .054, .036, IRON, .018, 4)
	beam(throat - Y * .077, throat + Y * .11, .113, BRASS, .01, 7)
