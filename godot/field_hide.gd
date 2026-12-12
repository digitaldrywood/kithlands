extends RefCounted
## Preserve authored glTF colors, metallic response and emissive details.
const DETAIL := preload("res://field_hide.gdshader")
const FIBRES := preload("res://surfaces/oak.png")
const SPECKLE := preload("res://surfaces/moraine.png")
static var cache := {}


static func apply(rig: Node3D, kind: String, livery: String) -> void:
	for mesh: MeshInstance3D in rig.find_children("*", "MeshInstance3D", true, false):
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
				var fur := kind in ["wolf", "bat", "boss"] and source.resource_name == "Storm pelt"
				finish.set_shader_parameter("pelt", fur)
				finish.set_shader_parameter(
					"gel", kind == "slime" and source.resource_name == "Acid glaze"
				)
				finish.set_shader_parameter("texture_field", FIBRES if fur else SPECKLE)
				finish.set_shader_parameter("rough", source.roughness)
				finish.set_shader_parameter("metal", source.metallic)
				cache[key] = finish
			mesh.set_surface_override_material(i, cache[key])
