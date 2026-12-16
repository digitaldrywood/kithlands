extends Node3D
## A drop outlives its actor. Both surfaces are shared by all visible drops.
class Marker extends MeshInstance3D:
	var lift := 0.
	var badge: Sprite3D

	func show_quest(needed: bool) -> void:
		if needed and not badge:
			badge = Sprite3D.new()
			badge.texture = preload("res://compass/quest.svg")
			badge.billboard = BaseMaterial3D.BILLBOARD_ENABLED
			badge.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
			add_child(badge)
		if badge:
			badge.visible = needed
			badge.pixel_size = .0055 / scale.x
			badge.position.y = .98


var _drops: Dictionary[String, Marker] = {}
var _mesh: ArrayMesh
var _glints: ArrayMesh


func refresh(data: Dictionary, ground: Callable, actors: Dictionary) -> void:
	var linked := {}
	if data.get("loot"):
		for enemy in data.enemies:
			if not enemy.get("loot_id"):
				continue
			var actor = actors.get(enemy.id)
			if actor and actor.visible and actor.down and actor.loot_id == enemy.loot_id:
				linked[enemy.loot_id] = actor
	var remaining := {}
	for drop in data.get("loot", []):
		var id := str(drop.id)
		if not drop.get("gold", 0) and not drop.get("items", []):
			continue
		remaining[id] = true
		if not _drops.has(id):
			if not _mesh:
				_mesh = _build_mesh()
			var fresh := Marker.new()
			fresh.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
			add_child(fresh)
			_drops[id] = fresh
		var marker := _drops[id]
		if linked.has(id):
			# Follow the contact under the resting chest, including rolled
			# bodies on grades. The server still owns the pickup coordinates.
			var actor = linked[id]
			var breadth := clampf(actor.shadow.basis.x.length(), 1., 2.)
			marker.mesh = _glints
			marker.scale = Vector3.ONE * breadth
			marker.lift = actor.loot_lift
			marker.global_position = actor.shadow.global_position + Vector3.UP * marker.lift
		else:
			var at := Vector3(drop.x, 0., drop.z)
			at.y = ground.call(at)
			marker.mesh = _mesh
			marker.scale = Vector3.ONE
			marker.lift = 0.
			marker.position = at
		marker.show_quest(not drop.get("quest_items", {}).is_empty())
	for id in _drops.keys():
		if not remaining.has(id):
			_drops[id].hide()
			_drops[id].queue_free()
			_drops.erase(id)


func pick(camera: Camera3D, mouse: Vector2, touch: bool, current := "") -> String:
	var best := INF
	var tied: Array[String] = []
	for id in _drops:
		var marker := _drops[id]
		var span := marker.scale.x
		var radius := .64 * span if marker.mesh == _glints else .32
		var center := marker.global_position + Vector3.UP * .22 * span
		if not marker.is_visible_in_tree() or not camera.is_position_in_frustum(center):
			continue
		var low := camera.unproject_position(center - Vector3.UP * marker.lift)
		var high := camera.unproject_position(center + Vector3.UP * .85 * span)
		var side := camera.unproject_position(center + camera.global_basis.x * radius)
		var width := camera.unproject_position(center).distance_to(side)
		var gap := mouse.distance_to(Geometry2D.get_closest_point_to_segment(mouse, low, high))
		if gap > maxf(width, 38. if touch else 22.):
			continue
		if gap < best - 0.5:
			tied.clear()
			best = gap
		if gap <= best + 0.5:
			tied.append(id)
	if tied.is_empty():
		return ""
	if current not in tied:
		for id in tied:
			var badge := _drops[id].badge
			if badge and badge.visible:
				return id
	return tied[(tied.find(current) + 1) % tied.size()]


# Radius and height of the leather body, gathered neck, brass tie and turned lip.
const PROFILE := [
	Vector2(.14, -.03), Vector2(.23, .055), Vector2(.24, .17), Vector2(.19, .24),
	Vector2(.09, .31), Vector2(.11, .32), Vector2(.11, .36), Vector2(.09, .37),
	Vector2(.15, .45), Vector2(.11, .45), Vector2(.02, .39)
]


