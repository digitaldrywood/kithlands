extends SceneTree
## Use the same disposable field init frame as field_terrain_test.gd.
## godot --headless --path godot --script "$PWD/scripts/field_water_test.gd" -- "$frame"
const REGION := preload("res://region.gd")
const PROFILE := preload("res://graphics_profile.gd")
var failed := false


func _initialize() -> void:
	call_deferred("_run")


func _run() -> void:
	var args := OS.get_cmdline_user_args()
	if args.is_empty():
		push_error("Expected an isolated field init frame")
		quit(1)
		return
	var world: Dictionary = JSON.parse_string(FileAccess.get_file_as_string(args[0])).world
	var sky := preload("res://atmosphere.gd").new()
	var camera := Camera3D.new()
	var region := REGION.new()
	root.add_child(sky)
	root.add_child(camera)
	root.add_child(region)
	sky.setup(region, camera, true)
	region.setup(world, sky)
	region.residents.configure(world)
	for id in ["alden", "fenn", "oren", "sol"]:
		var lean: bool = id == "sol"
		root.set_meta(PROFILE.LEAN, lean)
		var center: Vector2 = region.prologues[id].center
		region._stream_homeland(Vector3(center.x, 0, center.y))
		var ground: ShaderMaterial = region.materials[id]
		var water: ShaderMaterial = region.materials.Pool
		var field: Texture2D = ground.get_shader_parameter("canopy_or_bed")
		var area: Vector4 = water.get_shader_parameter("bed_area")
		if (
			field == null
			or water.get_shader_parameter("canopy_or_bed") != field
			or Vector2(area.x, area.y) != center
		):
			push_error(id + " lost the current bank field")
			failed = true
		var count := 0
		for part in region._landscape_root.get_children():
			if part is MeshInstance3D and part.material_override == water:
				count += 1
		if id == "fenn":
			if count != 0:
				push_error("An air interface covers the submerged Fenn shelf")
				failed = true
		elif (
			count != (15 if lean else 1)
			or water.get_shader_parameter("estuary") != region.FLOOR[id]
		):
			push_error("Incorrect surface material in " + id)
			failed = true
		print(id, " shared field ", field.get_size(), " on ", count, " water meshes")
	region._stream_homeland(Vector3.ZERO)
	if region.materials.Pool.get_shader_parameter("canopy_or_bed") != null:
		push_error("Pool retained the last district on return to camp")
		failed = true
	await process_frame
	quit(int(failed))
