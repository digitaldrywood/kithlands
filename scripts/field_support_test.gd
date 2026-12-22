extends SceneTree
## godot --headless --path godot --script "$PWD/scripts/field_support_test.gd"

const CAREERS := preload("field_career_data.gd")
const ACTOR := preload("res://field_actor.gd")
const STEP := 1. / 60.
var failed := false
var drift := 0.
var min_block := 1.
var change := 0.
var builds := 0
var widest := {}
var peak_prop_turn := 0.
var offers := 0
var shields := {}


func _initialize() -> void:
	call_deferred("_run")


func check(ok: bool, label: String) -> void:
	if not ok:
		push_error(label)
		failed = true


func _check_patient() -> void:
	var caster := {"role": "Healer", "id": "2", "hp": 10, "incoming_heal": 4, "tactic": {"order_target": "foe"}}
	var tank := {"id": "0", "hp": 8, "x": 3., "z": 0., "incoming_heal": 10}
	var ally := {"id": "1", "hp": 6, "x": 1., "z": 4., "incoming_heal": 3}
	var foe := {"foe": {"x": 0., "z": -2., "hp": 14}}
	check(ACTOR.party_focus(caster, foe, null, [caster]) == Vector3(0., 0., -2.), "self heal lost enemy")
	check(ACTOR.party_focus(caster, foe, null, [tank, ally, caster]) == Vector3(2., 0., 2.), "group heal direction")
	ally.hp = 0
	var focus: Vector3 = ACTOR.party_focus(caster, foe, null, [ally, caster, tank])
	check(focus == Vector3.RIGHT * 3., "single living patient")
	for hz in [24, 60, 120]:
		var a := ACTOR.new()
		root.add_child(a)
		a.set_process(false)
		a.spawn({"id": "2", "hero_id": "mira", "x": 0., "z": 0.}, false)
		var patient := Node3D.new()
		root.add_child(patient)
		patient.position = focus
		a.facing_target = true
		a.aim = focus
		for frame in hz:
			a._process(1. / hz)
		check(a.global_basis.z.dot(Vector3.RIGHT) > .99, "wind-up facing")
		a.aim = Vector3.FORWARD
		a.gesture("mend", "", patient)
		patient.position.z = 1.
		var releases := 0
		for frame in hz:
			a._process(1. / hz)
			if a.bones.support.released:
				releases += 1
				check(a.global_basis.z.dot(patient.position.normalized()) > .99, "lost moving patient")
		check(releases == 1, "missing or repeated release")
		check(a.global_basis.z.dot(Vector3.FORWARD) > .99, "did not resume combat")
		patient.free()
		a.free()


func _lesson(id: String, card: Dictionary) -> void:
	var actor := preload("res://founding.gd").PreviewActor.new()
	root.add_child(actor)
	actor.set_process(false)
	actor.spawn({"id": id, "hero_id": id, "x": 0., "z": 0.}, false)
	actor.attire.refresh([], card.role, card.title, card)
	actor.rotation.y = .78
	actor._process(STEP)
	var label: String = id + "/" + card.title
	var healing: bool = card.role == "Healer"
	var expected: bool = healing or actor.attire.relics.caster
	var origins: Array[Vector3] = []
	var record := func(at: Vector3, _color: Color): origins.append(at)
	actor.spell_release.connect(record)
	actor.mend_release.connect(record)
	for quiet in [true, false]:
		origins.clear()
		actor.play_lesson(healing, quiet)
		for tick in 110:
			actor._process(STEP)
		check(not actor.practicing, label + " lesson did not end")
		check(origins.size() == int(expected), label + " release count")
		if quiet or not expected:
			check(actor._effects == null, label + " unwanted trail")
			continue
		if not actor._effects or actor._effects.get_child_count() != 1:
			check(false, label + " missing shot")
			continue
		var shot: MeshInstance3D = actor._effects.get_child(0)
		check(shot.global_position.distance_to(origins[0]) < .001, label + " displaced release")
		check((shot.name == "Shot_arrow") == actor.bones.volley.active, label + " arrow type")
		actor.rotation.y += .2
		check(shot.global_position.distance_to(origins[0]) < .001, label + " rotating trail")
		actor.cancel_lesson()
		check(not shot.visible and shot.is_queued_for_deletion(), label + " old trail retained")
	actor.free()


