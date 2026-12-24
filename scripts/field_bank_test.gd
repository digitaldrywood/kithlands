extends SceneTree
## godot --headless --path godot --script "$PWD/scripts/field_bank_test.gd"
## Exercise low flights and a crawling gait through simultaneous hits and turns.
const ACTOR := preload("res://field_actor.gd")
var failed := false


func _initialize() -> void:
	call_deferred("_run")


func _run() -> void:
	for variant in ["hatchling", "hunter", "guardian"]:
		_newt_knees(variant)
	if "--newt-knees" in OS.get_cmdline_user_args():
		quit(int(failed))
		return
	for model in ACTOR.NATIVE_FAUNA:
		for variant in ["hatchling", "hunter", "guardian"]:
			for rate in [30, 60, 120]:
				for side in [-1., 1.]:
					_seam(model, variant, rate, side)
	if "--seam" in OS.get_cmdline_user_args():
		quit(int(failed))
		return
	for variant in ["hatchling", "hunter", "guardian"]:
		for rate in [30, 60, 120]:
			for side in [-1., 0., 1.]:
				_melee_reach("reef_mantis", variant, rate, side)
	if "--mantis-reach" in OS.get_cmdline_user_args():
		quit(int(failed))
		return
	for model in ACTOR.NATIVE_FAUNA:
		for variant in ["hatchling", "hunter", "guardian"]:
			for rate in [30, 60, 120]:
				for side in [-1., 1.]:
					for at in [.04, .54, .77]:
						_brake_turn(model, variant, rate, side, at)
	if "--brake-turn" in OS.get_cmdline_user_args():
		quit(int(failed))
		return
	for variant in ["hatchling", "hunter", "guardian"]:
		for rate in [12, 30, 60, 120]:
			for side in [-1., 0., 1.]:
				_newt_bite(variant, rate, side)
				if rate >= 30:
					_melee_reach("kiln_newt", variant, rate, side)
	if "--newt-bite" in OS.get_cmdline_user_args():
		quit(int(failed))
		return
	for family in ["boss", "archivist", "bat", "lockjaw", "reef_mantis", "kiln_newt"]:
		var a := ACTOR.new()
		root.add_child(a)
		var info := {"id": "study", "kind": family, "x": 0., "z": 0.}
		if family in ACTOR.NATIVE_FAUNA:
			info.kind = "slime"
			info.model = family
			info.variant = "guardian"
		a.spawn(info, true)
		a.rotation = Vector3.ZERO
		a.set_process(false)
		var parts := {}
		for node in a.rig.find_children("*", "MeshInstance3D", true, false):
			if node.mesh and node.is_visible_in_tree():
				parts[node] = _samples(node)
		for slope in [Vector2.ZERO, Vector2(.17, -.13), Vector2(-.16, .19)]:
			_sequence(a, parts, slope)
		a.free()
	var origins: Dictionary = JSON.parse_string(FileAccess.get_file_as_string("res://../shared/field_origins.json"))
	var kiln: Dictionary = origins.stories.filter(func(s): return s.id == "rook")[0].habitat
	for model in ACTOR.NATIVE_FAUNA:
		_stride(model)
		for rate in [30, 60, 120]:
			for side in [-1., 1.]:
				for size in ["hatchling", "hunter", "guardian"]:
					_pivot(model, size, rate, side)
					_pursuit(model, size, rate, side)
			for at in [.04, .54, .77]:
				for size in ["hatchling", "hunter", "guardian"]:
					_brake(model, size, rate, at)
		_deck(model)
	for model in ACTOR.NATIVE_FAUNA:
		for variant in ["hatchling", "hunter", "guardian"]:
			_stationary(model, variant)
			_moving_strike(model, variant)
			for rate in [12, 30, 60, 120]:
				for reduced in [false, true]:
					_stagger(model, variant, rate, reduced)
					_cast_pose(model, variant, rate, reduced)
					if model == "kiln_newt":
						var opener: Dictionary = kiln.encounters.filter(func(e): return e.variant == variant)[0]
						_cast_pose(model, variant, rate, reduced, kiln.pulse, opener)
	quit(1 if failed else 0)


