extends RefCounted
## Each map carries tangent normal XY, cavity visibility B and roughness A.
## UVs and names are authored in forge_heroes.py and wardrobe.py. Keep the
## original albedo, emissive seams, vertex dye, fingers and shape keys intact.
const TWILL := preload("res://surfaces/twill.png")
const HIDE := preload("res://surfaces/hide.png")
const FORGED := preload("res://surfaces/forged.png")
const LINKS := preload("res://surfaces/links.png")
const PORES := preload("res://surfaces/pores.png")
const STRANDS := preload("res://surfaces/strands.png")
const HAIR_MODELS := ["hero", "brin", "mira", "sol", "vara"]
const TILES := {
	"strands": STRANDS,
	"steel": FORGED,
	"ringmail": LINKS,
	"cloth": TWILL,
	"leather": HIDE,
	"skin": PORES,
	"Obsidian": FORGED,
	"Kingfisher": TWILL,
	"Stormblue": TWILL,
}
const BARK_PARTS := [
	"WristL", "WristR", "Palm", "ThighL", "ThighR",
	"BootL", "BootR", "ArticulatedBootL", "ArticulatedBootR"
]
static var _shared := {}


class OpenGLMorph extends MeshInstance3D:
	var part: MeshInstance3D
	var source: Mesh
	var weights := PackedFloat32Array()
	var mixed := ArrayMesh.new()
	var bent := ArrayMesh.new()
	var wrist: MeshInstance3D
	var dirty := true

	func invalidate() -> void:
		dirty = true

	func update_shape() -> void:
		if not part.is_visible_in_tree():
			return
		if not part.mesh or not part.get_blend_shape_count():
			RenderingServer.instance_set_visible(part.get_instance(), true)
			visible = false
			source = null
			return
		RenderingServer.instance_set_visible(part.get_instance(), false)
		var changed := source != part.mesh
		if changed:
			source = part.mesh
			weights.resize(part.get_blend_shape_count())
		for i in weights.size():
			var value := part.get_blend_shape_value(i)
			if value != weights[i]:
				weights[i] = value
				changed = true
		if changed:
			part.bake_mesh_from_current_blend_shape_mix(mixed)
			dirty = true
		if dirty:
			mesh = mixed
			if wrist:
				wrist.mesh = mixed
				var binding := wrist.get_skin_reference()
				if not binding or RenderingServer.skeleton_get_bone_count(binding.get_skeleton()) == 0:
					return
				mesh = wrist.bake_mesh_from_current_skeleton_pose(bent)
			dirty = false
		layers = part.layers
		cast_shadow = part.cast_shadow
		material_override = part.material_override
		material_overlay = part.material_overlay
		for i in mesh.get_surface_count():
			if mesh.surface_get_material(i) != source.surface_get_material(i):
				mesh.surface_set_material(i, source.surface_get_material(i))
			if get_surface_override_material(i) != part.get_surface_override_material(i):
				set_surface_override_material(i, part.get_surface_override_material(i))
		visible = true


static func bind_expressions(rig: Node3D) -> void:
	if not OS.has_feature("macos") or RenderingServer.get_current_rendering_driver_name() != "opengl3":
		return
	for part: MeshInstance3D in rig.find_children("*", "MeshInstance3D", true, false):
		if not part.mesh or not part.get_blend_shape_count():
			continue
		var pose := OpenGLMorph.new()
		pose.part = part
		pose.skeleton = NodePath("")
		part.add_child(pose, false, Node.INTERNAL_MODE_BACK)
		if part.skin:
			var bones := part.get_node(part.skeleton) as Skeleton3D
			pose.wrist = MeshInstance3D.new()
			pose.wrist.visible = false
			pose.wrist.skin = part.skin
			pose.add_child(pose.wrist, false, Node.INTERNAL_MODE_BACK)
			pose.wrist.skeleton = pose.wrist.get_path_to(bones)
			bones.skeleton_updated.connect(pose.invalidate)
		RenderingServer.frame_pre_draw.connect(pose.update_shape)


