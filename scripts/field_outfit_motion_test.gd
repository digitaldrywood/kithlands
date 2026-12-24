extends SceneTree

const CAREERS := preload("field_career_data.gd")
## Fitted equipment on a two-axis grade. Move through a bend, stop, then pivot.
## Run headless with --path godot --script "$PWD/scripts/field_outfit_motion_test.gd".
const ACTOR := preload("res://field_actor.gd")
const SMITH := preload("res://field_ornaments.gd")
const GRADE := Vector3(.143, 0., .121)
var failed := false
var max_slide := 0.
var horizontal := 0.
var sole_error := 0.
var pin_gap := 0.
var link_clearance := INF
var hair_clearance := INF
var swim_gap := Vector2(INF, -INF)
var boot_widths := Vector2(INF, -INF)


func _initialize() -> void:
	call_deferred("_run")


func _check(ok: bool, reason: String) -> void:
	if not ok:
		push_error(reason)
		failed = true


func _facades() -> void:
	var hall := Node3D.new()
	var shop := Node3D.new()
	root.add_child(hall)
	root.add_child(shop)
	hall.position = Vector3(134., 0., -56.)
	shop.position = Vector3(-180., 0., 204.)
	shop.rotation.y = PI / 2.
	for building in [hall, shop]:
		for point in [Vector3(2.82, 0., 4.23), Vector3(-2.4, 0., 3.17), Vector3(0., 0., -4.5), Vector3(-4.71, 0., 0.), Vector3(3.6, 0., .7)]:
			_check(ACTOR.facade_stow(building.to_global(point), hall, shop), "Missed wall at " + str(point))
		for point in [Vector3.ZERO, Vector3(.92, 0., 3.75), Vector3(-.9, 0., 4.12), Vector3(2.82, 0., 5.8)]:
			_check(not ACTOR.facade_stow(building.to_global(point), hall, shop), "Blocked clear floor at " + str(point))
	var at := hall.to_global(Vector3(2.82, 0., 4.23))
	hall.free()
	shop.free()
	_check(not ACTOR.facade_stow(at, hall, shop), "Kept an unloaded facade")


func _run() -> void:
	_facades()
	if "--facades" in OS.get_cmdline_user_args():
		print("Checked hall, rotated shop and door clearance")
		quit(int(failed))
		return
	var roster := CAREERS.roster()
	for h in roster:
		h.starter_armor = h.get("starter_armor", h.armor_type)
	var classes := CAREERS.classes(roster)
	if "--gaits" in OS.get_cmdline_user_args():
		_check_gaits(roster, classes)
		quit(int(failed))
		return
	if "--rest" in OS.get_cmdline_user_args():
		_check_rest(roster, classes)
		quit(int(failed))
		return
	var jumps := {}
	if "--terrain" in OS.get_cmdline_user_args():
		var folder := ProjectSettings.globalize_path(CAREERS.SHARED)
		var data = JSON.parse_string(FileAccess.get_file_as_string(folder.path_join("field_origins.json")))
		for story in data.stories:
			jumps[story.id] = story.jump
	var rigs_only := "--rigs" in OS.get_cmdline_user_args()
	var count := 0
	for hero in roster:
		for path in hero.paths:
			if rigs_only:
				await _trial(hero.id, classes[path], {}, false, true)
			elif jumps.is_empty():
				await _trial(hero.id, classes[path])
			else:
				for reverse in [false, true]:
					await _trial(hero.id, classes[path], jumps[hero.id], reverse)
			count += 1
		if rigs_only:
			print(hero.id, " ", hero.paths.size(), " classes, ", 9 if hero.id == "fenn" else 13, " bones per rig")
	if rigs_only or jumps.is_empty():
		_check(boot_widths.x < .99 and boot_widths.y > 1.01, "missing narrow or wide fitted boots")
	if rigs_only or not jumps.is_empty():
		_check(count == 38, "incomplete roster")
		quit(int(failed))
		return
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