func _sequence(a: Node3D, parts: Dictionary, slope: Vector2) -> void:
	var plane := Basis.IDENTITY
	plane.x.y = slope.x
	plane.z.y = slope.y
	a.shadow.basis = plane
	var normal := Vector3(-slope.x, 1., -slope.y).normalized()
	var low := INF
	var high := -INF
	a.phase = 1.2
	for i in 145:
		a.phase += .079
		a.motion = smoothstep(12., 26., i)
		var path := Vector3(sin(a.phase), 0., cos(a.phase))
		var clock := maxf(0., 1. - (i % 13) * .081) if i >= 50 else 0.
		var hit := smoothstep(0., .69, clock) * (1. - smoothstep(.69, 1., clock))
		var recoil := maxf(0., 1. - (i % 9) * .117) if i >= 90 else 0.
		a._creature.advance(a, path * .09 * a.motion, .03, hit, sin(PI * recoil) * recoil)
		if a.kind in ACTOR.NATIVE_FAUNA:
			_check_feet(a)
		var floor_y := _height(parts, normal)
		low = minf(low, floor_y)
		high = maxf(high, floor_y)
	var flying: bool = a.kind in ["boss", "archivist", "bat"]
	var label := "%s, %s: %.4f to %.4f m" % [a.kind, slope, low, high]
	print(label)
	if (
		not is_finite(low)
		or not is_finite(high)
		or (low < .04 if flying else maxf(absf(low), absf(high)) > .036)
	):
		push_error("Lost ground clearance: " + label)
		failed = true
	# A fall that interrupts a bank must start at the last rendered pose.
	var before: Transform3D = a.rig.transform
	a._creature.fall(a, 0.)
	if not a.rig.transform.is_equal_approx(before):
		push_error("Snapped at defeat: " + label)
		failed = true
	a._creature.revive(a.rig, a._rest_scale)


func _samples(node: MeshInstance3D) -> Dictionary:
	var points := PackedVector3Array()
	var weights := PackedFloat32Array()
	var skinned := node.name.begins_with("Wake") or node.has_node("KneeFlex")
	for i in node.mesh.get_surface_count():
		var data := node.mesh.surface_get_arrays(i)
		points.append_array(data[Mesh.ARRAY_VERTEX])
		if skinned and data[Mesh.ARRAY_WEIGHTS] != null:
			weights.append_array(data[Mesh.ARRAY_WEIGHTS])
	var bones := node.get_node_or_null(node.skeleton) as Skeleton3D if skinned else null
	if skinned and (not bones or not node.skin or weights.size() != points.size() * 4):
		push_error("Missing newt skin on " + node.name)
		failed = true
		bones = null
	return {"points": points, "weights": weights, "bones": bones}


func _height(parts: Dictionary, normal: Vector3) -> float:
	var low := INF
	for node in parts:
		var sample: Dictionary = parts[node]
		var points: PackedVector3Array = sample.points
		var bones: Skeleton3D = sample.bones
		if bones:
			var skin: Skin = node.skin
			var segment := bones.global_transform * bones.get_bone_global_pose(skin.get_bind_bone(0)) * skin.get_bind_pose(0)
			var parent := bones.global_transform * bones.get_bone_global_pose(skin.get_bind_bone(1)) * skin.get_bind_pose(1)
			var weights: PackedFloat32Array = sample.weights
			var middle := Transform3D.IDENTITY
			if skin.get_bind_count() == 3:
				middle = bones.global_transform * bones.get_bone_global_pose(skin.get_bind_bone(2)) * skin.get_bind_pose(2)
			for i in points.size():
				var p := (segment * points[i]) * weights[4 * i] + (parent * points[i]) * weights[4 * i + 1]
				if weights[4 * i + 2] > 0.:
					p += (middle * points[i]) * weights[4 * i + 2]
				low = minf(low, normal.dot(p))
		else:
			var pose: Transform3D = node.global_transform
			var n := pose.basis.transposed() * normal
			var depth := INF
			for p in points:
				depth = minf(depth, n.dot(p))
			low = minf(low, depth + pose.origin.dot(normal))
	return low


func _toe(limb) -> Vector3:
	if limb.pad:
		return limb.pad.to_global(Vector3(0., -.05, .10))
	return limb.lower.to_global(limb.end)


func _predator(model: String, variant: String) -> ACTOR:
	var a := ACTOR.new()
	root.add_child(a)
	a.set_process(false)
	a.spawn({"id": "study", "kind": "slime", "model": model, "variant": variant, "x": 0., "z": 0.}, true)
	a.rotation = Vector3.ZERO
	a.phase = 0.
	return a