class OpenGLPose extends Node:
	var part: MeshInstance3D
	var surface := ArrayMesh.new()

	func schedule() -> void:
		if part.is_visible_in_tree() and not RenderingServer.frame_pre_draw.is_connected(update_surface):
			RenderingServer.frame_pre_draw.connect(update_surface, CONNECT_ONE_SHOT)

	func update_surface() -> void:
		if not part.is_visible_in_tree() or not part.mesh:
			return
		var binding := part.get_skin_reference()
		if not binding or RenderingServer.skeleton_get_bone_count(binding.get_skeleton()) == 0:
			return
		if not part.bake_mesh_from_current_skeleton_pose(surface):
			return
		for index in surface.get_surface_count():
			surface.surface_set_material(index, part.mesh.surface_get_material(index))
		RenderingServer.instance_attach_skeleton(part.get_instance(), RID())
		RenderingServer.instance_set_base(part.get_instance(), surface.get_rid())


static func bind_pose(part: MeshInstance3D, bones: Skeleton3D) -> void:
	if not OS.has_feature("macos") or RenderingServer.get_current_rendering_driver_name() != "opengl3":
		return
	var pose := OpenGLPose.new()
	pose.part = part
	part.add_child(pose, false, Node.INTERNAL_MODE_BACK)
	bones.skeleton_updated.connect(pose.schedule)
	part.visibility_changed.connect(pose.schedule)
	pose.schedule()


static func _reflect_vectors(arrays: Array) -> void:
	for channel in [Mesh.ARRAY_VERTEX, Mesh.ARRAY_NORMAL]:
		if arrays[channel] == null:
			continue
		var vectors: PackedVector3Array = arrays[channel]
		for i in vectors.size():
			vectors[i].x *= -1.
		arrays[channel] = vectors
	if arrays[Mesh.ARRAY_TANGENT] != null:
		var tangents: PackedFloat32Array = arrays[Mesh.ARRAY_TANGENT]
		for i in range(0, tangents.size(), 4):
			tangents[i] *= -1.
			tangents[i + 3] *= -1.
		arrays[Mesh.ARRAY_TANGENT] = tangents


static func mirrored(original: ArrayMesh) -> Mesh:
	if original.has_meta(&"_mirrored_x"):
		return original.get_meta(&"_mirrored_x")
	var reflected := ArrayMesh.new()
	reflected.blend_shape_mode = original.blend_shape_mode
	for i in original.get_blend_shape_count():
		reflected.add_blend_shape(original.get_blend_shape_name(i))
	for surface in original.get_surface_count():
		var arrays := original.surface_get_arrays(surface)
		_reflect_vectors(arrays)
		var shapes := original.surface_get_blend_shape_arrays(surface)
		for shape in shapes:
			_reflect_vectors(shape)
		var indices: PackedInt32Array = arrays[Mesh.ARRAY_INDEX]
		indices.reverse()
		arrays[Mesh.ARRAY_INDEX] = indices
		reflected.add_surface_from_arrays(Mesh.PRIMITIVE_TRIANGLES, arrays, shapes)
		reflected.surface_set_material(surface, original.surface_get_material(surface))
	original.set_meta(&"_mirrored_x", reflected)
	return reflected


static func detail(mat: StandardMaterial3D, kind: String) -> void:
	if kind != "bark" and kind not in TILES:
		return
	var tile: Texture2D = load("res://surfaces/bark.png") if kind == "bark" else TILES[kind]
	mat.normal_enabled = true
	mat.normal_texture = tile
	mat.normal_scale = 1.
	mat.roughness_texture = tile
	mat.roughness_texture_channel = BaseMaterial3D.TEXTURE_CHANNEL_ALPHA
	mat.roughness = 1.
	mat.ao_enabled = true
	mat.ao_texture = tile
	mat.ao_texture_channel = BaseMaterial3D.TEXTURE_CHANNEL_BLUE
	mat.ao_light_affect = .38
	match kind:
		"steel":
			mat.metallic = .74
			mat.roughness = .91
		"ringmail":
			mat.metallic = .68
			mat.roughness = .87
			mat.normal_scale = 1.31
		"Obsidian":
			mat.normal_scale = .64
			mat.metallic = .19
		"bark":
			mat.normal_scale = 1.21
			mat.uv1_scale = Vector3(1., .68, 1.)
			mat.metallic = 0.
			mat.metallic_specular = .22
			mat.ao_light_affect = .67
		"strands":
			mat.normal_scale = .89
			mat.metallic = 0.
			mat.metallic_specular = .24
		"skin":
			mat.normal_scale = .77
			mat.metallic = 0.
			mat.metallic_specular = .31
			mat.diffuse_mode = BaseMaterial3D.DIFFUSE_BURLEY
		"leather":
			mat.metallic = 0.
			mat.metallic_specular = .42
			mat.normal_scale = 1.17
		_:
			mat.metallic = 0.
			mat.metallic_specular = .18
			mat.normal_scale = .74