func _check_gaits(roster: Array, classes: Dictionary) -> void:
	for hz: int in [30, 60, 120]:
		for speed: float in [2.2, 4.6]:
			var recorded := {}
			for hero in roster:
				if hero.id == "fenn":
					continue
				for path in hero.paths:
					var actor := ACTOR.new()
					root.add_child(actor)
					actor.set_process(false)
					var packet := {"hero_id": hero.id, "id": "0", "x": 0., "z": 0., "hp": 100}
					actor.spawn(packet, false)
					var card: Dictionary = classes[path]
					actor.attire.refresh([], card.role, card.title, card)
					var bones = actor.bones
					bones._time = 0.
					var peaks := Vector2.ZERO
					for tick in 3 * hz:
						if tick % (hz / 10) == 0:
							if tick < hz * 2:
								packet.x += speed * .1
							actor.update(packet, true, 0., null)
						actor._process(1. / hz)
						if tick >= hz and tick < 2 * hz:
							var torso: Transform3D = bones.get_bone_global_pose(bones._ids.Traveler)
							var hip: Vector3 = torso * (Vector3.UP * bones._hip)
							peaks.x = maxf(peaks.x, absf(torso.basis.get_euler().y))
							peaks.y = maxf(peaks.y, absf(hip.x))
					var label := "%s %s %d Hz %.1f m/s" % [hero.id, path, hz, speed]
					_check(actor.motion < .002 and actor.position.distance_to(actor.goal) < .001, label + " did not stop")
					_check(bones.career == card.title, label + " lost career")
					if not recorded.has(path):
						recorded[path] = {}
					for other in recorded[path]:
						var diff: Vector2 = (peaks - recorded[path][other]).abs()
						_check(diff.x > .009 or diff.y > .004, label + " same gait as " + other)
					recorded[path][hero.id] = peaks
					print(label, " yaw and hip ", peaks)
					actor.free()


func _check_rest(roster: Array, classes: Dictionary) -> void:
	var bearings := {}
	var count := 0
	for hero in roster:
		for path in hero.paths:
			var a := ACTOR.new()
			root.add_child(a)
			a.spawn({"hero_id": hero.id, "id": "0", "x": 0., "z": 0., "hp": 100, "status": ""}, false)
			a.set_process(false)
			var card: Dictionary = classes[path]
			a.attire.refresh([], card.role, card.title, card)
			var bones = a.bones
			bones.career = card.title
			var label := "%s %s" % [hero.id, card.title]
			for hz: int in [30, 60, 120]:
				var dt := 1. / hz
				for tick in hz:
					bones.animate(dt, 0., 0., false, false, true)
				bones._time = -dt
				bones._transfer = 0.
				if bones._swimmer:
					bones._swimmer.cycle = TAU - dt * 2.9
				bones.animate(dt, 0., 0., false, false, true)
				var torso: Vector3 = bones.get_bone_pose_rotation(bones._ids.Traveler).get_euler()
				var bearing: Vector3 = torso - bones._style.stance
				_check(bearing.length() < .09, label + " excessive lean")
				if not bearings.has(hero.id):
					for other in bearings:
						_check(bearing.distance_to(bearings[other]) > .018, label + " same posture as " + other)
					bearings[hero.id] = bearing
					print(hero.id, " rest offset ", bearing)
				_check(bearing.distance_to(bearings[hero.id]) < .001, label + " inconsistent rest posture")
				for tick in ceili(.25 * hz):
					bones.animate(dt, 1., 0., false, false, true)
				_check(is_zero_approx(bones._at_ease), label + " kept idle stance in motion")
			a.free()
			count += 1
	_check(count == 38 and bearings.size() == 9, "incomplete starting poses")


func _check_grip(a: ACTOR, label: String) -> void:
	var weapon: MeshInstance3D = a.attire.relics.hand
	var wrist := weapon.get_parent() as MeshInstance3D
	var grip := wrist.get_node_or_null(wrist.skeleton) as Skeleton3D
	if not grip or not wrist.skin or wrist.skin.get_bind_count() != 2:
		_check(false, label + " missing grip skin")
		return
	var palm := grip.get_bone_global_pose(1) * wrist.skin.get_bind_pose(1)
	_check((palm * weapon.position).distance_to(weapon.position) < .0001, label + " moved grip center")
	var moving := 0
	var fixed := 0
	for surface in wrist.mesh.get_surface_count():
		var data := wrist.mesh.surface_get_arrays(surface)
		var vertices: PackedVector3Array = data[Mesh.ARRAY_VERTEX]
		var weights: PackedFloat32Array = data[Mesh.ARRAY_WEIGHTS]
		var indices: PackedInt32Array = data[Mesh.ARRAY_BONES]
		for i in vertices.size():
			var weight := weights[4 * i + 1]
			if vertices[i].y < -.31 and weight > .999 and indices[4 * i + 1] == 1:
				moving += 1
			if vertices[i].y > -.15 and weights[4 * i] > .999 and indices[4 * i] == 0:
				fixed += 1
	_check(moving > 40 and fixed > 8, label + " missing finger or forearm weights")
	for attachment in a.attire.relics.harness._fingers:
		var rest: Transform3D = a.attire.relics.harness._fingers[attachment]
		_check(attachment.transform.is_equal_approx(palm * rest), label + " detached " + str(attachment.name))