func _newt_knees(variant: String) -> void:
	var a := _predator("kiln_newt", variant)
	var limbs: Array = a._creature._native.limbs
	var minimum := 1.
	var samples := {}
	for leg in limbs:
		var data := _samples(leg.upper)
		var rings := {}
		var ankle := PackedVector3Array()
		if not data.bones or data.bones.get_bone_count() != 3:
			push_error("Missing kneecap on " + leg.upper.name)
			failed = true
			a.free()
			return
		for i in data.points.size():
			var weights := Vector3(data.weights[4 * i], data.weights[4 * i + 1], data.weights[4 * i + 2])
			if absf(weights.x + weights.y + weights.z - 1.) > 2. / 65535.:
				push_error("Unnormalized knee weights")
				failed = true
			if weights.z > 0.:
				if not rings.has(weights):
					rings[weights] = []
				rings[weights].append(data.points[i])
			if weights.y > .999 and data.points[i].distance_to(leg.lower.position + leg.end) < .06:
				ankle.append(data.points[i])
		if rings.size() < 5 or ankle.is_empty():
			push_error("Missing knee or ankle ring on " + leg.upper.name)
			failed = true
			a.free()
			return
		var spans := {}
		for weight in rings:
			spans[weight] = PackedVector3Array()
			for p in rings[weight]:
				for q in rings[weight]:
					if p.distance_to(q) > .14:
						spans[weight].append(p - q)
			if spans[weight].is_empty():
				push_error("No opposing vertices across the joint")
				failed = true
		samples[leg] = {"bones": data.bones, "spans": spans, "ankle": ankle[0]}
	for slope in [Vector2(.17, -.13), Vector2(-.17, .13)]:
		var plane := Basis.IDENTITY
		plane.x.y = slope.x
		plane.z.y = slope.y
		a.shadow.basis = plane
		for tick in 75:
			var turn := .045 * signf(slope.x) if tick >= 14 and tick < 32 else 0.
			a.phase += 1. / 60.
			a.motion = 1. if tick < 36 else 0.
			a.rotate_y(turn)
			a._creature.advance(a, Vector3.BACK * a.motion * .035, 1. / 60., maxf(0., sin((tick - 38) * PI / 22.)), 0., false, turn)
			_check_feet(a)
			for leg in limbs:
				var sample: Dictionary = samples[leg]
				var bones: Skeleton3D = sample.bones
				var pose: Transform3D = bones.get_bone_global_pose(1) * leg.upper.skin.get_bind_pose(1)
				var expected: Vector3 = leg.lower.to_global(sample.ankle - leg.lower.position)
				if expected.distance_to(leg.upper.to_global(pose * sample.ankle)) > .001:
					push_error("Skin slipped away from " + leg.pad.name)
					failed = true
					a.free()
					return
				var middle: Basis = (bones.get_bone_global_pose(2) * leg.upper.skin.get_bind_pose(2)).basis
				for weight: Vector3 in sample.spans:
					for span: Vector3 in sample.spans[weight]:
						var bent := span * weight.x + (pose.basis * span) * weight.y + (middle * span) * weight.z
						minimum = minf(minimum, bent.length() / span.length())
	print(variant, " minimum knee diameter ratio ", minimum)
	if minimum < .92:
		push_error("Collapsed newt knee")
		failed = true
	a.free()


func _newt_gap(chin: Node3D) -> float:
	var lip := Vector3(0., .404 + .02, .901) - Vector3(0., .402, .451)
	return .472 - .064 - .412 - (chin.transform * lip).y


func _newt_bite(variant: String, rate: int, side: float) -> void:
	var a := _predator("kiln_newt", variant)
	var chin: Node3D = a._creature._native.joint.Chin
	var contacts: Array[float] = []
	a.melee_contact.connect(func(_edge): contacts.append(_newt_gap(chin)))
	a.facing_target = true
	a.aim = Vector3(side * .45, 0., -1.35 if side else 1.42)
	a.gesture("hit")
	a.strike_at(a.aim)
	var widest := 0.
	var release := 0.
	for tick in rate:
		a._process(1. / rate)
		if contacts.is_empty():
			widest = maxf(widest, _newt_gap(chin))
		else:
			release = maxf(release, _newt_gap(chin))
	var label := "%s bite %d Hz side %.0f, windup %.4f contact %s release %.4f" % [variant, rate, side, widest, contacts, release]
	print(label)
	if contacts.size() != 1 or absf(contacts[0]) > .012 or widest < .06 or release < .015:
		push_error(label + " missed bite cycle")
		failed = true
	a.free()


func _shin_gap(chin: MeshInstance3D, target: ACTOR) -> float:
	var gap := INF
	var points := chin.global_transform * chin.mesh.get_faces()
	var bones: Skeleton3D = target.bones
	for leg in target.bones._legs:
		var ankle := bones.to_global(bones.get_bone_global_pose(leg.foot).origin)
		var knee := bones.to_global(bones.get_bone_global_pose(leg.shin).origin)
		for point in points:
			var closest := Geometry3D.get_closest_point_to_segment(point, ankle, knee)
			gap = minf(gap, point.distance_to(closest))
	return gap


func _hammer_gap(a: ACTOR, target: ACTOR) -> float:
	var gap := INF
	for side in ["L", "R"]:
		var hammer: MeshInstance3D = a._creature._native.joint["Hammer" + side]
		for vertex in hammer.mesh.get_faces():
			var delta := hammer.to_global(vertex) - target.global_position
			delta.y -= clampf(delta.y, .12, 1.35)
			gap = minf(gap, delta.length())
	return gap


