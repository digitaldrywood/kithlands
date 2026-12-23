extends SceneTree

const ACTOR := preload("res://field_actor.gd")
var failed := false


func _initialize() -> void:
	_run.call_deferred()


func check(ok: bool, issue: String) -> void:
	if not ok:
		push_error(issue)
		failed = true


func _run() -> void:
	for hz in [12, 15, 30, 60, 120]:
		for side in [-1., 1.]:
			_turn(hz, side)
	quit(int(failed))


func _turn(hz: int, side: float) -> void:
	var actor := ACTOR.new()
	root.add_child(actor)
	actor.spawn({"id": "patrol", "kind": "goblin", "x": 0., "z": 0.}, true)
	actor.set_process(false)
	actor.rotation = Vector3.ZERO
	var boots: Array[Node3D] = [
		actor.rig.find_child("BootL", true, false), actor.rig.find_child("BootR", true, false)
	]
	var dt := 1. / hz
	for tick in hz:
		actor._process(dt)
	var rest := [boots[0].global_position, boots[1].global_position]
	var previous := rest.duplicate()
	var yaw := side * deg_to_rad(179.)
	actor.facing_target = true
	actor.aim = Vector3.BACK.rotated(Vector3.UP, yaw) * 3.
	var lift := Vector2.ZERO
	var drift := Vector2.ZERO
	var unsupported := 0.
	var unsettled := 0.
	var excursion := 0.
	var sweep := 0.
	for tick in 2 * hz:
		var prior := actor.rotation.y
		actor._process(dt)
		sweep += angle_difference(prior, actor.rotation.y)
		excursion = maxf(excursion, actor.position.length())
		var lower := INF
		for i in 2:
			var p := boots[i].global_position
			var origin: Vector3 = rest[i]
			var last: Vector3 = previous[i]
			var height := p.y - origin.y
			lower = minf(lower, height)
			lift[i] = maxf(lift[i], height)
			if maxf(height, last.y - origin.y) < .01:
				drift[i] += Vector2(p.x - last.x, p.z - last.z).length()
			if tick >= hz:
				unsettled = maxf(unsettled, p.distance_to(origin.rotated(Vector3.UP, yaw)))
			previous[i] = p
		unsupported = maxf(unsupported, lower)
	var label := "Goblin %d Hz side %d" % [hz, int(side)]
	print(label, " sweep ", sweep, " lift ", lift, " drift ", drift, " unsupported ", unsupported, " unsettled ", unsettled)
	check(absf(sweep - yaw) < .005, label + " missed turn")
	check(excursion < .001, label + " moved the actor during a stationary turn")
	check(minf(lift.x, lift.y) > .025, label + " dragged a boot through the turn")
	check(maxf(drift.x, drift.y) < .035, label + " slid too far during stance")
	check(unsupported < .018, label + " lifted both boots together")
	check(unsettled < .005, label + " failed to return to resting stance")
	actor.free()