func _check_rig(a: ACTOR, label: String, swimmer: bool) -> void:
	var bones: Skeleton3D = a.bones
	var parents := {"Traveler": "", "Cowl": "Traveler", "Mantle": "Traveler"}
	for side: String in ["L", "R"]:
		parents["Glove" + side] = "Traveler"
		parents["Wrist" + side] = "Glove" + side
		if not swimmer:
			parents["Thigh" + side] = "Traveler"
			parents["Boot" + side] = "Thigh" + side
			parents["Sole" + side] = "Boot" + side
	if swimmer:
		parents.Tail = "Traveler"
		parents.Fluke = "Tail"
	_check(bones.get_bone_count() == parents.size(), label + " unexpected bone count")
	_check((bones._swimmer != null) == swimmer, label + " wrong locomotion rig")
	var body := a.rig.find_child("Traveler", true, false) as Node3D
	for joint: String in parents:
		var index := bones.find_bone(joint)
		var nameplate := label + " " + joint
		_check(index >= 0 and bones._ids.get(joint, -1) == index, nameplate + " missing bone")
		if index < 0:
			continue
		var parent: String = parents[joint]
		var expected := -1 if parent.is_empty() else bones.find_bone(parent)
		_check(bones.get_bone_parent(index) == expected, nameplate + " wrong parent")
		var rest := bones.get_bone_global_rest(index)
		var pose := bones.get_bone_global_pose(index)
		_check(rest.is_finite() and absf(rest.basis.determinant()) > .00001, nameplate + " invalid rest")
		_check(pose.is_finite() and absf(pose.basis.determinant()) > .00001, nameplate + " invalid pose")
		if not joint.begins_with("Sole"):
			var part := body if joint == "Traveler" else body.find_child(joint, true, false) as Node3D
			if joint == "Cowl" and bones._throat:
				pose = pose * bones._throat.get_bind_pose(0)
			_check(part != null and part.global_transform.is_equal_approx(bones.global_transform * pose), nameplate + " detached mesh")
			_check_binding(bones, "Bind" + joint, index, nameplate)
		if joint.begins_with("Boot") or joint.begins_with("Sole"):
			_check_binding(bones, "Dress" + joint, index, nameplate)
	_check(a.attire.relics.hand.get_parent() == body.get_node("GloveR/WristR"), label + " detached grip")
	_check_grip(a, label)
	if swimmer:
		_check(body.has_node("Tail/FittedLegs") and body.has_node("Tail/Fluke/FittedFeet"), label + " missing tail fittings")
		return
	for side: String in ["L", "R"]:
		var shoe := bones.get_node_or_null("ArticulatedBoot" + side) as MeshInstance3D
		if not shoe or not shoe.skin or shoe.skin.get_bind_count() != 3:
			_check(false, label + " missing boot skin " + side)
			continue
		_check(shoe.get_node_or_null(shoe.skeleton) == bones, label + " detached boot " + side)
		var shin := bones.get_bone_global_rest(bones.find_bone("Boot" + side))
		for slot in 3:
			var joint: String = ["Boot", "Sole", "Thigh"][slot] + side
			var index := bones.find_bone(joint)
			_check(shoe.skin.get_bind_bone(slot) == index, label + " wrong skin joint " + joint)
			var bind := bones.get_bone_global_rest(index) * shoe.skin.get_bind_pose(slot)
			_check(bind.is_equal_approx(shin), label + " wrong bind pose " + joint)


func _check_binding(bones: Skeleton3D, key: String, index: int, label: String) -> void:
	var link := bones.get_node_or_null(key) as BoneAttachment3D
	_check(link != null and link.bone_idx == index, label + " wrong attachment " + key)
	if link:
		_check(link.transform.is_equal_approx(bones.get_bone_global_pose(index)), label + " stale attachment " + key)