# A hero can be present in the world, equipment preview and founding gallery
# simultaneously. Only dyeable wardrobe pieces need a private instance.
static func shared(source: Material, model := "") -> Material:
	if not source is StandardMaterial3D:
		return source
	var kind := source.resource_name
	if model in HAIR_MODELS and kind.ends_with("locks"):
		kind = "strands"
	if kind not in TILES:
		return source
	if not _shared.has(source):
		var mat := source.duplicate() as StandardMaterial3D
		detail(mat, kind)
		_shared[source] = mat
	return _shared[source]


static func _tinted(source: StandardMaterial3D, pigment: Color, bark := false) -> StandardMaterial3D:
	var base := shared(source) as StandardMaterial3D
	var key := [base, pigment, bark]
	if not _shared.has(key):
		var tinted := base.duplicate() as StandardMaterial3D
		if bark:
			detail(tinted, "bark")
		tinted.albedo_color = (base.albedo_color.srgb_to_linear() * pigment).linear_to_srgb()
		_shared[key] = tinted
	return _shared[key]


static func apply_tone(rig: Node3D, kind: String, code: String) -> void:
	var tone := int(code[2]) if code.length() == 6 else 0
	if kind != "oren" and (kind not in ["rook", "fenn"] or not tone):
		return
	var pigment: Color = preload("res://lineage_style.gd").SKIN[tone]
	var surface := "Obsidian" if kind == "rook" else "skin"
	for part: MeshInstance3D in rig.find_children("*", "MeshInstance3D", true, false):
		var head := part.name in ["Cowl", "Throat"]
		if not part.mesh or part.name in ["Expression", "Mantle"] or (head and kind != "oren"):
			continue
		var tail := kind == "fenn" and part.name in ["Tail", "ArticulatedTail", "Fluke"]
		var bark := kind == "oren" and part.name in BARK_PARTS
		var finishes := {}
		for i in part.mesh.get_surface_count():
			var source := part.mesh.surface_get_material(i) as StandardMaterial3D
			if not source:
				continue
			if head and source.resource_name in ["skin", "locks"]:
				finishes[source] = _tinted(source, Color.WHITE, true)
			elif source.resource_name == surface or (bark and source.resource_name == "cloth"):
				finishes[source] = _tinted(source, pigment, kind == "oren")
			elif tail and source.resource_name in ["Deep current", "Lagoon"]:
				finishes[source] = _tinted(source, Color.WHITE.lerp(pigment, .72))
			else:
				continue
			part.set_surface_override_material(i, finishes[source])
		if not finishes.is_empty():
			part.set_meta(&"body_finishes", finishes)


static func cover(node: MeshInstance3D, model := "") -> void:
	if not node.mesh:
		return
	var finishes: Dictionary = node.get_meta(&"body_finishes", {})
	for i in node.mesh.get_surface_count():
		var original := node.mesh.surface_get_material(i)
		if finishes.has(original):
			node.set_surface_override_material(i, finishes[original])
		elif original:
			var finish := shared(original, model)
			if finish != original:
				node.set_surface_override_material(i, finish)


static func layer(material: ShaderMaterial) -> void:
	material.set_shader_parameter("thread_tile", TWILL)
	material.set_shader_parameter("hide_tile", HIDE)
	material.set_shader_parameter("steel_tile", FORGED)
	material.set_shader_parameter("links_tile", LINKS)
