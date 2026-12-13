extends SceneTree
## Step real tweens deterministically through contact, motion and dismissal.
var failures := 0
const Feedback := preload("res://feedback.gd")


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
	await process_frame
	print("Flight failures ", failures)
	quit(int(failures > 0))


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