func _trial(id: String, card: Dictionary, profile := {}, reverse := false, rigs_only := false) -> void:
	var a := ACTOR.new()
	root.add_child(a)
	var info := {
		"hero_id": id, "id": "0", "x": 0., "z": 0., "hp": 100, "status": "", "appearance": "000335"
	}
	var direction := Vector2.ZERO
	if not profile.is_empty():
		var field := preload("res://field_footing.gd").new()
		var grade := preload("res://homeland_grade.gd").new(id, Vector2(-210., 0.))
		field.grades.append(grade)
		a.ground = field
		direction = grade.gradient.normalized()
		var edge := grade.center + direction * (grade.offset / grade.gradient.length())
		if reverse:
			edge += direction * (grade.rise / grade.gradient.length())
			direction = -direction
		var start: Vector2 = edge - direction * 4.6 * (1. + profile.duration * .78)
		info.x = start.x
		info.z = start.y
	a.spawn(info, false)
	a.set_process(false)
	var kit := CAREERS.fitted(card)
	if rigs_only:
		kit.append({"slot": "ring_2", "equipped": true, "role": card.role, "level": 10, "rarity": "epic"})
		for items: Array in [[], kit]:
			a.attire.refresh(items, card.role, card.title, card)
			a.facade_stowed = true
			a._process(1. / 60.)
			_check(not a.attire.relics.hand.visible, id + " weapon crossed the wall")
			_check(a.attire.relics.harness._grip.get_bone_pose_rotation(1).is_equal_approx(Quaternion.IDENTITY), id + " retained grip")
			a.facade_stowed = false
			a._process(1. / 60.)
			_check(a.attire.relics.hand.visible, id + " weapon remained stowed")
			if not items.is_empty():
				a.gesture("attack")
			for tick in 8:
				a._process(1. / 60.)
			await process_frame
			await process_frame
			var label := "%s %s %s" % [id, card.title, "starter" if items.is_empty() else "fitted"]
			_check(a.bones.career == card.title, label + " inactive class")
			_check_rig(a, label, id == "fenn")
		await _check_boot_fit(a, id, card)
		a.free()
		return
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
	if not profile.is_empty():
		_terrain(a, direction, profile, shoes, "%s %s downhill=%s" % [id, card.title, reverse])
		a.free()
		return
	var contacts := 0
	for i in 236:
		if i % 4 == 0:
			if i >= 24 and i < 156:
				info.z += .244 * cos(float(i) * .023)
				info.x += .244 * sin(float(i) * .023)
			a.update(info, false, 0., a.position + Vector3.LEFT if i > 190 else null)
		a._process(1. / 60.)
		if i % 4 == 0:
			if not bones._swimmer and card.starter_armor == "Cloth" and i in [0, 56, 92, 136, 220]:
				a.attire._process(1. / 60.)
				var apron := body.get_node("FittedLegs") as MeshInstance3D
				var lining := apron.material_override as ShaderMaterial
				var coat := body.get_node("Coat") as MeshInstance3D
				var shell := coat.get_active_material(0) as ShaderMaterial
				_check(apron.visible and lining.get_shader_parameter("apron"), id + " unfitted apron")
				for key in ["ankle", "knee", "boot_lift", "hem_wake", "length_scale", "flexible"]:
					var value: Variant = shell.get_shader_parameter(key)
					_check(value != null and value == lining.get_shader_parameter(key), id + " separated trim " + key)
				if i == 92:
					var wake: Vector3 = shell.get_shader_parameter("hem_wake")
					_check(wake.z > .35, id + " motion did not reach the hem")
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
	await _check_boot_fit(a, id, card)
	a.free()