func _run() -> void:
	_check_patient()
	var roster := CAREERS.roster()
	var classes := CAREERS.classes(roster)
	for hero in roster:
		for trait_name in hero.paths:
			var card: Dictionary = classes[trait_name].duplicate()
			card.starter_armor = card.get("starter_armor", card.armor_type)
			_lesson(hero.id, card)
			if card.role == "DPS":
				continue
			_check_build(hero.id, card)
			builds += 1
	print(
		(
			"Support builds %d, minimum shield forward %.3f, peak wrist turn %.2f rad, slide %.6f m"
			% [builds, min_block, change, drift]
		)
	)
	print("Maximum palm-to-prop distance in mm ", widest)
	print("Offers ", offers, ", peak prop turn ", peak_prop_turn)
	check(shields.size() == 8, "Starter shield designs missing")
	check(offers == 48, "Missing healer releases")
	check(peak_prop_turn < .55, "Off-hand spun during cast")
	check(builds == 25, "Missing classes")
	check(min_block > .65, "Guard turned shield away")
	check(drift < .002, "A planted ankle slipped")
	check(change < .42, "Sudden wrist turn")
	quit(1 if failed else 0)


func _check_build(id: String, card: Dictionary) -> void:
	var a := ACTOR.new()
	root.add_child(a)
	a.set_process(false)
	a.spawn({"id": "0", "hero_id": id, "x": 0., "z": 0.}, false)
	var bones: Skeleton3D = a.bones
	var build := id + "/" + str(card.title)
	var guarding: bool = card.role == "Tank"
	var sparks: Array[Vector3] = []
	a.mend_release.connect(func(at: Vector3, _tint: Color): sparks.append(at))
	a.facing_target = true
	a.aim = Vector3.BACK
	var gear := {
		"equipped": true, "role": card.role, "slot": "off_hand", "rarity": "rare", "level": 9
	}
	var starter: Mesh
	var buckler: bool = card.starter_prop == "Stonecut"
	for kit in [[], [gear]]:
		a.attire.refresh(kit, card.role, card.title, card)
		var off_hand: MeshInstance3D = a.attire.relics.harness._left
		if kit or buckler:
			check(off_hand.visible and off_hand.mesh != null, build + " missing off-hand")
			_grip(off_hand, card.title)
		if buckler:
			if kit:
				check(off_hand.mesh != starter, build + " real shield not fitted")
			else:
				starter = off_hand.mesh
				var geometry := starter.get_faces()
				for other in shields:
					check(shields[other] != geometry, build + " repeats " + other)
				shields[build] = geometry
				check(not a.attire._worn.details.has("off_hand"), build + " cosmetic counted as gear")
		for grade in [-.16, .16]:
			bones.footing = func(p: Vector3) -> float: return p.z * grade
			for i in 65:
				a._process(STEP)
			var feet := {}
			for leg in bones._legs:
				feet[leg.foot] = bones.get_bone_global_pose(leg.foot).origin
			var wrist := bones.find_bone("WristL")
			var previous := bones.get_bone_pose_rotation(wrist)
			var prop: MeshInstance3D = a.attire.relics.harness._left
			var carried := prop.transform
			var last := bones.get_bone_global_pose(wrist).basis * prop.basis
			sparks.clear()
			a.gesture("guard" if guarding else "mend")
			a.gesture("technique")
			for frame in 55:
				a._process(STEP)
				var current := bones.get_bone_pose_rotation(wrist)
				change = maxf(change, previous.angle_to(current))
				previous = current
				for foot in feet:
					var now := bones.get_bone_global_pose(foot).origin
					drift = maxf(drift, now.distance_to(feet[foot]))
				if not guarding:
					var palm := bones.get_bone_global_pose(wrist)
					var facing := palm.basis * prop.basis
					if kit:
						var angle := facing.get_rotation_quaternion().angle_to(last.get_rotation_quaternion())
						peak_prop_turn = maxf(peak_prop_turn, angle)
						last = facing
					if bones.support.released:
						offers += 1
						var hand := palm * Vector3(-.024, -.323, .132)
						check(hand.x < -.3 and hand.z > .36, build + " obscured face")
						check(sparks.size() == 1, build + " missing healing spark")
						if sparks.size() == 1:
							_check_origin(bones, prop, sparks[0], build)
						if kit:
							_grip(prop, card.title)
							if card.starter_prop == "Stonecut":
								check(facing.z.normalized().z > .8, build + " turned shield away")
							elif card.starter_prop == "Linden":
								check(facing.z.y > .8, build + " dropped book")
							else:
								check(facing.y.y > .9, build + " inverted lantern")
				if frame == 14:
					check(bones.support.weight > .95 and a.attack == 0., build + " lost gesture")
					if guarding and (kit or buckler):
						var shield: MeshInstance3D = a.attire.relics.harness._left
						check(shield.visible, build + " missing shield")
						var normal := shield.global_basis.z.normalized()
						min_block = minf(min_block, normal.dot(a.global_basis.z))
			check(sparks.size() == (0 if guarding else 1), build + " healing release count")
			check(carried.is_equal_approx(prop.transform), build + " changed carry")
			check(
				bones.support.weight == 0. and bones.support.hips.is_zero_approx(),
				build + " stalled"
			)
		if card.title == "Oathkeeper":
			_check_handoff(a, build)
	if buckler:
		a.attire.refresh([], card.role, card.title, card)
		check(a.attire.relics.harness._left.mesh == starter, build + " missing starter after unequip")
	a.gesture("attack")
	a._process(STEP)
	var clock := a.attack
	a.gesture("mend")
	check(a.attack == clock and clock > 0., build + " interrupted attack")
	a.free()


