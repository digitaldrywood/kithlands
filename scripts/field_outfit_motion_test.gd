extends SceneTree

const CAREERS := preload("field_career_data.gd")
## Fitted equipment on a two-axis grade. Move through a bend, stop, then pivot.
## Run headless with --path godot --script "$PWD/scripts/field_outfit_motion_test.gd".
const ACTOR := preload("res://field_actor.gd")
const SMITH := preload("res://field_ornaments.gd")
const GRADE := Vector3(.143, 0., .121)
const SLOTS := [
	"off_hand",
	"main_hand",
	"head",
	"shoulders",
	"waist",
	"legs",
	"feet",
	"neck",
	"wrists",
	"body",
	"hands",
	"cloak"
]
var failed := false
var max_slide := 0.
var horizontal := 0.
var sole_error := 0.
var pin_gap := 0.
var link_clearance := INF
var hair_clearance := INF
var swim_gap := Vector2(INF, -INF)


func _initialize() -> void:
	call_deferred("_run")


func _check(ok: bool, reason: String) -> void:
	if not ok:
		push_error(reason)
		failed = true


func _run() -> void:
	var roster := CAREERS.roster()
	for h in roster:
		h.starter_armor = h.get("starter_armor", h.armor_type)
	var classes := CAREERS.classes(roster)
	var count := 0
	for hero in roster:
		for path in hero.paths:
			await _trial(hero.id, classes[path])
			count += 1
	print(
		"Outfits ",
		count,
		", peak support displacement ",
		max_slide,
		", horizontal ",
		horizontal,
		", sole error ",
		sole_error,
		", fluke range ",
		swim_gap
	)
	print(
		"Pin gap ",
		pin_gap,
		", minimum link clearance ",
		link_clearance,
		", braid center clearance ",
		hair_clearance
	)
	_check(count == 38, "incomplete roster")
	_check(horizontal < .001, "support slid across grade")
	_check(max_slide < .016 and sole_error < .007, "shoe missed slope")
	_check(swim_gap.x > -.01 and swim_gap.y < .26, "tail adornment missed slope")
	_check(pin_gap < .024 and link_clearance > .004, "neck chain off coat")
	_check(hair_clearance > .013 and hair_clearance < INF, "plait pierced collar")
	quit(int(failed))


func _trial(id: String, card: Dictionary) -> void:
	var a := ACTOR.new()
	root.add_child(a)
	var info := {
		"hero_id": id, "id": "0", "x": 0., "z": 0., "hp": 100, "status": "", "appearance": "000335"
	}
	a.spawn(info, false)
	a.set_process(false)
	var kit := []
	for slot in SLOTS:
		kit.append(
			{
				"equipped": true,
				"slot": slot,
				"role": card.role,
				"level": 10,
				"rarity": "epic",
				"armor_type": card.starter_armor if slot != "neck" else ""
			}
		)
	a.attire.refresh(kit, card.role, card.title, card)
	var bones: Skeleton3D = a.bones
	bones._time = 0.
	bones.footing = func(at: Vector3) -> float: return GRADE.dot(at - a.position)
	var body := a.rig.find_child("Traveler", true, false)
	var chest := _chain(body)
	var tips := _tips(body)
	var planted := {}
	var shoes := {}
	for side in ["L", "R"]:
		var fitted := bones.get_node_or_null("DressSole" + side + "/FittedFeet") as MeshInstance3D
		if fitted:
			_check(fitted.visible and fitted.mesh != null, id + " missing boot")
			shoes[bones.find_bone("Sole" + side)] = fitted.transform * fitted.mesh.get_faces()
		else:
			var fin := body.get_node("Tail/Fluke/FittedFeet") as MeshInstance3D
			_check(fin.visible and fin.mesh != null, id + " missing fin")
			var tail := body.get_node("Tail") as MeshInstance3D
			var cuff := tail.get_node("FittedLegs") as MeshInstance3D
			shoes[bones.find_bone("Tail")] = (
				tail.mesh.get_faces() + cuff.transform * cuff.mesh.get_faces()
			)
			var base_fin := body.get_node("Tail/Fluke") as MeshInstance3D
			shoes[bones.find_bone("Fluke")] = (
				base_fin.mesh.get_faces() + fin.transform * fin.mesh.get_faces()
			)
			break
	var contacts := 0
	for i in 236:
		if i % 4 == 0:
			if i >= 24 and i < 156:
				info.z += .244 * cos(float(i) * .023)
				info.x += .244 * sin(float(i) * .023)
			a.update(info, false, 0., a.position + Vector3.LEFT if i > 190 else null)
		a._process(1. / 60.)
		if i % 4 == 0:
			_hair(bones, chest, tips, body.get_node("Coat").transform.affine_inverse())
			if bones._swimmer:
				var gap := minf(
					_gap(a, bones.find_bone("Fluke"), shoes),
					_gap(a, bones.find_bone("Tail"), shoes)
				)
				swim_gap = Vector2(minf(swim_gap.x, gap), maxf(swim_gap.y, gap))
		for leg in bones._legs:
			if leg.fixed:
				contacts += 1
				var t := bones.global_transform * bones.get_bone_global_pose(leg.foot)
				if planted.has(leg.foot):
					# The test grade moves vertically with the root. Measure
					# motion across the surface separately from total movement.
					var delta: Vector3 = t.origin - planted[leg.foot]
					max_slide = maxf(max_slide, delta.length())
					horizontal = maxf(horizontal, Vector2(delta.x, delta.z).length())
				planted[leg.foot] = t.origin
				if i % 4 == 0:
					sole_error = maxf(sole_error, absf(_gap(a, leg.foot, shoes)))
			else:
				planted.erase(leg.foot)
	_check(bones._swimmer != null or contacts >= 48, id + " missing support steps")
	var harness = a.attire.relics.harness
	var flexible: bool = not bones._legs.is_empty() and card.starter_armor != "Cloth"
	_check(harness._greaves.size() == (2 if flexible else 0), id + " incorrect cuff count")
	if flexible:
		for i in 2:
			bones.set_bone_pose_rotation(bones._legs[i].shin, Quaternion(Vector3.RIGHT, .5 + i))
		await process_frame
		await process_frame
		for pin in harness._greaves:
			var slot: int = pin.get_parent().bone_idx
			var fit := Basis.from_scale(pin.scale)
			var applied: Basis = pin.material_override.get_shader_parameter("knee_bend")
			var desired := Basis(bones.get_bone_pose_rotation(slot).inverse()) * fit
			_check((fit * applied).is_equal_approx(desired), id + " incorrect cuff rotation")
			var colors: PackedColorArray = pin.mesh.surface_get_arrays(0)[Mesh.ARRAY_COLOR]
			var masked := 0
			for color in colors:
				masked += int(color.a < .5)
			_check(masked > 0 and masked < colors.size(), id + " missing cuff mask")
	a.attire.refresh([], card.role, card.title, card)
	_check(not bones.skeleton_updated.is_connected(harness._bend_cuffs), id + " stale cuff update")
	a.free()


