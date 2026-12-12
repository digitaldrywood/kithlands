extends "res://wild_carving.gd"
## First approaches. Two reusable clumps per settlement, plus one span of
## tied watch cords on the river. No new materials or per-frame updates.
const LAND := preload("res://homeland_terrain.gd")


func dress(region: Node3D, id: String, chapter: Dictionary, shore: PackedVector2Array) -> void:
	var mill := id == "alden"
	var square := Vector2.ZERO
	var crossing := Vector2.ZERO
	for room in chapter.rooms:
		var rect: Rect2 = room.rect
		if room.key == "refuge":
			square = rect.get_center()
		if room.key == "path_0":
			crossing = rect.get_center()
	if square == Vector2.ZERO or crossing == Vector2.ZERO:
		return
	var forward := square.direction_to(crossing)
	var across := forward.orthogonal()
	var groups := [[], []]
	var shortcuts: Array[Rect2] = []
	for room in chapter.rooms:
		if room.key.begins_with("cut_"):
			shortcuts.append(room.rect.grow(.14))
	for side: float in [-1., 1.]:
		# Taper each drift away from its crest. Keep the bridge fittings and
		# first two metres of the path visible even at the closest zoom.
		for i in 23:
			var t := (i + rng.randf()) / 23.
			var p := crossing + forward * lerpf(-6., 6., t)
			p += across * side * rng.randf_range(3.07, 3.89)
			var crest := .5 + .5 * sin(16. * t + side)
			var height := lerpf(.72, 1.35, crest) * rng.randf_range(.8, 1.14)
			var kind := int(rng.randf() < (.37 if mill else smoothstep(.36, .84, t)))
			if _clear(p, shortcuts):
				_plant(groups[kind], p - chapter.center, shore, height)
		# Return along the edges of the forecourt, leaving the house doors,
		# work tables, guide's mark and the central parade ground clear.
		for i in 13:
			var along := rng.randf_range(-1.6, 3.45)
			var p := square + forward * along + across * side * rng.randf_range(4.1, 5.35)
			if mill and side > 0. and along < 1.8:
				continue
			if (not mill and along < .55) or not _clear(p, shortcuts):
				continue
			_plant(groups[int(i % 4 == 0)], p - chapter.center, shore, rng.randf_range(.42, .82))
	for kind in 2:
		var model: RefCounted = get_script().new(id + str(kind))
		model._clump(mill, kind == 1)
		var batch := MultiMesh.new()
		batch.transform_format = MultiMesh.TRANSFORM_3D
		batch.mesh = model.finish()
		batch.instance_count = groups[kind].size()
		for i in batch.instance_count:
			batch.set_instance_transform(i, groups[kind][i])
		var patch := MultiMeshInstance3D.new()
		patch.name = ("FloodReeds" if mill else "BriarBells") + str(kind)
		patch.multimesh = batch
		patch.material_override = region.materials.Plant
		patch.position = Vector3(chapter.center.x, 0., chapter.center.y)
		patch.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
		patch.visibility_range_end = 33.
		region._scenery(patch)
	if mill:
		# The towpath has a navigable fork beneath the cord. Hang the far
		# end from the existing hoist instead of driving posts into the fork.
		var passage := preload("res://homeland_passage.gd")
		var frame := passage.site(chapter.rooms)
		var post := square + forward * 7.22 + across * 6.96
		if frame == Transform2D.IDENTITY or not _clear(post, shortcuts):
			return
		var hoist := frame.origin + across * passage.HALF
		_watch(post - chapter.center, hoist - chapter.center, shore)
		var cord := MeshInstance3D.new()
		cord.name = "WatchCord"
		cord.mesh = finish()
		cord.material_override = region.materials.Rock
		cord.position = Vector3(chapter.center.x, 0., chapter.center.y)
		cord.visibility_range_end = 30.
		region._scenery(cord)


func _clear(point: Vector2, lanes: Array[Rect2]) -> bool:
	for lane in lanes:
		if lane.has_point(point):
			return false
	return true


func _plant(group: Array, local: Vector2, shore: PackedVector2Array, height: float) -> void:
	var p := Vector3(local.x, LAND.height_at(local, shore) - .04, local.y)
	var axes := Basis(Y, rng.randf() * TAU).scaled(Vector3(1., height, 1.))
	group.append(Transform3D(axes, p))


