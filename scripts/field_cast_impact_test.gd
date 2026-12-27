extends SceneTree
## Verify actual recipient selection, simultaneous chains and reduced motion.
const Impact := preload("res://cast_impact.gd")
var failures := 0


class Recipient extends Node3D:
	var hostile := true
	var anchor_height := 1.9


func check(ok: bool, message: String) -> void:
	if not ok:
		push_error(message)
		failures += 1


func _initialize() -> void:
	call_deferred("_run")


func _run() -> void:
	var first := Recipient.new()
	var second := Recipient.new()
	root.add_child(first)
	root.add_child(second)
	var actors := {"1": second}
	var swing := {"actor": "1", "kind": "attack"}
	var text := preload("res://combat_text.gd")
	second.rotation.y = PI / 2.
	check(text._incoming(actors, swing, first, true).is_equal_approx(Vector3.LEFT), "overlapping contact")
	check(text._incoming(actors, swing, first, false) == Vector3.ZERO, "cancelled contact")
	second.position = Vector3.RIGHT
	check(text._incoming(actors, swing, first, true) == Vector3.RIGHT, "attacker direction")
	check(text._incoming({}, swing, first, true) == Vector3.ZERO, "missing attacker")
	var party := [{"id":"2", "class_name":"Pine Hunter"}, {"id":"1", "class_name":"Mill Warden"}]
	var spark := {"actor":"2", "kind":"spark", "amount":25}
	var link := {"actor":"2", "kind":"link", "amount":8}
	for hit in [
		{"actor":"1", "kind":"link", "amount":11},
		{"actor":"2", "kind":"attack", "amount":8},
		{"actor":"2", "kind":"spark", "amount":0},
		{"actor":"bat", "kind":"spark", "amount":30}
	]:
		Impact.land(first, hit, party, false)
	first.hostile = false
	Impact.land(first, spark, party, false)
	check(first.get_child_count() == 0, "wrong source, target or action")
	first.hostile = true
	Impact.land(first, spark, party, false)
	var main = first.get_node("CastImpact")
	check(main.paint.shader.get_shader_uniform_list().any(func(info): return info.name == "incoming"), "impact shader failed to compile")
	check(main.paint.get_shader_parameter("style") == 2, "hunter impact")
	check(main.mesh.get_faces().size() == 744, "triangle budget")
	check(is_equal_approx(main.position.y, first.anchor_height * .55), "contact height")
	check(second.get_child_count() == 0, "invented a second recipient")
	main.call("_process", .07)
	Impact.land(first, link, party, false)
	Impact.land(first, spark, party, false)
	Impact.land(second, spark, party, false)
	var bounce = second.get_node("CastImpact")
	check(main.mesh == bounce.mesh and main.paint != bounce.paint, "shared geometry, separate clocks")
	check(main.elapsed == .07 and bounce.elapsed == 0., "overlapping hit restarted")
	main.call("_process", .52)
	check(not main.visible and not main.is_processing() and bounce.visible, "independent expiry")
	party[0].class_name = "Frostblade"
	Impact.land(first, spark, party, true)
	check(main.visible and main.paint.get_shader_parameter("style") == 1, "frost impact")
	check(main.paint.get_shader_parameter("still"), "reduced motion")
	main.call("_process", 1.)
	party[0].class_name = "Ember Mage"
	Impact.land(first, spark, party, false)
	check(main.paint.get_shader_parameter("style") == 0, "ember impact")
	check(not main.paint.get_shader_parameter("still"), "stale reduced setting")
	check(first.get_child_count() == 1, "per-cast allocation")
	var incoming := Vector3(1., 0., -3.)
	var shot := {"actor":"0", "kind":"attack", "projectile":"leaf", "amount":6}
	Impact.land(first, shot, party, false, incoming)
	check(main.paint.get_shader_parameter("style") == 0, "basic erased a spell")
	main.call("_process", 1.)
	party[0].class_name = "Skald"
	for quiet in [false, true]:
		Impact.land(first, shot, party, false, incoming)
		Impact.land(first, spark, party, quiet)
		check(main.paint.get_shader_parameter("style") == Impact.CHORD, "chord failed to replace shot")
		check(main.paint.get_shader_parameter("still") == quiet, "chord motion setting")
		main.call("_process", .39)
		Impact.land(first, shot, party, false, incoming)
		check(main.visible and main.elapsed == .39, "shot interrupted chord")
		check(main.mesh == bounce.mesh and first.get_child_count() == 1, "extra chord geometry")
		main.call("_process", .20)
		check(not main.visible and not main.is_processing(), "chord failed to expire")
	var slash := {"actor":"1", "kind":"slash", "amount":20}
	Impact.land(first, spark, party, false)
	Impact.land(first, slash, party, false)
	check(main.paint.get_shader_parameter("style") == Impact.CHORD, "strike erased a fresh chord")
	main.call("_process", 1.)
	for job in Impact.SLAMS:
		party[1].class_name = job
		for quiet in [true, false]:
			var point := first.to_global(Vector3(.075, 1., .045))
			Impact.land(first, slash, party, quiet, incoming, point)
			check(main.global_position.is_equal_approx(point), "blade contact " + job)
			check(main.visible and main.paint.get_shader_parameter("style") == Impact.SLAMS[job], job)
			check(main.paint.get_shader_parameter("still") == quiet, "motion " + job)
			check(main.paint.get_shader_parameter("incoming") == incoming, "bearing " + job)
			main.call("_process", .1)
			Impact.land(first, shot, party, false)
			Impact.land(first, slash, party, false)
			check(main.elapsed == .1 and first.get_child_count() == 1, "overlap " + job)
			main.call("_process", .37)
			check(not main.visible and not main.is_processing(), "expiry " + job)
	party[0].class_name = "Pine Hunter"
	var arrow := spark.merged({"projectile":"arrow"})
	Impact.land(first, arrow, party, false, incoming)
	check(main.position.is_equal_approx(Vector3.UP * first.anchor_height * .55), "stale blade contact")
	check(main.paint.get_shader_parameter("style") == Impact.ARROW, "single ranger shot")
	check(main.paint.get_shader_parameter("contact_color") == Impact.Feedback.SHOTS.arrow[0], "arrow tint")
	Impact.land(first, arrow.merged({"branches":[link]}), party, false, incoming)
	check(main.paint.get_shader_parameter("style") == 2, "ricochet start")
	main.call("_process", 1.)
	Impact.land(first, arrow.merged({"bounce_from":"other"}), party, false, incoming)
	check(main.paint.get_shader_parameter("style") == 2, "ricochet arrival")
	main.call("_process", 1.)
	party[0].class_name = "Field Alchemist"
	Impact.land(second, link, party, true)
	check(bounce.paint.get_shader_parameter("style") == 2, "mirror erased hunter spark")
	bounce.call("_process", 1.)
	var third := Recipient.new()
	root.add_child(third)
	Impact.land(third, spark, party, false)
	Impact.land(third, link.merged({"passive":true}), party, false)
	Impact.land(third, link.merged({"amount":0}, true), party, false)
	check(third.get_child_count() == 0, "false mirror response")
	Impact.land(first, shot, party, false, incoming)
	for recipient in [first, second, third]:
		Impact.land(recipient, link, party, true)
		var prism = recipient.get_node("CastImpact")
		check(prism.visible and prism.paint.get_shader_parameter("style") == Impact.PRISM, "mirror recipient")
		check(prism.paint.get_shader_parameter("still"), "mirror motion setting")
		prism.call("_process", .06)
		Impact.land(recipient, link, party, false)
		Impact.land(recipient, shot, party, false, incoming)
		check(prism.elapsed == .06, "mirror interrupted")
	main.call("_process", .5)
	check(not main.visible and bounce.visible, "mirror expiry per target")
	third.free()
	for key in ["leaf", "spring", "distillate", "sun", "acid", "tide", "stone", "arrow"]:
		first.hostile = key in ["leaf", "spring", "distillate", "sun", "arrow"]
		shot.kind = "attack" if first.hostile else "hit"
		shot.projectile = key
		Impact.land(first, shot, party, true, incoming)
		check(main.visible and main.paint.get_shader_parameter("still"), "missing quiet contact " + key)
		check(main.paint.get_shader_parameter("incoming") == incoming, "wrong direction " + key)
		var style := Impact.ARROW if key == "arrow" else Impact.CHIP if key == "stone" else Impact.SPLASH
		check(main.paint.get_shader_parameter("style") == style, "wrong reaction " + key)
		check(main.paint.get_shader_parameter("contact_color") == Impact.Feedback.SHOTS[key][0], "wrong color " + key)
		main.call("_process", .38)
		check(not main.visible, "long-lived contact " + key)
	for hostile in [true, false]:
		first.hostile = hostile
		var basic := {"actor":"1", "kind":"attack" if hostile else "hit", "amount":6}
		for quiet in [true, false]:
			Impact.land(first, basic, party, quiet)
			check(not main.visible, "swing without a contact pose")
			Impact.land(first, basic, party, quiet, incoming)
			check(main.visible and main.paint.get_shader_parameter("style") == Impact.CONTACT, "missing contact")
			check(main.paint.get_shader_parameter("still") == quiet, "contact motion setting")
			check(main.paint.get_shader_parameter("incoming") == incoming, "contact direction")
			var tint := Color("ffb444") if hostile else Color("ff592b")
			check(main.paint.get_shader_parameter("contact_color") == tint, "contact side")
			if hostile:
				Impact.land(first, slash, party, quiet, incoming)
				main.call("_process", .13)
				Impact.land(first, basic, party, quiet, incoming)
				check(main.elapsed == .13 and main.duration == .46, "basic displaced a strike")
				main.call("_process", .34)
			else:
				main.call("_process", .25)
			check(not main.visible and not main.is_processing(), "contact never expired")
			basic.passive = true
			Impact.land(first, basic, party, quiet, incoming)
			check(not main.visible, "passive damage triggered contact")
			basic.erase("passive")
	var protected := {"actor":"boss", "kind":"hit", "amount":50, "absorbed":50}
	for quiet in [false, true]:
		Impact.land(first, protected, party, quiet)
		check(main.visible and main.paint.get_shader_parameter("style") == Impact.WARD, "protected heavy hit")
		check(main.paint.get_shader_parameter("still") == quiet, "shield motion")
		Impact.land(first, {"actor":"boss", "kind":"hit", "amount":4, "projectile":"stone"}, party, quiet, incoming)
		check(main.paint.get_shader_parameter("style") == Impact.WARD, "basic erased protection")
		main.call("_process", .47)
		check(not main.visible, "shield never expired")
		Impact.land(first, protected.merged({"absorbed":0}, true), party, quiet)
		check(not main.visible, "false shield")
		Impact.land(first, protected.merged({"amount":0, "absorbed":1}, true), party, quiet)
		check(main.visible and main.paint.get_shader_parameter("style") == Impact.WARD, "full block")
		check(main.paint.get_shader_parameter("still") == quiet, "full block motion")
		main.call("_process", .47)
		check(not main.visible, "full block never expired")
	first.hostile = true
	for quiet in [false, true]:
		var counter := {"actor":"0", "kind":"interrupt", "amount":6}
		Impact.land(first, counter, party, quiet)
		check(not main.visible, "stun without a cast")
		counter.stopped_cast = "Gate barrage"
		Impact.land(first, counter, party, quiet)
		check(main.visible and main.paint.get_shader_parameter("style") == Impact.BREAK_CAST, "missing interrupted cast")
		check(main.paint.get_shader_parameter("still") == quiet, "interrupt motion")
		Impact.land(first, {"actor":"0", "kind":"slash", "amount":12}, party, quiet)
		check(main.paint.get_shader_parameter("style") == Impact.BREAK_CAST, "slash erased interrupt")
		main.call("_process", .47)
		check(not main.visible, "interrupt never expired")
	shot.passive = true
	Impact.land(first, shot, party, false)
	check(not main.visible and first.get_child_count() == 1, "passive contact or extra mesh")
	first.free()
	second.free()
	await process_frame
	print("Cast impact failures: ", failures)
	quit(1 if failures else 0)