func _melee_reach(model: String, variant: String, rate: int, side: float) -> void:
	var a := _predator(model, variant)
	var mantis := model == "reef_mantis"
	var target := ACTOR.new()
	root.add_child(target)
	target.set_process(false)
	target.spawn({"id": "receiver", "hero_id": "fenn" if mantis else "rook", "x": 0., "z": -1.42}, false)
	target.rotation.y = 0.
	target.phase = 0.
	target.facing_target = true
	target.aim = a.position
	for tick in 30:
		target._process(1. / 60.)
	a.rotation.y = -PI + side * 2.90
	a.facing_target = true
	a.aim = target.position
	var gaps: Array[float] = []
	if mantis:
		a.melee_contact.connect(func(_edge): gaps.append(_hammer_gap(a, target)))
	else:
		var chin: MeshInstance3D = a._creature._native.joint.Chin
		a.melee_contact.connect(func(_edge): gaps.append(_shin_gap(chin, target)))
	a.gesture("hit")
	a.strike_at(target.position, target)
	var drift := 0.
	for tick in rate:
		target._process(1. / rate)
		a._process(1. / rate)
		if mantis and side == 0.:
			for leg in a._creature._native.limbs:
				drift = maxf(drift, _toe(leg).distance_to(a.to_global(leg.foot * a._rest_scale)))
	var contact := "hammer to Fenn" if mantis else "jaw to Rook shin"
	var label := "%s %d Hz side %.0f %s (m) %s" % [variant, rate, side, contact, gaps]
	if mantis and side == 0.:
		label += " toe drift %.5f" % drift
	print(label)
	if gaps.size() != 1 or not is_finite(gaps[0]) or gaps[0] > .12 or drift > .002:
		push_error(label + " missed melee contact")
		failed = true
	a.free()
	target.free()


func _appendages(actor: ACTOR) -> Dictionary:
	var parts := {}
	var names := ["HammerL", "HammerR", "Fan"] if actor.kind == "reef_mantis" else ["Wake0", "Wake1", "Wake2", "Wake3", "Chin"]
	for key in names:
		var node: MeshInstance3D = actor._creature._native.joint[key]
		parts[node] = _samples(node)
	return parts


func _gill_span(driver) -> float:
	var tip := Vector3(.267, .348, -.203)
	var right: Vector3 = driver.joint.GillR.transform * tip
	tip.x = -tip.x
	var left: Vector3 = driver.joint.GillL.transform * tip
	return right.x - left.x


func _cast_pose(model: String, variant: String, rate: int, reduced: bool, pulse := {}, opener := {}) -> void:
	var a := _predator(model, variant)
	var mantis := model == "reef_mantis"
	var dt := 1. / rate
	var info := {"id": "study", "kind": "slime", "model": model, "variant": variant, "x": 0., "z": 0., "hp": 5, "level": 1, "name": "Study", "cast": "Strike", "duration": 2., "remaining": 2., "radius": 1.65, "aoe_x": 0., "aoe_z": 3., "windup_cue": "surge" if mantis else "vent", "opener_travel": .42 if mantis else 0.}
	a.reduced_windup = reduced
	var driver = a._creature._native
	var spit := Vector3.ZERO
	if pulse:
		info.duration = opener.windup
		info.radius = opener.radius
		for tick in ceili(rate * info.duration):
			info.remaining = info.duration - tick * dt
			a.update(info, true, 2., null)
			a._process(dt)
			if tick == roundi(.65 * info.duration * rate):
				spit = Vector3(a.rig.position.y / a._rest_scale.y, driver.joint.Chin.rotation.x, _gill_span(driver))
		info.windup_cue = "vent_pulse"
		info.duration = pulse.windup
		info.aoe_z = 0.
		info.radius = pulse.radius
	var parts := _appendages(a)
	var joint: Node3D = driver.joint.HammerL if mantis else driver.joint.Chin
	var toes := PackedVector3Array()
	var clearance := INF
	var drift := 0.
	var windup := 0.
	var release := 0.
	var frames := ceili(info.duration * rate)
	for tick in frames + rate:
		info.remaining = maxf(0., info.duration - tick * dt)
		if not info.remaining:
			info.cast = ""
		a.update(info, true, 2., null)
		a._process(dt)
		for i in driver.limbs.size():
			var toe := _toe(driver.limbs[i])
			if tick == 0:
				toes.append(toe)
			drift = maxf(drift, toes[i].distance_to(toe))
		clearance = minf(clearance, _height(parts, Vector3.UP))
		if tick == roundi(.65 * frames):
			windup = joint.rotation.x
			if pulse:
				var crouch: float = spit.x - a.rig.position.y / a._rest_scale.y
				var flare := _gill_span(driver) - spit.z
				if crouch < (.014 if reduced else .04) or flare < (.12 if reduced else .28) or windup > spit.y * .65:
					push_error("%s %d Hz reduced %s pulse resembles spit, crouch %.3f flare %.3f jaw %.3f" % [variant, rate, reduced, crouch, flare, windup])
					failed = true
			if not mantis and driver.joint.Wake0.rotation.x < (.09 if reduced else .21):
				push_error("Newt tail stayed down during " + info.windup_cue)
				failed = true
		if tick == frames - 1:
			release = joint.rotation.x
			a.gesture("attack")
			if a.attack > 0.:
				push_error(model + " repeated the strike at impact")
				failed = true
	var turn := (release - windup) * (1. if mantis or pulse else -1.)
	if clearance < -.002 or drift > .002 or turn < (.09 if reduced else .14) or maxf(a._creature._spell.length(), a._creature._vent.length()) > .001:
		push_error("%s %s %d Hz reduced %s turn %.4f floor %.4f drift %.4f" % [model, variant, rate, reduced, turn, clearance, drift])
		failed = true
	if pulse:
		info.remaining = .03
		info.cast = pulse.name
		a.update(info, true, 2., null)
		a._process(.08)
		if not a._creature.releasing_cast():
			push_error("Missing pulse release before respawn")
			failed = true
		a._creature.revive(a.rig, a._rest_scale)
		a._process(dt)
		if a._creature.releasing_cast() or not a._creature._vent.is_zero_approx():
			push_error("Pulse survived respawn")
			failed = true
	a.free()