func _build_mesh() -> ArrayMesh:
	var body := SurfaceTool.new()
	body.begin(Mesh.PRIMITIVE_TRIANGLES)
	const SIDES := 24
	for row in PROFILE.size():
		for col in SIDES:
			var angle := TAU * col / SIDES
			var fold := sin(angle * 8.) * (.12 if row >= 8 else .045)
			var radius: float = PROFILE[row].x * (1. + fold)
			var y: float = PROFILE[row].y + (fold * .12 if row >= 8 else 0.)
			var tint := Color("934923")
			if row == 5 or row == 6:
				tint = Color("ffc554")
			elif row == 0 or row == 10:
				tint = Color("341b0f")
			elif row == 8 or row == 9:
				tint = Color("bf7640")
			body.set_color(tint)
			body.add_vertex(Vector3(cos(angle) * radius, y, sin(angle) * radius * .86))
			if row > 0:
				var a := (row - 1) * SIDES + col
				var b := (row - 1) * SIDES + (col + 1) % SIDES
				for index in [a, b, a + SIDES, b, b + SIDES, a + SIDES]:
					body.add_index(index)
	body.generate_normals()
	var material := StandardMaterial3D.new()
	material.vertex_color_use_as_albedo = true
	material.vertex_color_is_srgb = true
	body.set_material(material)
	var mesh := body.commit()

	# One halo and six drifting glints. Animate on the GPU, without point lights.
	var sprites := SurfaceTool.new()
	sprites.begin(Mesh.PRIMITIVE_TRIANGLES)
	for i in 7:
		for uv in [Vector2.ZERO, Vector2.RIGHT, Vector2.ONE, Vector2.ZERO, Vector2.ONE, Vector2.DOWN]:
			sprites.set_uv(uv)
			sprites.add_vertex(Vector3(uv.x, uv.y, i))
	var glow := ShaderMaterial.new()
	glow.shader = Shader.new()
	glow.shader.code = GLOW
	sprites.set_material(glow)
	_glints = sprites.commit()
	_glints.custom_aabb = AABB(Vector3(-.95, -.6, -.95), Vector3(1.9, 2.25, 1.9))
	sprites.commit(mesh)
	mesh.custom_aabb = _glints.custom_aabb
	return mesh


const GLOW := """
shader_type spatial;
render_mode unshaded, blend_add, depth_draw_never, cull_disabled, fog_disabled, skip_vertex_transform;
varying float intensity;
varying float spark;

void vertex() {
	float id = VERTEX.z;
	spark = step(0.5, id);
	float phase = dot(MODEL_MATRIX[3].xz, vec2(1.21, 0.73));
	float t = fract(TIME * 0.44 + phase + id / 6.0);
	float turn = id * 2.4 + t * 3.0;
	float pulse = sin(TIME * 3.0 + phase);
	vec3 p = vec3(0.0, 0.36, 0.0);
	p += spark * vec3(cos(turn) * 0.37, t * 0.98, sin(turn) * 0.37);
	VERTEX = (MODELVIEW_MATRIX * vec4(p, 1.0)).xyz;
	// Keep the glints legible at party zoom without enlarging them in portraits.
	float wide = smoothstep(5.2, 11.4, -VERTEX.z);
	float size = mix(0.67 + 0.21 * wide, 0.109 + 0.049 * wide, spark);
	VERTEX.xy += (UV * 2.0 - 1.0) * size;
	intensity = mix(0.67 + 0.12 * pulse, sin(t * PI), spark);
}

void fragment() {
	vec2 d = abs(UV * 2.0 - 1.0);
	float falloff = max(0.0, 1.0 - length(d));
	float rays = max(0.0, falloff - 4.0 * min(d.x, d.y));
	vec3 halo = vec3(1.0, 0.54, 0.09) * falloff * falloff;
	vec3 star = vec3(1.0, 0.79, 0.30) * (rays + falloff * falloff) * 1.8;
	ALBEDO = mix(halo, star, spark);
	ALPHA = intensity;
}
"""
