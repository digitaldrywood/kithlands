extends SceneTree
## godot --headless --path godot --script "$PWD/scripts/field_stride_test.gd"
## Drive exactly spaced snapshots and inspect rendered bone poses.
const Actor := preload("res://field_actor.gd")
var failed := false


func _initialize() -> void:
	call_deferred("run")


func check(ok: bool, issue: String) -> void:
	if not ok:
		failed = true
		push_error(issue)


func walk(id: String, ticks: int) -> void:
	var hero := Actor.new()
	root.add_child(hero)
	hero.set_process(false)
	var sample := {"hero_id": id, "id": "0", "hp": 12, "status": "", "x": 0., "z": 0.}
	hero.spawn(sample, false)
	var bones: Skeleton3D = hero.bones
	var rest := {}
	var worst := 0.
	var max_change := 0.
	var plants := 0
	for frame in range(360):
		if frame % ticks == 0:
			if frame >= 60 and frame < 300:
				sample.x += (4.6 if frame < 180 else 2.2) * ticks / 60.
			hero.update(sample, true, 0., null)
		var before := hero.position
		hero._process(1. / 60.)
		check(hero.position.x <= sample.x + .0001, id + " ran beyond waypoint")
		if frame >= 120 and frame < 175:
			max_change = maxf(max_change, absf((hero.position.x - before.x) * 60. - 4.6))
		for leg in hero.bones._legs:
			if not leg.fixed:
				rest.erase(leg.foot)
				continue
			var ankle := bones.global_transform * bones.get_bone_global_pose(leg.foot).origin
			if rest.has(leg.foot):
				worst = maxf(worst, ankle.distance_to(rest[leg.foot]))
				plants += 1
			rest[leg.foot] = ankle
	check(plants > 55, id + " missing support steps")
	check(worst < .016, id + " stance drift " + str(worst))
	check(max_change < .54, id + " speed ripple " + str(max_change))
	check(hero.position.x == hero.goal.x and hero.motion < .002, id + " did not settle")
	var turned := false
	for frame in 46:
		if frame % 6 == 0:
			hero.update(sample, true, 0., hero.position + Vector3.FORWARD)
		hero._process(1. / 60.)
		for leg in hero.bones._legs:
			turned = turned or bones.get_bone_global_pose(leg.foot).origin.y > .145
	check(turned, id + " pivot dragged both feet")
	print(
		id,
		" ",
		ticks,
		" frames/packet, ",
		plants,
		" samples, drift ",
		snappedf(worst, .0001),
		"m, speed deviation ",
		snappedf(max_change, .0001),
		"m/s"
	)
	hero.free()


func creature(kind: String) -> void:
	var actor := Actor.new()
	root.add_child(actor)
	actor.set_process(false)
	var record := {
		"id": "test",
		"kind": kind,
		"model": kind,
		"name": kind,
		"x": 0.,
		"z": 0.,
		"hp": 7,
		"cast": "",
		"level": 1
	}
	actor.spawn(record, true)
	actor.update(record, false, 1., null)
	var scale_at_rest := actor.rig.scale
	for i in 36:
		actor._process(1. / 60.)
	check(actor._creature._cycle == 0., kind + " walked during rest")
	for i in 36:
		if i % 6 == 0:
			record.x -= .12
			actor.update(record, true, 1., null)
		actor._process(1. / 60.)
	check(actor._creature._cycle > 0., kind + " stride stalled")
	record.hp = 0
	for i in 80:
		if i % 6 == 0:
			actor.update(record, false, 1., null)
		actor._process(1. / 60.)
		if i == 15:
			check(
				actor.visible and not actor.badge.visible and not actor.ring.visible,
				kind + " no fall"
			)
	check(not actor.visible, kind + " defeated model remained")
	record.hp = 7
	actor.update(record, false, 1., null)
	check(
		actor.visible and actor.rig.scale.is_equal_approx(scale_at_rest),
		kind + " failed to respawn"
	)
	actor.free()


func run() -> void:
	for id in ["alden", "brin", "sol", "kest", "mira", "rook", "vara", "oren"]:
		walk(id, 6)
	walk("alden", 18)
	for kind in ["wolf", "goblin", "slime", "bat", "boss", "archivist"]:
		creature(kind)
	if not failed:
		print("Stride passed: foot support, cadence, pivots, six falls and respawn")
	quit(int(failed))