func _stagger(model: String, variant: String, rate: int, reduced: bool) -> void:
	var a := _predator(model, variant)
	var idle := _predator(model, variant)
	var dt := 1. / rate
	var info := {"id": "study", "kind": "slime", "model": model, "variant": variant, "x": 0., "z": 0., "hp": 5, "level": 1, "name": "Study", "cast": ""}
	for subject in [idle, a]:
		subject.reduced_windup = reduced
		subject.update(info, true, 2., null)
		subject._process(dt)
	var driver = a._creature._native
	var rest := PackedVector3Array()
	for limb in driver.limbs:
		rest.append(_toe(limb))
	var parts := _appendages(a)
	var reference := _appendages(idle)
	var drift := 0.
	var clearance := INF
	var drop := 0.
	var nod := 0.
	var mask: Node3D = driver.joint.Mask
	var neutral: Node3D = idle._creature._native.joint.Mask
	info.stun_left = .8
	a.update(info, true, 2., null)
	for tick in 2 * rate:
		a._process(dt)
		idle._process(dt)
		_check_feet(a)
		for i in rest.size():
			drift = maxf(drift, rest[i].distance_to(_toe(driver.limbs[i])))
		var floor_y := minf(0., _height(reference, Vector3.UP))
		clearance = minf(clearance, _height(parts, Vector3.UP) - floor_y)
		if tick + 1 == ceili(.4 * rate):
			drop = idle.rig.position.y - a.rig.position.y
			nod = mask.rotation.x - neutral.rotation.x
	var label := "%s %s stun %d Hz reduced %s drop %.4f nod %.4f drift %.6f clearance %.5f" % [
		model, variant, rate, reduced, drop, nod, drift, clearance
	]
	print(label)
	if not (drop > .024 and nod > .10 and drift <= .002 and clearance >= -.002 and is_finite(clearance)):
		push_error(label)
		failed = true
	if not a.rig.position.is_equal_approx(idle.rig.position) or not mask.rotation.is_equal_approx(neutral.rotation):
		push_error(label + " failed to recover")
		failed = true
	a.free()
	idle.free()


func _moving_strike(model: String, variant: String) -> void:
	var a := _predator(model, variant)
	a.motion = 1.
	var driver = a._creature._native
	var span: float = driver.span
	var delta := Vector3.BACK * span * .01
	var drift := 0.
	for cycle in 10:
		a.position = Vector3.ZERO
		driver.step = 0.
		for i in range(1, 101):
			a.position += delta * a._rest_scale
			a.phase += .01
			driver.travel(delta, 0., .01)
			var tick := (i + cycle * 10) % 100
			var opening := maxf(0., 1. - absf(tick - 20.) / 20.)
			var hit := maxf(0., 1. - absf(tick - 40.) / 20.)
			var flinch := maxf(0., 1. - absf(tick - 60.) / 20.)
			driver.advance(a, hit, opening, flinch, 0.)
			_check_feet(a)
			for limb in driver.limbs:
				var t := fposmod(i * .01 + limb.offset, 1.)
				if t > .55:
					continue
				var mark: Vector3 = limb.foot + Vector3.BACK * (i * .01 + .28 - t) * span
				if limb.pad:
					mark += Vector3(0., -.05, .10)
				drift = maxf(drift, _toe(limb).distance_to(mark * a._rest_scale))
	var label := "%s %s moving strike toe drift %.6f m" % [model, variant, drift]
	print(label)
	if not is_finite(drift) or drift > .002:
		push_error(label)
		failed = true
	a.free()