func _clump(mill: bool, faded: bool) -> void:
	var leaf := "829146" if mill else "4e9266"
	if faded:
		leaf = "dbaa5c" if mill else "844346"
	for i in 14:
		var radial := X.rotated(Y, 2.4 * i)
		var width := radial.cross(Y) * (.028 if mill else .086)
		var h := rng.randf_range(.45, .96) * (1. if mill else .64)
		var root := radial * rng.randf_range(.01, .13)
		var joint := root + radial * .14 + Y * h * .64
		var bend := joint + radial * .15 + Y * h * .21
		var tip := bend + radial * .16 - Y * rng.randf_range(-.04, .19)
		quad(root, joint - width, joint + width, root, "42523a")
		quad(joint + width, joint - width, bend - width * .7, bend + width * .7, leaf)
		quad(bend + width * .7, bend - width * .7, tip, bend + width * .7, leaf)
	for i in 3:
		var out := X.rotated(Y, 2.4 * i)
		var base := out * .08
		var top := out * .25 + Y * (1.06 - i * .17)
		if faded and not mill:
			top *= .88
			var crook := top + out * .27 + Y * .17
			var curl := crook + out * .12 - Y * .09
			beam(base, top, .042, "44253b", .023, 4)
			beam(top, crook, .023, "572340", .019, 4)
			beam(crook, curl, .019, "743352", .002, 4)
			beam(top.lerp(crook, .45), top + Y * .19, .024, "6c2745", .001, 3)
		else:
			beam(base, top, .016, "758346", .011, 3)
		if mill:
			var plume := top + Y * .19 + out * .12
			for j in 7:
				var axis := X.rotated(Y, j * 2.4)
				var p := top.lerp(plume, float(j) / 7.)
				var edge := p + axis * .052 + Y * .054 + out * .04
				var half := axis.cross(Y) * .032
				quad(p, edge - half, edge + Y * .094 + out * .04, edge + half, "e3ba78")
		else:
			for j in 5:
				var axis := X.rotated(Y, j * 2.4)
				var p := top.lerp(base, j * .07)
				var lip := p + axis * .111 - Y * (.108 if faded else .032)
				var half := axis.cross(Y) * .064
				var color: String = "bd5b57" if faded else ["edb7ff", "be77df", "8651bf"][j >> 1]
				var crown := lip + axis * .019 + Y * .042
				var ridge := p.lerp(crown, .56) + Y * .021
				quad(p, lip - half, crown, ridge, color)
				quad(p, ridge, crown, lip + half, color)
				quad(p, lip + half, lip - Y * .052, lip - half, "793459" if faded else "7639aa")
				var heart := lip + axis * .029
				var edge := half * .51
				quad(lip - edge, heart + Y * .027, lip + edge, heart - Y * .022, "ffce6b")


func _watch(start: Vector2, end: Vector2, shore: PackedVector2Array) -> void:
	var a := Vector3(start.x, LAND.height_at(start, shore) + 3.65, start.y)
	var b := Vector3(end.x, 3.37, end.y)
	beam(a - Y * 4.13, a + Y * .19, .116, "62402d", .078)
	for band: float in [-.08, -.01, .06]:
		beam(a + Y * band, a + Y * (band + .056), .094, "d6ad73")
	beam(a + Y * .18, a + Y * .37, .102, "be8840", .01)
	var axis := a.direction_to(b)
	var prev := a
	for i in range(1, 15):
		var t := float(i) / 14.
		var p := a.lerp(b, t) - Y * (.59 * sin(PI * t))
		beam(prev, p, .028, "edd093", .028, 5)
		prev = p
		if i == 14 or i == 6:
			continue
		var dye: String = ["b34329", "357aa5", "32637e", "ffca68"][rng.randi_range(0, 3)]
		beam(p - axis * .065, p + axis * .065, .062, dye, .071, 6)
		var fold := p + Z * .064 - Y * .18
		var tail := fold + X * rng.randf_range(.03, .17) - Y * rng.randf_range(.095, .35)
		var w := axis * rng.randf_range(.09, .118)
		var twist := w.rotated(Y, rng.randf_range(-.7, .58))
		var hem := twist.rotated(Y, -.48)
		var band := fold.lerp(tail, .67)
		var trim := band.lerp(tail, .33)
		for side: float in [-1., 1.]:
			var ridge := fold + Z * .027
			var root := p + w * side * .63
			quad(p, root, fold + twist * side, ridge, dye)
			quad(ridge, fold + twist * side, band + hem * side, band, dye)
			quad(band, band + hem * side, trim + hem * side, trim, "ffdc8f")
			quad(trim, trim + hem * side, tail + hem * side - Y * .058, tail, dye)
