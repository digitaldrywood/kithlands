extends SceneTree
## godot --headless --path godot --script "$PWD/scripts/field_drape_test.gd"
const ACTOR := preload("res://field_actor.gd")
const DRAPE := preload("res://field_drape.gd")
var failed := false


func _initialize() -> void:
	call_deferred("_run")


func check(ok: bool, issue: String) -> void:
	if not ok:
		push_error(issue)
		failed = true


func _exercise(id: String, code: String) -> void:
	var hero := ACTOR.new()
	root.add_child(hero)
	hero.set_process(false)
	hero.spawn({"hero_id": id, "id": "0", "x": 0., "z": 0., "appearance": code}, false)
	hero.rotation.y = 0.
	var cloth: RefCounted = hero._drape
	DRAPE.climate(root, "alden", "Rain", false)
	for i in 90:
		cloth.advance(1. / 60., 0.)
	check(cloth._air.x > .01 and cloth.hem.x > .004, id + " missing wind")
	check(cloth._braid != null, id + " missing tresses")
	var torque: float = cloth._air.x
	hero.rotation.y = PI
	for i in 120:
		cloth.advance(1. / 60., 0.)
	check(cloth._air.x * torque < 0., id + " wind rotated with actor")
	check(cloth._braid.get_shader_parameter("follow").x < 0., id + " no tip motion")
	DRAPE.climate(root, "alden", "Rain", true)
	for i in 120:
		cloth.advance(1. / 60., 0.)
	check(cloth._air.length() < .001 and cloth.hem.length() < .001, id + " wind indoors")
	for i in 9:
		hero.rotation.y += .095
		cloth.advance(1. / 60., 1., 1.)
	check(
		cloth._swing.z > cloth._tail.z and cloth._tips.z > cloth._tail.z,
		id + " no trailing edge delay"
	)
	hero.rotation.y += PI
	cloth.advance(.6, 0., 0.)
	for i in 90:
		cloth.advance(1. / 30., 0., 0.)
	check(cloth._tail.length() < .005 and cloth._tips.length() < .005, id + " did not settle")
	hero.free()


func _run() -> void:
	var portrait := SubViewport.new()
	root.add_child(portrait)
	DRAPE.climate(root, "alden", "Rain", false)
	check(not portrait.has_meta(DRAPE.WIND), "weather leaked into preview")
	portrait.free()
	for id in ["alden", "mira", "kest", "brin", "rook", "oren", "sol", "vara", "fenn"]:
		for style in ["000333", "000335"]:
			_exercise(id, style)
	if not failed:
		print(
			"Drape passed: 9 ancestries, marked and jeweled plaits, gusts, turns, shelter and recovery"
		)
	quit(int(failed))