func _stationary(model: String, variant: String) -> void:
	var a := _predator(model, variant)
	a.motion = 0.
	var driver = a._creature._native
	driver.advance(a, 0., 0., 0., 0.)
	var rest := PackedVector3Array()
	for limb in driver.limbs:
		rest.append(_toe(limb))
	var origin: Vector3 = a.body.global_position
	var drift := 0.
	var strike := INF
	for phase in 8:
		a.phase = TAU * phase / (8. * 3.2)
		for tick in 33:
			var opening := maxf(0., 1. - absf(tick - 8.) / 8.)
			var hit := maxf(0., 1. - absf(tick - 16.) / 8.)
			var flinch := maxf(0., 1. - absf(tick - 24.) / 8.)
			driver.advance(a, hit, opening, flinch, 0.)
			_check_feet(a)
			if tick == 16:
				strike = minf(strike, a.body.global_position.z - origin.z)
			for i in rest.size():
				drift = maxf(drift, rest[i].distance_to(_toe(driver.limbs[i])))
	var label := "%s %s stationary toe drift %.6f m, forward strike %.4f m" % [model, variant, drift, strike]
	print(label)
	if not is_finite(drift) or drift > .002 or not is_finite(strike) or strike < .10 * a._rest_scale.y:
		push_error(label)
		failed = true
	a.free()


func _check_feet(a: Node3D) -> void:
	var mat := a.shadow.material_override as ShaderMaterial
	var marks = mat.get_shader_parameter("feet")
	if not marks is PackedVector4Array or marks.size() != 6 or mat.get_shader_parameter("support") != 1.:
		if not failed:
			push_error(a.kind + " missing independent foot shadows")
		failed = true
		return
	var limbs: Array = a._creature._native.limbs
	for i in marks.size():
		var mark: Vector4 = marks[i]
		if i >= limbs.size():
			if mark != Vector4.ZERO:
				push_error(a.kind + " stray shadow on unused leg")
				failed = true
			continue
		var toe := _toe(limbs[i])
		var point := Vector3(mark.x, mark.z - ACTOR.PATCH_HEIGHT, mark.y)
		var projected: Vector3 = a.shadow.to_global(point)
		if not mark.is_finite() or mark.w <= 0. or projected.distance_to(toe) > .002:
			if not failed:
				push_error("%s foot %d at %s but shadow at %s" % [a.kind, i, toe, projected])
			failed = true


# All sizes advance the same joint phase for a given body-relative trip.
# Check the held toe against the ground as the body travels one cycle.
func _stride(model: String) -> void:
	var span := .71 if model == "reef_mantis" else .77
	for variant in ["hatchling", "hunter", "guardian"]:
		var a := ACTOR.new()
		root.add_child(a)
		a.spawn({"id": "study", "kind": "slime", "model": model, "variant": variant, "x": 0., "z": 0.}, true)
		a.set_process(false)
		a.rotation = Vector3.ZERO
		a.motion = 1.
		a.phase = 0.
		var driver = a._creature._native
		var worst := 0.
		var peak := PackedFloat32Array()
		peak.resize(driver.limbs.size())
		for i in range(1, 101):
			var delta := Vector3.BACK * span * .01
			a.position += delta * a._rest_scale
			a.phase += .01
			a._creature.advance(a, delta, .01, 0., 0.)
			_check_feet(a)
			if failed:
				a.free()
				return
			var marks: PackedVector4Array = a.shadow.material_override.get_shader_parameter("feet")
			for j in driver.limbs.size():
				var limb = driver.limbs[j]
				peak[j] = maxf(peak[j], marks[j].z)
				var t := fposmod(i * .01 + limb.offset, 1.)
				if t > .55:
					continue
				var rest_y: float = limb.foot.y - (.05 if limb.pad else 0.)
				if absf(marks[j].z - rest_y * a._rest_scale.y) > .002:
					push_error("%s %s foot %d floating in stance" % [model, variant, j])
					failed = true
				var mark: Vector3 = limb.foot + Vector3.BACK * (i * .01 + .28 - t) * span
				var toe: Vector3 = limb.lower.to_global(limb.end)
				worst = maxf(worst, toe.distance_to(mark * a._rest_scale))
		print(model, " ", variant, " max stance drift ", snappedf(worst, .0001))
		if not is_finite(worst) or worst > .002:
			failed = true
			push_error("Slipping in support phase " + model + " " + variant)
		for lift in peak:
			if lift < .055 * a._rest_scale.y:
				push_error("No shadow lift during swing " + model + " " + variant)
				failed = true
		for tick in 60:
			if a._creature.fall(a, .02):
				break
		if a.shadow.material_override.get_shader_parameter("support") != 0.:
			push_error("Foot shadows remained after collapse " + model + " " + variant)
			failed = true
		a._creature.revive(a.rig, a._rest_scale)
		a._creature.advance(a, Vector3.ZERO, .01, 0., 0.)
		_check_feet(a)
		for limb in driver.limbs:
			var toe: Vector3 = limb.lower.to_global(limb.end)
			if toe.distance_to(a.to_global(limb.foot * a._rest_scale)) > .002:
				push_error("Revived mid-stride " + model + " " + variant)
				failed = true
		a.free()


