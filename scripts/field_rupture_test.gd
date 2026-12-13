extends SceneTree
## Both benchmark releases reuse geometry, never their hit state.
const Wave := preload("res://rupture.gd")
const Grade := preload("res://homeland_grade.gd")
var failures := 0


class Ground extends RefCounted:
	var bank: RefCounted

	func grade(_position: Vector3) -> RefCounted:
		return bank


func _initialize() -> void:
	call_deferred("_run")


func check(ok: bool, message: String) -> void:
	if not ok:
		push_error(message)
		failures += 1


func _run() -> void:
	var ground := Ground.new()
	var fire := Wave.new()
	var sea := Wave.new()
	root.add_child(fire)
	root.add_child(sea)
	ground.bank = Grade.new("rook", Vector2.ZERO)
	fire.release({"x": 1., "z": 12., "radius": 2.5, "label": "ember"}, ground, false)
	var slope: Vector4 = ground.bank.parameters()
	ground.bank = Grade.new("fenn", Vector2.ZERO)
	sea.release({"x": 11., "z": 2., "radius": 3., "label": "surge"}, ground, true)
	check(fire.mesh == sea.mesh, "Redundant sheet allocation")
	check(fire.mesh.get_faces().size() == 160 * 14 * 6, "Unexpected wave geometry")
	check(fire.position == Vector3(1., 0., 12.), "Release moved off the cast")
	check(sea.scale == Vector3(3., 1., 3.), "Warning radius changed")
	var ash := fire.material_override as ShaderMaterial
	var foam := sea.material_override as ShaderMaterial
	check(ash != foam, "Shared hit state")
	check(ash.get_shader_parameter("shelf") == slope, "Forgot orchard slope")
	check(foam.get_shader_parameter("shelf") == ground.bank.parameters(), "Forgot reef slope")
	for flag in ["sea", "reduced"]:
		check(not ash.get_shader_parameter(flag) and foam.get_shader_parameter(flag), flag)
	await create_timer(.85).timeout
	await process_frame
	check(not is_instance_valid(fire) and not is_instance_valid(sea), "Expired cast retained")
	print("Rupture failures ", failures)
	quit(int(failures > 0))
