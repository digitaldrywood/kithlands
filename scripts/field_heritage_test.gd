extends SceneTree
## Exercise every release over a sloped lane and a simultaneous enemy warning.
const Grade := preload("res://homeland_grade.gd")
const Powers := preload("res://ancestry_effects.gd")
var output := OS.get_environment("STUDIO_OUT")
var failed := false


func _initialize() -> void:
	call_deferred("_run")


func _check(ok: bool, label: String) -> void:
	if not ok:
		push_error(label)
		failed = true


func _run() -> void:
	var shared: String = get_script().resource_path.get_base_dir().get_base_dir().path_join("shared")
	var rules: Dictionary = JSON.parse_string(
		FileAccess.get_file_as_string(shared.path_join("field_combat.json"))
	)
	var effects := Powers.new()
	root.add_child(effects)
	var floor_data := preload("res://field_footing.gd").new()
	var bank := Grade.new("kest", Vector2(-400., 0.))
	floor_data.grades.append(bank)
	var center := Vector3(-387.5, 0., 0.)
	var h := floor_data.height(center)
	_check(h > .5, "Fixture must be on the incline")
	if output:
		DirAccess.make_dir_recursive_absolute(output)
		_stage(center, bank, h)
	for hero in rules.ancestry:
		var skill: Dictionary = rules.ancestry[hero]
		var event := {
			"kind": skill.id, "x": center.x, "z": center.z,
			"radius": skill.radius, "duration": skill.seconds
		}
		var original: Mesh
		for reduced in [false, true]:
			effects.play(event, floor_data, reduced)
			_check(effects.get_child_count() == 1, hero + " missing release")
			var rune: MeshInstance3D = effects.get_child(0)
			rune.process_mode = Node.PROCESS_MODE_DISABLED
			var paint: ShaderMaterial = rune.material_override
			_check(paint.render_priority < 0, hero + " draws above danger")
			_check(paint.get_shader_parameter("shelf") == bank.parameters(), hero + " wrong slope")
			_check(paint.get_shader_parameter("reduced") == reduced, hero + " motion mismatch")
			_check(absf(rune.get_child(0).position.y - h - 1.41) < .001, hero + " low light")
			if original:
				_check(original == rune.mesh, hero + " rebuilt mesh")
			original = rune.mesh
			var arrays := original.surface_get_arrays(0)
			var n: int = arrays[Mesh.ARRAY_VERTEX].size()
			_check(n > 0 and n % 3 == 0, hero + " invalid triangles")
			for attr in [Mesh.ARRAY_TEX_UV, Mesh.ARRAY_TEX_UV2]:
				_check(arrays[attr].size() == n, hero + " missing vertex data")
			if output:
				paint.set_shader_parameter("age", .43)
				await process_frame
				await RenderingServer.frame_post_draw
				var path := output.path_join(hero + ("-still" if reduced else "-live") + ".png")
				_check(root.get_texture().get_image().save_png(path) == OK, path)
			rune.free()
		print(hero, " triangles ", original.surface_get_array_len(0) / 3)
	_check(effects._cache.size() == rules.ancestry.size(), "Missing mesh")
	quit(int(failed))


func _stage(center: Vector3, bank: RefCounted, height: float) -> void:
	var camera := Camera3D.new()
	root.add_child(camera)
	camera.position = center + Vector3(-3., 11., 12.)
	camera.look_at(center + Vector3.UP * height)
	var floor_mesh := MeshInstance3D.new()
	var grid := PlaneMesh.new()
	grid.size = Vector2(40., 40.)
	grid.subdivide_width = 79
	grid.subdivide_depth = 79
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
	vec2 line = abs(fract(UV*40.)-.5);
	ALBEDO = vec3(.024,.043,.064) * (1.+.4*step(.48,max(line.x,line.y)));
}
"""
	mat.set_shader_parameter("shelf", bank.parameters())
	floor_mesh.material_override = mat
	root.add_child(floor_mesh)
	var warning := MeshInstance3D.new()
	var disc := PlaneMesh.new()
	disc.size = Vector2(4., 4.)
	disc.subdivide_width = 15
	disc.subdivide_depth = 15
	warning.mesh = disc
	warning.position = center + Vector3(1.4, .086, .8)
	var danger := ShaderMaterial.new()
	danger.shader = preload("res://danger.gdshader")
	danger.set_shader_parameter("charge", .66)
	danger.set_shader_parameter("shelf", bank.parameters())
	warning.material_override = danger
	root.add_child(warning)