func _pivot(model: String, variant: String, rate: int, side: float) -> void:
	var a := _predator(model, variant)
	var driver = a._creature._native
	var dt := 1. / rate
	a.motion = 0.
	a._creature.advance(a, Vector3.ZERO, dt, 0., 0.)
	var anchors := PackedVector3Array()
	var rest := PackedVector3Array()
	var lifted := PackedByteArray()
	lifted.resize(driver.limbs.size())
	for limb in driver.limbs:
		anchors.append(_toe(limb))
		rest.append(a.to_local(_toe(limb)))
	var drift := 0.
	var settling := 0.
	for tick in range(rate * 6):
		var angle := .35 * dt * side if tick < rate * 3 else 0.
		if tick >= rate * 3 and tick < rate * 5:
			angle = -.72 * dt * side
		var planted := 0
		a.rotation.y += angle
		a.phase += dt
		a._creature.advance(a, Vector3.ZERO, dt, 0., 0., false, angle)
		_check_feet(a)
		for i in driver.limbs.size():
			var toe := _toe(driver.limbs[i])
			var height := (toe.y - rest[i].y) / a._rest_scale.y
			if height > .025:
				lifted[i] = 1
			if height <= .001:
				planted += 1
			if height > .001:
				anchors[i] = Vector3.INF
			elif not anchors[i].is_finite():
				anchors[i] = toe
			else:
				drift = maxf(drift, anchors[i].distance_to(toe))
			if tick == rate * 6 - 1:
				settling = maxf(settling, a.to_local(toe).distance_to(rest[i]))
		if planted * 2 < driver.limbs.size():
			push_error(model + " lost support during turn")
			failed = true
	var report := "%s %s %d Hz %+.0f pivot drift %.6f settle %.6f" % [model, variant, rate, side, drift, settling]
	print(report)
	if drift > .002 or settling > .002 or lifted.has(0):
		push_error(report)
		failed = true
	a.free()


func _pursuit(model: String, variant: String, rate: int, side: float) -> void:
	var a := _predator(model, variant)
	var driver = a._creature._native
	var dt := 1. / rate
	var scale_y := a._rest_scale.y
	a.motion = 0.
	a._creature.advance(a, Vector3.ZERO, dt, 0., 0.)
	var anchors := PackedVector3Array()
	var ground := PackedFloat32Array()
	for limb in driver.limbs:
		anchors.append(_toe(limb))
		ground.append(_toe(limb).y)
	var turn_drift := 0.
	var chase_drift := 0.
	var minimum: int = driver.limbs.size()
	for tick in range(rate):
		var running := tick >= rate / 3
		var angle: float = 0. if running else side * ACTOR.LUNGE_TURN_RATE[model] * dt
		var delta := Vector3.BACK * 1.65 * dt if running else Vector3.ZERO
		a.rotation.y += angle
		a.phase += dt
		a.position += a.basis * delta * scale_y
		if running:
			a.motion = lerpf(a.motion, 1., 1. - exp(-dt * 17.))
		a._creature.advance(a, delta, dt, 0., 0., false, angle)
		_check_feet(a)
		var planted := 0
		for i in driver.limbs.size():
			var toe := _toe(driver.limbs[i])
			if toe.y - ground[i] > .001 * scale_y:
				anchors[i] = Vector3.INF
				continue
			planted += 1
			if not anchors[i].is_finite():
				anchors[i] = toe
			elif running:
				chase_drift = maxf(chase_drift, toe.distance_to(anchors[i]))
			else:
				turn_drift = maxf(turn_drift, toe.distance_to(anchors[i]))
		minimum = mini(minimum, planted)
	var report := "%s %s %d Hz %+.0f pursuit turn %.6f run %.6f support %d" % [model, variant, rate, side, turn_drift, chase_drift, minimum]
	print(report)
	if turn_drift > .002 or chase_drift > .002 or minimum * 2 < driver.limbs.size():
		push_error(report)
		failed = true
	a.free()


func _brake_turn(model: String, variant: String, rate: int, side: float, at: float) -> void:
	var a := _predator(model, variant)
	var driver = a._creature._native
	var dt := 1. / rate
	a.motion = 1.
	for i in range(rate):
		a._creature.advance(a, Vector3.BACK * driver.span * (1. + at) * dt, dt, 0., 0.)
	var anchors := PackedVector3Array()
	for limb in driver.limbs:
		anchors.append(_toe(limb))
	var drift := 0.
	var minimum: int = driver.limbs.size()
	var rest := 0.
	for tick in rate:
		var angle := side * .72 * dt if tick < rate / 3 else 0.
		a.motion *= exp(-11. * dt)
		a.rotation.y += angle
		a._creature.advance(a, Vector3.ZERO, dt, 0., 0., false, angle)
		var support := 0
		for i in driver.limbs.size():
			var limb = driver.limbs[i]
			var toe := _toe(limb)
			var joint: Vector3 = limb.lower.to_global(limb.end)
			var neutral: Vector3 = limb.foot * a._rest_scale
			if tick == rate - 1:
				rest = maxf(rest, a.to_local(joint).distance_to(neutral))
			if joint.y > neutral.y + .001:
				anchors[i] = Vector3.INF
				continue
			support += 1
			if anchors[i].is_finite():
				drift = maxf(drift, anchors[i].distance_to(toe))
			else:
				anchors[i] = toe
		minimum = mini(minimum, support)
	var report := "%s %s %d Hz %+.0f phase %.2f drift %.6f support %d rest %.6f" % [model, variant, rate, side, at, drift, minimum, rest]
	print(report)
	if drift > .002 or minimum * 2 < driver.limbs.size() or rest > .002:
		push_error(report)
		failed = true
	a.free()


