extends SceneTree
## Sample the equipped grip, moving arc and both animated wrists in the same
## frame. Also guard against the casting arc crossing the face across
## all career pairings. Contact checks include a low render rate.
const CAREERS := preload("field_career_data.gd")
const ACTOR := preload("res://field_actor.gd")
const FIT := preload("res://headwear.gd").FIT
var failed := false


class Mark extends Node3D:
	var anchor_height := 2.36


func _initialize() -> void:
	call_deferred("_run")


func _check(ok: bool, message: String) -> void:
	if not ok:
		push_error(message)
		failed = true


func _run() -> void:
	var roster := CAREERS.roster()
	var paths := CAREERS.classes(roster)
	var builds := 0
	var archers := 0
	var grip_only := "--grip" in OS.get_cmdline_user_args()
	for hero in roster:
		for path in hero.paths:
			if grip_only and paths[path].starter_prop != "Longbow":
				continue
			_swing(hero.id, paths[path], paths)
			builds += 1
			if paths[path].starter_prop == "Longbow":
				archers += 1
				if grip_only:
					continue
				for hz in [24, 60, 120]:
					for bearing in [-3.12, -1.5, .85, 3.12]:
						_stationary_draw(hero.id, paths[path], hz, bearing)
					_stationary_draw(hero.id, paths[path], hz, 3.12, true)
					_stationary_draw(hero.id, paths[path], hz, -3.12, true)
					_stationary_draw(hero.id, paths[path], hz, PI - .0005, false, true)
					for quiet in [false, true]:
						for distance in [.75, 1., 1.25, 1.5, 2.]:
							_moving_draw(hero.id, paths[path], hz, Vector3.ZERO, quiet, distance)
					for travel in [Vector3.LEFT, Vector3.RIGHT, Vector3.FORWARD]:
						for quiet in [false, true]:
							_moving_draw(hero.id, paths[path], hz, travel, quiet)
	_check(builds == (7 if grip_only else 38) and archers == 7, "Missing career combinations")
	quit(1 if failed else 0)


