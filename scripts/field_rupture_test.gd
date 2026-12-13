extends SceneTree
## Benchmark and Reckoning releases reuse geometry, never their hit state.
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
	var original := fire.mesh
	var output := OS.get_environment("STUDIO_OUT")
	var center := Vector3(-387.5, 0., 0.)
	ground.bank = Grade.new("kest", Vector2(-400., 0.))
	if output:
		_stage(center, ground.bank)
	var labels := ["choir", "forge", "keel"]
	for label in labels:
		for quiet in [false, true]:
			var release := Wave.new()
			root.add_child(release)
			release.release({"x": center.x, "z": center.z, "radius": 3., "label": label}, ground, quiet)
			var paint: ShaderMaterial = release.material_override
			check(release.mesh == original, "Extra sheet for " + label)
			check(paint.get_shader_parameter("sigil") == labels.find(label), "Wrong boss")
			check(paint.get_shader_parameter("reduced") == quiet, "Motion mismatch")
			check(paint.get_shader_parameter("shelf") == ground.bank.parameters(), "Slope mismatch")
			check(paint.render_priority < 0, "Obscured next warning")
			if output:
				release.process_mode = Node.PROCESS_MODE_DISABLED
				paint.set_shader_parameter("age", .38)
				await process_frame
				await RenderingServer.frame_post_draw
				var path := output.path_join(label + ("-still" if quiet else "") + ".png")
				check(root.get_texture().get_image().save_png(path) == OK, "Write " + path)
				release.free()
	await create_timer(.85).timeout
	await process_frame
	check(not is_instance_valid(fire) and not is_instance_valid(sea), "Expired cast retained")
	print("Rupture failures ", failures)
	quit(int(failures > 0))

func _stage(center: Vector3, bank: RefCounted) -> void:
	var camera := Camera3D.new()
	root.add_child(camera)
	camera.fov = 45.
	camera.position = center + Vector3(-1., 8., 9.)
	camera.look_at(center + Vector3.UP * bank.height(Vector2(center.x,center.z)))
	var floor_mesh := MeshInstance3D.new()
	var grid := PlaneMesh.new()
	grid.size = Vector2(30., 30.)
	grid.subdivide_width = 59
	grid.subdivide_depth = 59
	floor_mesh.mesh = grid
	floor_mesh.position = center
	var mat := ShaderMaterial.new()
	mat.shader = Shader.new()
	mat.shader.code = """
shader_type spatial;
render_mode unshaded;
uniform vec4 shelf;
void vertex(){
	vec2 p = (MODEL_MATRIX * vec4(VERTEX,1.)).xz;
	VERTEX.y += clamp(dot(p,shelf.xy)+shelf.z,0.,shelf.w);
}
void fragment(){
	vec2 line = abs(fract(UV*30.)-.5);
	ALBEDO = vec3(.024,.043,.064) * (1.+.4*step(.48,max(line.x,line.y)));
}
"""
	mat.set_shader_parameter("shelf", bank.parameters())
	floor_mesh.material_override = mat
	root.add_child(floor_mesh)
	var warning := MeshInstance3D.new()
	var disc := PlaneMesh.new()
	disc.size = Vector2(3., 3.)
	disc.subdivide_width = 15
	disc.subdivide_depth = 15
	warning.mesh = disc
	warning.position = center + Vector3(2.4, .086, .8)
	var danger := ShaderMaterial.new()
	danger.shader = preload("res://danger.gdshader")
	danger.set_shader_parameter("charge", .66)
	danger.set_shader_parameter("shelf", bank.parameters())
	warning.material_override = danger
	root.add_child(warning)