func _brake(model: String, variant: String, rate: int, at: float) -> void:
	var a := _predator(model, variant)
	var driver = a._creature._native
	var dt := 1. / rate
	a.motion = 1.
	a._creature.advance(a, Vector3.BACK * driver.span * at, dt, 0., 0.)
	var initial := PackedVector3Array()
	for limb in driver.limbs:
		initial.append(limb.lower.to_global(limb.end))
	var drift := 0.
	var landed := 0.
	var lift := 0.
	for tick in range(1, rate / 2 + 1):
		a.motion = exp(-11. * tick * dt)
		a._creature.advance(a, Vector3.ZERO, dt, 0., 0.)
		_check_feet(a)
		for j in driver.limbs.size():
			var limb = driver.limbs[j]
			var point: Vector3 = limb.lower.to_global(limb.end)
			var rest: Vector3 = limb.foot * a._rest_scale
			if fposmod(at + limb.offset, 1.) < .5 and tick * dt <= .14:
				drift = maxf(drift, point.distance_to(initial[j]))
			if tick == rate / 2:
				landed = maxf(landed, point.distance_to(rest))
			lift = maxf(lift, point.y - rest.y)
	if drift > .002 or landed > .002 or lift < .025 * a._rest_scale.y:
		push_error("%s %s at %d Hz phase %.2f drift %.4f rest %.4f lift %.4f" % [model, variant, rate, at, drift, landed, lift])
		failed = true
	a.free()


func _seam(model: String, variant: String, rate: int, side: float) -> void:
	var grid := preload("res://field_footing.gd").new()
	var center := Vector3(-210., 0., 0.)
	for x in range(-24, 25):
		for z in range(25):
			grid._land[Vector2i(-210 * grid.SCALE + x, z)] = .104
	var flat := _predator(model, variant)
	var split := _predator(model, variant)
	split.ground = grid
	var worst := Vector3.ZERO
	var dt := 1. / rate
	if side < 0.:
		split.rotation.y = PI
		flat.rotation.y = PI
	for tick in 2 + rate + (rate >> 1):
		var stage := 0 if tick < 2 else (1 if tick < 2 + (rate >> 1) else 2)
		var angle := side * dt * 1.38 if stage == 1 else 0.
		var delta := Vector3.BACK * dt * 1.65 if stage == 2 else Vector3.ZERO
		if tick < 2:
			split.position = center - Vector3.BACK * float(tick) / grid.SCALE
		for actor in [flat, split]:
			actor.rotation.y += angle
			actor.phase += dt
			actor.position += actor.basis * delta * actor._rest_scale.y
			if actor == split:
				actor.position.y = grid.resident_height(actor.position)
			if stage == 2:
				actor.motion = lerpf(actor.motion, 1., 1. - exp(-dt * 17.))
			actor._creature.advance(actor, delta, dt, 0., 0., false, angle)
		_check_feet(split)
		for i in split._creature._native.limbs.size():
			var toe := _toe(split._creature._native.limbs[i])
			var base := _toe(flat._creature._native.limbs[i])
			var error := absf(toe.y - grid.resident_height(toe) - base.y)
			worst[stage] = maxf(worst[stage], error)
	print("SEAM ", model, " ", variant, " ", rate, " ", side, " standing/turn/pursuit ", worst)
	if worst[worst.max_axis_index()] > .008:
		push_error(model + " lost footing across a raised deck")
		failed = true
	flat.free()
	split.free()


func _deck(model: String) -> void:
	var a := ACTOR.new()
	root.add_child(a)
	a.set_process(false)
	var grid := preload("res://field_footing.gd").new()
	for x in range(-12, 13):
		for z in range(-12, 13):
			grid._land[Vector2i(x, z)] = .104
	a.ground = grid
	a.spawn({"id": "study", "kind": "slime", "model": model, "x": 0., "z": 0.}, true)
	for tick in 3:
		a._process(1. / 60.)
		_check_feet(a)
		if not is_equal_approx(a.shadow.global_position.y, .104 + ACTOR.PATCH_HEIGHT):
			push_error(model + " contact buried in bridge")
			failed = true
	grid.unload()
	a._process(1. / 60.)
	if not is_equal_approx(a.shadow.global_position.y, ACTOR.PATCH_HEIGHT):
		push_error(model + " retained bridge height")
		failed = true
	a.free()