func _stationary_draw(id: String, card: Dictionary, hz: int, bearing: float, braking := false, crossing := false) -> void:
	var actor := ACTOR.new()
	root.add_child(actor)
	actor.spawn({"hero_id": id, "id": "0", "x": 0., "z": 0.}, false)
	actor.set_process(false)
	actor.attire.refresh([], card.role, card.title, {"starter_armor": card.get("starter_armor", card.armor_type), "starter_prop": card.starter_prop})
	var rig: Skeleton3D = actor.bones
	var mark := Mark.new()
	root.add_child(mark)
	var dt := 1. / hz
	actor.facing_target = true
	actor.rotation.y = 0.
	actor.aim = Vector3.BACK * 5.
	for tick in hz:
		if braking:
			actor.goal += Vector3.BACK * dt * 3.5
		actor._process(dt)
	if braking:
		actor.goal = actor.position
		actor._stride.reset(actor.position)
	mark.position = actor.position + actor.aim.rotated(Vector3.UP, bearing)
	actor.aim = mark.position
	actor.gesture("attack", "arrow")
	actor.spell_recipient = mark
	var last := {}
	var slide := 0.
	var airborne := 0
	var lifted := {}
	var planted := 0
	var prior := {}
	var peak_speed := 0.
	var separation := INF
	var mismatch := false
	var bend_peak := 0.
	var twist_peak := 0.
	for tick in hz:
		if crossing and tick == 1:
			mark.position.x -= .05
		var support := false
		var feet := PackedFloat32Array()
		for leg in actor.bones._legs:
			var sole := rig.global_transform * rig.get_bone_global_pose(leg.foot)
			feet.append(actor.to_local(sole.origin).x)
			if prior.has(leg.foot):
				peak_speed = maxf(peak_speed, sole.origin.distance_to(prior[leg.foot]) / dt)
			prior[leg.foot] = sole.origin
			if leg.last_goal.y > .12:
				lifted[leg.foot] = true
				last.erase(leg.foot)
				continue
			support = true
			var hip := rig.get_bone_global_pose(leg.thigh).origin
			var shin := rig.get_bone_global_pose(leg.shin)
			var foot := rig.get_bone_global_pose(leg.foot)
			var axis := hip.direction_to(foot.origin)
			var bend := (shin.origin - hip).slide(axis)
			if bend.length() > .04:
				var normal := shin.origin.direction_to(foot.origin)
				twist_peak = maxf(twist_peak, rad_to_deg(shin.basis.z.slide(normal).angle_to(foot.basis.z.slide(normal))))
				bend_peak = maxf(bend_peak, rad_to_deg(bend.angle_to(foot.basis.z.slide(axis))))
			if last.has(leg.foot):
				slide = maxf(slide, sole.origin.distance_to(last[leg.foot]))
				planted += 1
			else:
				last[leg.foot] = sole.origin
		if feet.size() == 2:
			separation = minf(separation, feet[1] - feet[0])
		if not support and (not braking or tick * dt > .07):
			airborne += 1
		actor._process(dt)
		if crossing and absf(actor.rotation.y) > .2 and absf(actor.rotation.y) < 1.:
			mismatch = mismatch or actor.rotation.y * actor.bones.draw_turn < 0.
	_check(actor.bones._legs.size() == (0 if id == "fenn" else 2), id + " missing draw anatomy")
	if not actor.bones._legs.is_empty():
		var label := "%s %d %.2f" % [id, hz, bearing]
		if braking:
			label += " braking"
		elif crossing:
			label += " crossing"
		print("DEVIATION ", bend_peak, " ", twist_peak, " ", label)
		_check(bend_peak < 18., label + " knee twisted away from planted boot")
		_check(twist_peak < 26., label + " shin twisted away from planted boot")
		print("Bow stance %s slide %.4f airborne %d lifts %d speed %.3f" % [label, slide, airborne, lifted.size(), peak_speed])
		_check(not mismatch and airborne == 0, label + " transfer failed")
		_check(separation > .10, label + " feet too close %.4f" % separation)
		_check(slide < .022 and peak_speed < 8. and lifted.size() == 2 and planted > hz / 2., label + " sliding boots")
	actor.free()
	mark.free()


