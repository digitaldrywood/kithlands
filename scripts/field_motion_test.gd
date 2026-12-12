extends SceneTree
## godot --headless --path godot --script "$PWD/scripts/field_motion_test.gd"
## Visual state regressions, independent of combat rules and player saves.

const Actor := preload("res://field_actor.gd")
var failed := false


func check(condition: bool, label: String) -> void:
	if not condition:
		push_error(label)
		failed = true


func _initialize() -> void:
	call_deferred("run")


func advance(actor: Node3D, frames: int) -> void:
	for i in frames:
		actor._process(1. / 60.)


func run() -> void:
	var menu := CanvasLayer.new()
	root.add_child(menu)
	var actor := Actor.new()
	root.add_child(actor)
	actor.set_process(false)
	actor.spawn({"id": "0", "hero_id": "alden", "x": 0., "z": 0.}, false)
	actor.attire.refresh(
		[], "Tank", "Mill Warden", {"starter_armor": "Mail", "starter_prop": "Stonecut"}
	)
	var job = actor.bones.job
	var site := {"kind": "gather", "x": 1.8, "z": 0.}
	# The server has stopped at the node while the client is still catching up.
	actor.goal = Vector3.RIGHT
	actor.collect(site)
	advance(actor, 19)
	check(job.weight > .9 and not actor.attire.relics.hand.visible, "arrival skipped picking")
	actor.goal = Vector3.RIGHT * 1.44
	advance(actor, 20)
	check(job.weight == 0. and actor.attire.relics.hand.visible, "departing should interrupt work")
	for kind in ["fish", "mine", "cook", "alchemy", "forge", "craft"]:
		site.kind = kind
		if kind in ["mine", "fish"]:
			actor.channel(kind, site, false)
		else:
			menu.show()
			actor.handcraft(site, menu)
			advance(actor, 30)
			check(job.weight == 0., "craft consumed behind menu")
			menu.hide()
		advance(actor, 22)
		check(job.weight == 1. and job._tool.visible, kind + " missing held prop")
		var raised: Vector3 = job.lead
		advance(actor, 21)
		check(raised.distance_to(job.lead) > .04, kind + " motion missing")
		actor.channel("", {}, false)
		advance(actor, 84)
		check(job.weight == 0. and not job._tool.visible, kind + " incomplete release")
	var skeleton: Skeleton3D = actor.bones
	for side in ["L", "R"]:
		var ankle := skeleton.find_bone("Sole" + side)
		var at := skeleton.get_bone_global_pose(ankle).origin
		check(absf(at.y - .114) < .01, "idle foot off the ground")
	actor.down = true
	advance(actor, 55)
	check(actor.bones.fallen > .99 and not actor.attire.relics.hand.visible, "fall incomplete")
	actor.down = false
	advance(actor, 55)
	check(actor.bones.fallen == 0. and actor.attire.relics.hand.visible, "revival incomplete")
	# Exercise the rendered hair and both weights without depending on a clock.
	var cloth = actor._drape
	check(actor.rig.find_child("Wisps", true, false) != null, "missing groom")
	for i in 40:
		actor.rotation.y += .085
		cloth.advance(.016, 1.)
		if i == 5:
			check(cloth._lift.z > cloth._swing.z, "plaits should respond before a heavy cloak")
	check(cloth._swing.x > .5 and cloth._lift.x > .45, "turn lost angular drag")
	cloth.advance(1.2, 0.)
	for i in 80:
		cloth.advance(.017, 0.)
	check(cloth._swing.length() < .01 and cloth._lift.length() < .01, "cloth failed to settle")
	actor.free()
	for shape in ["bat", "archivist", "slime", "boss", "wolf", "goblin"]:
		var foe := Actor.new()
		root.add_child(foe)
		foe.spawn({"id": "1", "kind": shape, "model": shape, "x": 0., "z": 0.}, true)
		var mass := foe.rig.basis.determinant()
		foe.goal = Vector3.RIGHT
		foe.attack = 1.
		advance(foe, 8)
		check(is_equal_approx(mass, foe.rig.basis.determinant()), shape + " lost elite volume")
		foe.free()
	menu.free()
	if not failed:
		print("Field motion passed — arrival, 6 tools, interruption, soles, revival, 6 enemy rigs")
	quit(int(failed))