func _gap(a: Node3D, bone: int, shoes: Dictionary) -> float:
	var frame: Transform3D = a.bones.global_transform * a.bones.get_bone_global_pose(bone)
	var low := INF
	var vertices: PackedVector3Array = frame * shoes[bone]
	for p in vertices:
		low = minf(low, p.y - GRADE.dot(p - a.position))
	return low


func _chain(body: Node3D) -> TriangleMesh:
	var coat: Mesh = body.get_node("Coat").mesh
	var yoke: Mesh = body.get_node("FittedBody").mesh
	var surface := TriangleMesh.new()
	surface.create_from_faces(coat.get_faces() + yoke.get_faces())
	var chain := SMITH.new()
	chain.fit_chain(coat, yoke)
	var neck: Mesh = body.get_node("FittedNeck").mesh
	var vertices := neck.get_faces()
	for side: float in [-1., 1.]:
		var pin: Vector3 = chain._links[0] * Vector3(side, 1., 1.)
		var nearest := INF
		for v in vertices:
			nearest = minf(nearest, v.distance_to(pin))
		_check(nearest < .001, "neck slot did not use fitted pin")
		for i in 49:
			var p: Vector3 = chain._links[floori(i / 4.)].lerp(
				chain._links[mini(12, floori(i / 4.) + 1)], fmod(i * .25, 1.)
			)
			p.x *= side
			var hit := surface.intersect_segment(p + Vector3.BACK, p + Vector3.FORWARD)
			if hit:
				link_clearance = minf(link_clearance, p.z - hit.position.z)
				if i == 0:
					pin_gap = maxf(pin_gap, p.z - hit.position.z)
			else:
				_check(false, "unsupported chain")
	return surface


func _tips(body: Node3D) -> PackedVector3Array:
	var arr: Array = body.get_node("Cowl/Tresses").mesh.surface_get_arrays(0)
	var tips := PackedVector3Array()
	for side: float in [-1., 1.]:
		var pt := Vector3.ZERO
		var n := 0
		for i in arr[0].size():
			if arr[0][i].x * side > 0 and arr[4][i].x > .986:
				pt += arr[0][i]
				n += 1
		tips.append(pt / n)
	return tips


func _hair(
	bones: Skeleton3D, chest: TriangleMesh, tips: PackedVector3Array, local: Transform3D
) -> void:
	var head := local * bones.get_bone_pose(bones.find_bone("Cowl"))
	for tip in tips:
		var p := head * tip
		var hit := chest.intersect_segment(p + Vector3.BACK, p + Vector3.FORWARD)
		if hit:
			hair_clearance = minf(hair_clearance, p.z - hit.position.z)