func _moving_draw(id: String, card: Dictionary, hz: int, travel: Vector3, quiet: bool, distance := 5.) -> void:
	var actor := ACTOR.new()
	var target := Mark.new()
	root.add_child(actor)
	root.add_child(target)
	var sample := {"hero_id": id, "id": "0", "hp": 12, "status": "", "x": 0., "z": 0.}
	actor.spawn(sample, false)
	actor.set_process(false)
	actor.attire.refresh([], card.role, card.title, {"starter_armor": card.get("starter_armor", card.armor_type), "starter_prop": card.starter_prop})
	var volley = actor.attire.relics.volley
	volley.lift = volley.QUIET_LIFT if quiet else volley.LIFT
	var releases: Array[Vector3] = []
	actor.spell_release.connect(func(at: Vector3, _tint: Color): releases.append(at))
	var dt := 1. / hz
	var interval := roundi(hz / 10.)
	var peak := 0.
	var launch_speed := 0.
	var aim_error := INF
	var error := INF
	var nock_error := INF
	var release_frame := -1
	var seen := false
	for frame in range(-hz, hz):
		if frame % interval == 0:
			sample.x += travel.x * 3.5 * dt * interval
			sample.z += travel.z * 3.5 * dt * interval
			actor.update(sample, true, 0., null, true)
		actor.manual_heading = Vector3.FORWARD
		if frame == 0:
			target.position = actor.position + Vector3.BACK * distance + Vector3.UP * travel.x * .65
			actor.gesture("spark", "arrow")
			actor.spell_recipient = target
		if frame >= 0:
			target.position.x -= dt * 2.2 * signf(travel.x)
		var yaw := actor.rotation.y
		actor._process(dt)
		if frame < 0:
			continue
		var speed := absf(angle_difference(yaw, actor.rotation.y)) / dt
		if frame == 0:
			launch_speed = speed
		peak = maxf(peak, speed)
		if not releases.is_empty() and not is_finite(error):
			var point := target.position + Vector3.UP * target.anchor_height * .55
			var flight: Transform3D = volley.flight(point - releases[0], volley.lift, 0.)
			release_frame = frame
			aim_error = absf(angle_difference(actor.rotation.y, atan2(point.x - actor.position.x, point.z - actor.position.z)))
			for link in actor.bones._links:
				link.on_skeleton_update()
			actor.bones._apply()
			var axis: Vector3 = -volley._arrow.global_basis.x
			var tip: Vector3 = volley._arrow.global_position + axis.normalized() * volley.LENGTH
			var passed := (point - tip).dot((point - actor.position).slide(Vector3.UP)) <= 0.
			if passed:
				error = 0.
				nock_error = releases[0].distance_to(point)
			else:
				error = rad_to_deg(axis.angle_to(-flight.basis.x))
				nock_error = volley._arrow.global_position.distance_to(releases[0] + flight.origin)
			if travel.is_zero_approx():
				print("RANGE ", id, " ", hz, " ", distance, " ", quiet, " ", passed, " ", nock_error)
				_check((distance > 1. or passed) and (distance < 2. or not passed), id + " unexpected contact")
		seen = seen or volley._arrow.visible
	var label: String = "%s %s %d %s quiet=%s range=%s" % [id, card.title, hz, travel, quiet, distance]
	print("Moving draw %s speed %.3f miss %.3f nock %.4f" % [label, peak, error, nock_error])
	print("Rear shot %s start %.3f aim %.5f" % [label, launch_speed, aim_error])
	_check(launch_speed <= 8. and aim_error < .002, label + " abrupt turn or missed bearing")
	_check(seen and releases.size() == 1, label + " missing draw or release")
	var expected: float = volley.RELEASE / (2.38 * actor.bones.tempo())
	_check(absf((release_frame + 1) * dt - expected) < dt, label + " shifted release")
	_check(peak < 17. and error < .1 and nock_error < .001, label + " aim")
	actor.free()
	target.free()


