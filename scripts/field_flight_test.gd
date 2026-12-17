extends SceneTree
## Step real tweens deterministically through contact, motion and dismissal.
var failures := 0
const Feedback := preload("res://feedback.gd")


class ShotFeedback:
	extends Feedback
	var draws := 0

	func play_effect(id: String, _at := Vector2.INF, _trim := 0., _pitch := 0., _independent := false) -> void:
		if id == "bow":
			draws += 1


class Mark:
	extends Node3D
	var anchor_height := 2.


func _initialize() -> void:
	_run.call_deferred()


func check(ok: bool, message: String) -> void:
	if not ok:
		failures += 1
		push_error(message)


func _run() -> void:
	for kind in ["stone", "mend"]:
		for quiet in [true, false]:
			for mode in ["move", "warp", "disappear"]:
				_case(kind, quiet, mode)
	for quiet in [true, false]:
		for mode in ["move", "warp", "replace", "return"]:
			_chain(quiet, mode)
	await process_frame
	print("Flight failures ", failures)
	quit(int(failures > 0))


func _chain(quiet: bool, mode: String) -> void:
	var feedback := ShotFeedback.new()
	root.add_child(feedback)
	feedback.listener = AudioListener3D.new()
	feedback.add_child(feedback.listener)
	var bodies := {"a": Mark.new(), "b": Mark.new(), "c": Mark.new()}
	for id in bodies:
		feedback.add_child(bodies[id])
	bodies.a.position = Vector3.RIGHT * 5.
	bodies.b.position = Vector3(5., 0., 3.)
	bodies.c.position = Vector3(2., 0., 3.)
	var end := "a" if mode == "return" else "c"
	var events := [
		{"actor": "1", "target": "a", "projectile": "arrow"},
		{"actor": "2", "target": "c", "projectile": "leaf"},
		{"actor": "1", "target": "b", "projectile": "arrow", "bounce_from": "a"},
		{"actor": "1", "target": end, "projectile": "arrow", "bounce_from": "b"},
	]
	var shots := Feedback.flights(events, bodies)
	check(shots.size() == 2 and shots[1] == events[1] and not events[0].has("next_arrow"), "shot grouping")
	var hits := []
	var contact := func(hit: Dictionary, _body: Node3D): hits.append(hit.target)
	feedback.ricochet(Vector3.UP, shots[0], bodies.a, bodies, contact, quiet)
	var start := Vector3.UP
	for id in ["a", "b", end]:
		var stream: MeshInstance3D = feedback.get_child(-1)
		check(stream.position.is_equal_approx(start), "wrong release point " + id)
		var motion: Tween = get_processed_tweens().back()
		motion.pause()
		var before := hits.size()
		motion.custom_step(.04)
		check(before == hits.size(), "early impact")
		if mode == "replace":
			bodies.b = Mark.new()
			feedback.add_child(bodies.b)
		bodies[id].position.z += 10. if mode == "warp" else .3
		motion.custom_step(.6)
		if mode in ["warp", "replace"]:
			check(hits.size() == (0 if mode == "warp" else 1) and feedback.get_child_count() <= 6, "retired chain continued")
			break
		check(hits.size() == before + 1 and hits.back() == id, "out of order " + id)
		start = bodies[id].position + Vector3.UP * 1.1
	check(feedback.draws == 1, "expected one bow release per chain")
	feedback.free()


func _case(kind: String, quiet: bool, mode: String) -> void:
	var feedback := Feedback.new()
	root.add_child(feedback)
	var actor := Node3D.new()
	root.add_child(actor)
	actor.position = Vector3.RIGHT * 6.
	var contacts := []
	var arrival := func(): contacts.append(actor.position)
	var healing := kind == "mend"
	var origin := Vector3.UP
	feedback.spell(origin, actor.position + origin, Color.WHITE, healing, false, arrival, actor,
		"" if healing else kind, not healing, quiet)
	var stream: MeshInstance3D = feedback.get_child(-1)
	var paint: ShaderMaterial = stream.material_override
	var tween: Tween = get_processed_tweens().back()
	tween.pause()
	tween.custom_step(.04)
	var label := "%s quiet=%s %s" % [kind, quiet, mode]
	check(contacts.is_empty(), "Premature contact " + label)
	if healing:
		check(is_equal_approx(paint.get_shader_parameter("lift"), .08 if quiet else .82), "Arc " + label)
		if quiet:
			check(paint.get_shader_parameter("quiet") == true, "Animated heal " + label)
	if mode == "disappear":
		actor.free()
	else:
		actor.position.z += 14. if mode == "warp" else 1.
	for i in 45:
		tween.custom_step(.01)
		if contacts or not stream.visible:
			break
	if mode == "move":
		check(contacts == [actor.position], "Contact count " + label)
		var at := actor.position
		check(paint.get_shader_parameter("travel") == at, "Missed moving target " + label)
		actor.position.z += .45
		tween.custom_step(.02)
		check(paint.get_shader_parameter("travel") == at, "Dragged after contact " + label)
		tween.custom_step(1.)
		check(contacts.size() == 1, "Double contact " + label)
	else:
		check(not stream.visible and contacts.is_empty(), "Stale target " + label)
		tween.custom_step(1.)
		check(contacts.is_empty(), "Delayed stale contact " + label)
	if is_instance_valid(actor):
		actor.free()
	feedback.free()