func _check_boot_fit(a: ACTOR, id: String, card: Dictionary) -> void:
	var bones: Skeleton3D = a.bones
	var harness = a.attire.relics.harness
	var label := "%s %s" % [id, card.title]
	var robed: bool = card.starter_armor == "Cloth"
	_check(harness._greaves.size() == bones._legs.size(), label + " incorrect shaft count")
	for i in bones._legs.size():
		var leg: Dictionary = bones._legs[i]
		bones.set_bone_pose_rotation(leg.shin, Quaternion(Vector3.RIGHT, .5 + i))
		var angle := Vector3(.46, .09, -.18) if i == 0 else Vector3(-.31, -.14, .22)
		bones.set_bone_pose_rotation(leg.foot, Quaternion.from_euler(angle))
	if not bones._legs.is_empty():
		await process_frame
		await process_frame
	for leg in bones._legs:
		var side := bones.get_bone_name(leg.shin)
		var pin := bones.get_node("Dress" + side + "/FittedFeet") as MeshInstance3D
		var nameplate := label + " " + side
		_check(pin.visible and pin in harness._greaves and not leg.shoe.visible, nameplate + " incorrect boot visibility")
		var material := pin.material_override as ShaderMaterial
		_check(material.get_shader_parameter("fitted_boot") == true, nameplate + " inactive shaft")
		var fit := pin.basis
		boot_widths.x = minf(boot_widths.x, pin.scale.x)
		boot_widths.y = maxf(boot_widths.y, pin.scale.x)
		var sole := bones.get_bone_pose(leg.foot)
		var pivot: Variant = material.get_shader_parameter("ankle_pivot")
		var ankle: Variant = material.get_shader_parameter("ankle_bend")
		var knee: Variant = material.get_shader_parameter("knee_bend")
		var normal_fit: Variant = material.get_shader_parameter("boot_scale_sq")
		_check(normal_fit is Vector3 and normal_fit.is_equal_approx(pin.scale * pin.scale), nameplate + " incorrect normal scale")
		_check(pivot is Vector3 and (pin.transform * pivot).is_equal_approx(sole.origin), nameplate + " misplaced ankle")
		_check(ankle is Basis and (fit * ankle).is_equal_approx(sole.basis * fit), nameplate + " incorrect ankle rotation")
		var desired := Basis.IDENTITY if robed else Basis(bones.get_bone_pose_rotation(leg.shin).inverse())
		_check(knee is Basis and (fit * knee).is_equal_approx(desired * fit), nameplate + " incorrect cuff rotation")
		if not robed:
			var colors: PackedColorArray = pin.mesh.surface_get_arrays(0)[Mesh.ARRAY_COLOR]
			var masked := 0
			for color in colors:
				masked += int(color.a < .5)
			_check(masked > 0 and masked < colors.size(), nameplate + " missing cuff mask")
	a.attire.refresh([], card.role, card.title, card)
	_check(harness._greaves.is_empty(), label + " retained fitted shafts")
	_check(not bones.skeleton_updated.is_connected(harness._bend_cuffs), label + " stale cuff update")
	for leg in bones._legs:
		_check(leg.shoe.visible, label + " missing original boot")
		for bone in [leg.shin, leg.foot]:
			var pin := bones.get_node("Dress" + bones.get_bone_name(bone) + "/FittedFeet") as MeshInstance3D
			_check(not pin.visible and pin.mesh == null, label + " retained fitting on " + bones.get_bone_name(bone))


func _terrain(a: Node3D, direction: Vector2, profile: Dictionary, shoes: Dictionary, label: String) -> void:
	a.rotation.y = atan2(direction.x, direction.y)
	a.bones.footing = a.shoe
	for bone in shoes:
		var unique := {}
		for point in shoes[bone]:
			unique[point] = true
		shoes[bone] = PackedVector3Array(unique.keys())
	var low := INF
	var worst := -1
	var events := []
	var landing := INF
	var high := -INF
	var drift := 0.
	var supports := 0
	var planted := {}
	for tick in 180:
		if tick % 6 == 0:
			a._stride.sample()
			if tick < 138:
				var step := direction.rotated(1.1 if tick >= 114 else 0.)
				a.goal += Vector3(step.x, 0., step.y) * .46
		if tick == 60:
			_check(a.jump(profile, false), label + " jump refused")
			a.bones.leap.contact.connect(func(landed: bool): events.append(landed))
		a._process((1.36 if tick % 2 == 0 else .64) / 60.)
		if tick < 60:
			continue
		var gap := INF
		for bone in shoes:
			var pose: Transform3D = a.bones.global_transform * a.bones.get_bone_global_pose(bone)
			for p in pose * shoes[bone]:
				gap = minf(gap, p.y - a.ground.height(p))
		if gap < low:
			low = gap
			worst = tick
		high = maxf(high, gap)
		if not events.is_empty() and events.pop_back():
			landing = gap
		for leg in a.bones._legs:
			if not leg.fixed or absf(leg.roll) > .01 or landing == INF:
				planted.erase(leg.foot)
				continue
			var pos: Vector3 = a.bones.global_transform * a.bones.get_bone_global_pose(leg.foot).origin
			if planted.has(leg.foot):
				supports += 1
				drift = maxf(drift, pos.distance_to(planted[leg.foot]))
			else:
				planted[leg.foot] = pos
	print("%s low %.5f tick %d land %.5f peak %.5f drift %.5f" % [label, low, worst, landing, high, drift])
	_check(low > -.002 and drift < .003 and high > .25 and a.motion < .05, label + " lost contact")
	_check(a.bones._swimmer != null or supports > 0, label + " no planted steps")
	_check(absf(landing) < (.26 if a.bones._swimmer else .01), label + " missed landing")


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
