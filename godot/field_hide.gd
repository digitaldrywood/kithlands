extends RefCounted
## Preserve authored glTF colors, metallic response and emissive details.
const DETAIL := preload("res://field_hide.gdshader")
const FIBRES := preload("res://surfaces/oak.png")
const SPECKLE := preload("res://surfaces/moraine.png")
static var cache := {}


static func apply(rig: Node3D, kind: String, livery: String) -> void:
	for mesh: MeshInstance3D in rig.find_children("*", "MeshInstance3D", true, false):
		if mesh.has_meta("regalia"):
			mesh.free()
			continue
		for i in mesh.mesh.get_surface_count():
			var source := mesh.mesh.surface_get_material(i) as StandardMaterial3D
			if not source or source.emission_enabled or not source.vertex_color_use_as_albedo:
				continue
			var key := [kind, source, livery]
			if not cache.has(key):
				var finish := ShaderMaterial.new()
				finish.shader = DETAIL
				if livery:
					finish.set_shader_parameter("marking", Color(livery))
					finish.set_shader_parameter("elite", true)
				var fur := (
					kind in ["wolf", "bat", "boss", "hare"] and source.resource_name == "Storm pelt"
				)
				finish.set_shader_parameter("pelt", fur)
				finish.set_shader_parameter(
					"gel", kind == "slime" and source.resource_name == "Acid glaze"
				)
				finish.set_shader_parameter("texture_field", FIBRES if fur else SPECKLE)
				finish.set_shader_parameter("rough", source.roughness)
				finish.set_shader_parameter("metal", source.metallic)
				cache[key] = finish
			mesh.set_surface_override_material(i, cache[key])
	_dress(rig, livery)


# The Blender library stores offsets in the target bone's rest frame. Mount
# only the requested meshes, even when an actor is already mid-stride.
static func _dress(rig: Node3D, livery: String) -> void:
	if livery.is_empty():
		return
	var library := preload("res://assets/menagerie.glb").instantiate()
	for part: MeshInstance3D in library.get_children():
		if not part.name.begins_with("E" + livery + "_"):
			continue
		var fields := part.name.split("_")
		var joint := rig.find_child(fields[1], true, false)
		if not joint:
			continue
		for index in part.mesh.get_surface_count():
			var mat := part.mesh.surface_get_material(index) as StandardMaterial3D
			if mat and not mat.emission_enabled:
				mat.vertex_color_use_as_albedo = true
				mat.cull_mode = BaseMaterial3D.CULL_DISABLED
		part.owner = null
		part.reparent(joint, false)
		part.set_meta("regalia", true)
		_flutter(part, fields[2])
	library.free()


static func _flutter(part: Node3D, style: String) -> void:
	var side := -1.0 if style.ends_with("0") else 1.0
	match style:
		"Twitch0", "Twitch2":
			_sway(part, "rotation:z", .14 * side, .51)
		"Plume":
			_sway(part, "rotation:x", .16, .83)
		"Flower0", "Flower1":
			_sway(part, "rotation:y", .21 * side, 1.7)
		"Liquid0", "Liquid2":
			_sway(part, "scale:y", .18 * side, .62)
		"Pearl":
			_sway(part, "position:y", .046, 1.1)
		"Vane0", "Vane2":
			_sway(part, "rotation:z", .11 * side, .75)


static func _sway(target: Node3D, axis: NodePath, extent: float, duration: float) -> void:
	var rest: float = target.get_indexed(axis)
	var loop := target.create_tween().set_loops().set_trans(Tween.TRANS_SINE)
	loop.tween_property(target, axis, rest + extent, duration).from(rest - extent)
	loop.tween_property(target, axis, rest - extent, duration)
