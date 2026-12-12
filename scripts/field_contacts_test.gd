extends SceneTree
## Run with godot --headless --path godot --script "$PWD/scripts/field_contacts_test.gd"
const TRAIL := preload("res://hedgerow.gd")
const ACTOR := preload("res://field_actor.gd")
const STEPS := 120
var failed := false


func _initialize() -> void:
	call_deferred("_run")


func _run() -> void:
	var den := TRAIL.new()
	root.add_child(den)
	den.populate("vale", Vector2.ZERO, "Fox")
	var animal: Dictionary = den.trails.back()
	animal.root.position = Vector3.ZERO
	animal.pace = 1.
	var fox: Node3D = animal.body
	var peak := 0.
	var slide := 0.
	var last := {}
	for tick in STEPS:
		var beat := tick / float(STEPS)
		animal.gait = TAU * beat
		animal.root.position.z = beat * TRAIL.FOX_STRIDE
		den._pose(animal, beat, true, 1. / STEPS)
		for side in ["L", "R"]:
			for end in ["Front", "Hind"]:
				var key: String = end + "Paw" + side
				var pad := fox.find_child(key, true, false) as Node3D
				var phase := fposmod(
					beat + (.5 if side == "L" else 0.) + (.5 if end == "Hind" else 0.), 1.
				)
				if phase > .41:
					last.erase(key)
					continue
				var at := pad.global_position
				if last.has(key):
					slide = maxf(slide, absf(at.z - last[key]))
				else:
					last[key] = at.z
				peak = maxf(peak, absf(at.y - .058))
	print("Fox plant drift: ", peak, " m vertical, ", slide, " m along trail")
	if peak > .002 or slide > .002:
		failed = true
	den.free()
	var actor := ACTOR.new()
	root.add_child(actor)
	actor.spawn({"id": "1", "kind": "goblin", "x": 0., "z": 0.}, true)
	actor.set_process(false)
	actor.rotation = Vector3.ZERO
	actor.motion = 1.
	for speed: float in [0., 1.75, 3.2, 4.]:
		peak = 0.
		slide = 0.
		last.clear()
		actor.motion = 0. if speed == 0. else 1.
		for tick in range(240):
			actor.phase += 1. / 60.
			actor._creature.advance(actor, Vector3.BACK * speed / 60., 1. / 60., 0., 0.)
			var contact := lerpf(.59, .32, actor._creature._running)
			if tick < 65:
				continue
			for side in ["L", "R"]:
				var leg := actor.body.get_node("Fore" + side) as Node3D
				var foot := leg.get_node("Knee" + side + "/Boot" + side) as Node3D
				var phase := fposmod(actor._creature._cycle + (.5 if side == "R" else 0.), 1.)
				if phase > contact:
					last.erase(side)
					continue
				var at := foot.global_position
				var planted := at.z + speed * tick / 60.
				if last.has(side):
					slide = maxf(slide, absf(planted - last[side]))
				else:
					last[side] = planted
				peak = maxf(peak, absf(at.y - .121 * actor.rig.scale.y))
		print("Goblin ", speed, " m/s plant drift ", peak, " m vertical, ", slide, " m along path")
		if peak > .009 or slide > .015:
			failed = true
	actor.free()
	quit(1 if failed else 0)