func _swing(id: String, card: Dictionary, paths: Dictionary) -> void:
	var actor := ACTOR.new()
	root.add_child(actor)
	actor.spawn({"hero_id": id, "id": "0", "x": 0., "z": 0.}, false)
	actor.set_process(false)
	actor.attire.refresh(
		[],
		card.role,
		card.title,
		{
			"starter_armor": card.get("starter_armor", card.armor_type),
			"starter_prop": card.starter_prop
		}
	)
	var relics = actor.attire.relics
	var volley = relics.volley
	var hand: MeshInstance3D = relics.hand
	var support := actor.rig.find_child("WristL", true, false) as Node3D
	var head := actor.rig.find_child("Cowl", true, false) as Node3D
	var fit: Vector3 = FIT[actor.kind]
	var closest := 99.
	var tick := 0
	var slip := 0.
	var label: String = id + " " + card.title
	var hunter: bool = card.starter_prop == "Longbow"
	var model: String = {"Skald": "Songbow", "Ironbound": "Wardpick", "Oathkeeper": "Dawnsteel"}.get(card.title, card.starter_prop)
	if card.title == "Frostblade":
		model = {"kest": "RookTalon", "fenn": "ReefGlass", "vara": "RimeQuill"}[id]
	_check(hand.mesh != null and hand.mesh == relics.library.get(model), label + " starter model")
	if model != card.starter_prop:
		var kit := {"starter_armor": card.get("starter_armor", card.armor_type), "starter_prop": card.starter_prop}
		var item := {"slot": "main_hand", "form": card.starter_prop, "rarity": "rare", "role": card.role, "equipped": true}
		var decoration := hand.get_node("FittedMainHand") as MeshInstance3D
		var fitted: String = model if card.title in ["Skald", "Oathkeeper"] else card.starter_prop
		actor.attire.refresh([item], card.role, card.title, kit)
		_check(hand.mesh == relics.library[fitted] and decoration.visible, label + " equipped model")
		var alternate: String = {"Skald": "chain", "Oathkeeper": "cleave", "Ironbound": "ward"}.get(card.title, "")
		if alternate:
			var profile := decoration.mesh.get_aabb()
			var other: Dictionary = paths[alternate]
			var starter := {"starter_armor": other.get("starter_armor", other.armor_type), "starter_prop": other.starter_prop}
			var borrowed := item.duplicate()
			borrowed.role = other.role
			actor.attire.refresh([borrowed], other.role, other.title, starter)
			_check(hand.mesh == relics.library[card.starter_prop], label + " career swap")
			_check(decoration.mesh.get_aabb() != profile, label + " shared weapon trim")
			actor.attire.refresh([item], card.role, card.title, kit)
			_check(hand.mesh == relics.library[fitted] and decoration.mesh.get_aabb() == profile, label + " equipped model after swap")
		actor.attire.refresh([], card.role, card.title, kit)
		_check(hand.mesh == relics.library[model] and not decoration.visible, label + " starter restored")
	_check(volley.active == hunter, label + " equipped arc")
	_check(is_instance_valid(volley.quiver) == hunter, label + " bow equipment")
	if hunter:
		var body: Node3D = relics.charm.get_parent()
		var mantle := body.get_node("Mantle") as Node3D
		_check(volley.quiver.get_parent() == (mantle if mantle.visible else body), label + " back mount")
		_check(volley.quiver.layers == hand.layers, label + " light layers")
		_check(volley.quiver.is_visible_in_tree(), label + " visible quiver")
	actor.facing_target = true
	actor.aim = Vector3.BACK * 4.
	var vertices := PackedVector3Array()
	for i in hand.mesh.get_surface_count():
		vertices.append_array(hand.mesh.surface_get_arrays(i)[Mesh.ARRAY_VERTEX])
	var accessory: MeshInstance3D = relics.harness._left
	if hunter:
		var item := {"slot": "off_hand", "form": "Longbow", "rarity": "rare", "role": card.role, "equipped": true}
		var kit := {"starter_armor": card.get("starter_armor", card.armor_type), "starter_prop": card.starter_prop}
		actor.attire.refresh([item], card.role, "Skald" if card.title == "Pine Hunter" else "Pine Hunter", kit)
		var alternate := accessory.mesh
		actor.attire.refresh([], card.role, "Frostblade", {"starter_armor": "Leather", "starter_prop": "Icebrand"})
		_check(accessory.get_parent() == support and not accessory.visible, label + " reset off-hand")
		actor.attire.refresh([], "Tank", "Mill Warden", {"starter_armor": "Mail", "starter_prop": "Stonecut"})
		relics.harness.animate(true)
		_check(not accessory.visible and accessory.get_parent() == support, label + " failed to stow shield")
		relics.harness.animate(false)
		_check(accessory.visible, label + " failed to restore shield")
		actor.attire.refresh([item], card.role, card.title, kit)
		_check(accessory.mesh != null and accessory.mesh != alternate, label + " horn and lure share a mesh")
		_check(accessory.get_parent() == volley.quiver, label + " blocked drawing hand")
		relics.harness.animate(true)
		_check(accessory.is_visible_in_tree(), label + " lost quiver accessory while working")
		relics.harness.animate(false)
	var releases: Array[Vector3] = []
	actor.spell_release.connect(func(at: Vector3, _tint: Color): releases.append(at))
	var tests := [60, 24, 120] if hunter else [60]
	for hz in tests:
		for frame in 22:
			actor._process(1. / hz)
		releases.clear()
		actor.attack = 1.
		var count := 0
		var draws := 0
		var checked := false
		var rig: Skeleton3D = actor.bones
		var wrist := rig.find_bone("WristL")
		var previous := rig.get_bone_pose_rotation(wrist)
		var peak := 0.
		var orientation := rig.get_bone_global_pose(wrist).basis.get_rotation_quaternion()
		var hand_peak := 0.
		for frame in hz:
			actor._process(1. / hz)
			# The test steps animation on demand without a normal render pass.
			for link in actor.bones._links:
				link.on_skeleton_update()
			actor.bones._apply()
			if hunter:
				var current := rig.get_bone_pose_rotation(wrist)
				peak = maxf(peak, previous.angle_to(current))
				previous = current
				var palm_frame := rig.get_bone_global_pose(wrist).basis.get_rotation_quaternion()
				hand_peak = maxf(hand_peak, orientation.angle_to(palm_frame))
				orientation = palm_frame
			var at := head.global_transform.affine_inverse() * hand.global_transform
			if hz == 60:
				var center := Vector3.UP * fit.x
				for i in range(0, vertices.size(), 4):
					var radius := (at * vertices[i] - center).length()
					if radius < closest:
						closest = radius
						tick = frame
			if hunter and volley._arrow.visible:
				var nock: Vector3 = hand.to_global(volley._nock)
				var tip: Vector3 = volley._arrow.to_global(Vector3.LEFT * volley.LENGTH)
				var axis := (tip - nock).normalized()
				var bounds := accessory.global_transform * accessory.get_aabb()
				_check(accessory.is_visible_in_tree() and bounds.grow(.04).intersects_segment(nock, tip) == null, label + " arrow struck off-hand")
				var rest: Vector3 = hand.to_global(volley.REST)
				_check(volley._arrow.global_position.distance_to(nock) < .0001, label + " loose arrow")
				_check((rest - nock).cross(axis).length() < .015, label + " missed arrow rest")
				_check(axis.dot(Vector3.BACK) > .985 and tip.z > rest.z + .15, label + " short draw")
				draws += 1
			if hunter and releases.size() == 1 and not checked:
				var tip: Vector3 = hand.to_global(volley.tip())
				_check(not volley._arrow.visible, label + " retained shaft")
				_check(tip.distance_to(releases[0]) < .0001, label + " missed handoff")
				checked = true
			if not hunter or actor.attack < .49 or actor.attack > .77:
				continue
			var point := hand.to_global(volley._nock)
			var palm := support.to_global(Vector3(-.024, -.323, .132))
			slip = maxf(slip, palm.distance_to(point))
			count += 1
			for line: Node3D in volley._strings:
				_check(
					line.to_global(Vector3.DOWN * .5).distance_to(point) < .0001,
					label + " split arc"
				)
		if hunter:
			_check(peak * hz < 26., label + " draw wrist snapped %.2f° at %d Hz" % [rad_to_deg(peak), hz])
			_check(hand_peak * hz < 55., label + " palm flipped %.2f° at %d Hz" % [rad_to_deg(hand_peak), hz])
			_check(
				releases.size() == 1 and releases[0].is_finite(),
				label + " expected one release at %d Hz" % hz
			)
			_check(draws >= 3 and checked, label + " incomplete draw")
			_check(count >= 2 and slip < .0001, label + " lost palm contact")
			_check(volley._nock == volley.CENTER and not volley._wisp.visible, label + " rest")
	if hunter:
		actor.attack = .6
		actor._process(1. / 60.)
		_check(volley._arrow.is_visible_in_tree(), label + " missing before class change")
		relics.fit({"prop": "Stonecut"}, "Tank")
		_check(not volley._arrow.visible, label + " arrow on class change")
		_check(not volley.quiver.visible, label + " quiver on class change")
		for line: Node3D in volley._strings:
			_check(not line.visible, label + " arc on class change")
		var previous: MeshInstance3D = volley.quiver
		relics.fit({"prop": "Longbow"}, "Damage")
		_check(volley.quiver == previous and previous.visible, label + " refit bow")
		for line: Node3D in volley._strings:
			_check(line.visible, label + " arc on refit")
	_check(
		closest > fit.y * 1.18 and closest < 20., label + " face clearance on frame " + str(tick)
	)
	if hunter or card.title == "Fen Druid":
		print(label, " clearance ", closest, " tick ", tick, " palm drift ", slip)
	actor.free()