func _check_origin(bones: Skeleton3D, prop: MeshInstance3D, point: Vector3, build: String) -> void:
	check(point.is_finite(), build + " cancelled release")
	var palm := bones.get_bone_global_pose(bones.find_bone("WristL"))
	var local := palm.affine_inverse() * bones.to_local(point)
	if bones.career == "Oathkeeper" and prop.visible:
		var face := prop.transform.affine_inverse() * local
		check(face.z > .10 and face.z < .25, build + " spark behind or beyond shield")
		check(Vector2(face.x, face.y).length() < .05, build + " spark off shield center")
	else:
		check(local.distance_to(Vector3(-.024, -.323, .132)) < .2, build + " loose spark")


func _check_handoff(a: Node3D, build: String) -> void:
	var recipient := Node3D.new()
	root.add_child(recipient)
	recipient.position = a.position + Vector3.BACK * 3.
	a.facing_target = true
	a.aim = a.position + Vector3.RIGHT * 4.
	var releases: Array[Vector3] = []
	var contacts: Array[Vector3] = []
	var cast := func(at: Vector3, _tint: Color):
		releases.append(at)
		check(a.basis.z.normalized().dot(a.position.direction_to(recipient.position)) > .98, build + " turned away before release")
		_check_origin(a.bones, a.attire.relics.harness._left, at, build)
	var strike := func(at: Vector3):
		contacts.append(at)
		check(a.basis.z.normalized().dot(a.position.direction_to(recipient.position)) > .98, build + " turned away before contact")
	a.spell_release.connect(cast)
	a.melee_contact.connect(strike)
	_check_turn(a, build, recipient, releases, contacts, 24, false)
	for hz in [24, 30, 60, 120]:
		_check_turn(a, build, recipient, releases, contacts, hz)
	recipient.free()
	a.facing_target = false
	a.spell_release.disconnect(cast)
	a.melee_contact.disconnect(strike)
	var interrupted: Array[Vector3] = []
	var mark := Node3D.new()
	root.add_child(mark)
	a.gesture("attack", "leaf")
	a.spell_recipient = mark
	a.spell_release.connect(func(p: Vector3, _tone: Color): interrupted.append(p), CONNECT_ONE_SHOT)
	mark.position = a.position - a.basis.z * 3.
	a._process(1. / 60.)
	a.gesture("attack")
	check(interrupted == [Vector3.INF], build + " carried a cast into melee")
	a.melee_recipient = mark
	var turns: Array[Vector3] = []
	a.melee_contact.connect(func(p: Vector3): turns.append(p), CONNECT_ONE_SHOT)
	for tick in 60:
		mark.position = a.position - a.basis.z * 3.
		a._process(1. / 60.)
	check(turns.size() == 1 and turns[0].is_finite(), build + " stalled on moving target")
	mark.free()


func _check_turn(a: Node3D, build: String, recipient: Node3D, releases: Array[Vector3], contacts: Array[Vector3], hz: int, reverse := true) -> void:
	for shot in ["leaf", "", "leaf"]:
		releases.clear()
		contacts.clear()
		check(a.casts("attack", shot) == (shot != ""), build + " attack mode")
		a.gesture("attack", shot)
		if reverse:
			a.rotation.y = PI - .01
		elif shot:
			a.rotation.y = 0.
		if shot:
			a.spell_recipient = recipient
		else:
			a.melee_recipient = recipient
		for frame in hz:
			a._process(1. / hz)
			if reverse and frame == 0:
				check(a.basis.z.z < .5, build + " snapped to target in one frame")
		if shot:
			check(releases.size() == 1 and contacts.is_empty(), build + " ranged attack")
		else:
			check(releases.is_empty() and contacts.size() == 1, build + " melee fallback")
		check(a.spell_recipient == null and a.melee_recipient == null and a.basis.z.x > .98, build + " did not recover focus")


func _grip(item: MeshInstance3D, title: String) -> void:
	var faces := item.mesh.get_faces()
	var palm := item.transform.affine_inverse() * Vector3(-.024, -.323, .132)
	var gap := INF
	for i in range(0, faces.size(), 3):
		for j in 3:
			var p := Geometry3D.get_closest_point_to_segment(
				palm, faces[i + j], faces[i + (j + 1) % 3]
			)
			gap = minf(gap, p.distance_to(palm))
	widest[title] = maxf(widest.get(title, 0.), snappedf(gap * 1000, .1))
	check(gap < .03, title + " off-hand disconnected")
