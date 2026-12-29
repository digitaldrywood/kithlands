extends Node3D
## A drop outlives its actor. Both surfaces are shared by all visible drops.
class Marker extends MeshInstance3D:
	var lift := 0.
	var priority := 0
	var loot_kind := 0.
	var badge: Sprite3D
	var rig: Node3D
	var parts: Array[Node] = []

	func follow(body: Node3D) -> void:
		if not body:
			rig = null
			parts.clear()
		elif body != rig:
			rig = body
			parts = body.find_children("*", "MeshInstance3D", true, false)

	func center() -> Vector3:
		return global_position + Vector3.UP * .22 * scale.x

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
			badge.position.y = 1.84 if loot_kind > 0. else .98


var _drops: Dictionary[String, Marker] = {}
var _mesh: ArrayMesh
var _glints: ArrayMesh
var _focus: MeshInstance3D


func focus_gathering(active: bool, spot := Vector3.ZERO, still := false) -> void:
	if not active:
		if _focus:
			_focus.hide()
		return
	if not _focus:
		_focus = _light()
		_focus.scale = Vector3(.72, .53, .72)
		add_child(_focus)
	_focus.position = spot - Vector3.UP * .15
	var glow := _focus.material_override as ShaderMaterial
	if glow.get_shader_parameter("still") != still:
		glow.set_shader_parameter("still", still)
	_focus.show()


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
		var items = drop.get("items")
		if not drop.get("gold", 0) and not items:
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
			marker.follow(actor.rig)
			marker.mesh = _glints
			marker.scale = Vector3.ONE * breadth
			marker.lift = actor.loot_lift
			marker.global_position = actor.shadow.global_position + Vector3.UP * marker.lift
		else:
			var at := Vector3(drop.x, 0., drop.z)
			at.y = ground.call(at)
			marker.follow(null)
			marker.mesh = _mesh
			marker.scale = Vector3.ONE
			marker.lift = 0.
			marker.position = at
		var kind := -1.
		if items:
			kind = 0.
			for item in items:
				if item.get("slot", ""):
					kind = 1.
					break
		if marker.loot_kind != kind:
			marker.loot_kind = kind
			marker.set_instance_shader_parameter(&"loot_kind", kind)
		var quest: bool = not drop.get("quest_items", {}).is_empty()
		marker.priority = (2 if drop.get("near", false) else 0) + int(quest)
		marker.show_quest(quest)
	for id in _drops.keys():
		if not remaining.has(id):
			_drops[id].hide()
			_drops[id].queue_free()
			_drops.erase(id)


func shortcut_marker(prompt: Button) -> Marker:
	if not prompt or not prompt.is_visible_in_tree():
		return null
	return _drops.get(prompt.get_meta("pile", ""))


func pick(camera: Camera3D, mouse: Vector2, touch: bool, current := "") -> String:
	var best := INF
	var tied: Array[String] = []
	for id in _drops:
		var marker := _drops[id]
		var span := marker.scale.x
		var radius := .64 * span if marker.mesh == _glints else .32
		var center := marker.center()
		if not marker.is_visible_in_tree() or not camera.is_position_in_frustum(center):
			continue
		var low := camera.unproject_position(center - Vector3.UP * marker.lift)
		var height := 1.36 if marker.loot_kind > 0. else 1.07
		if marker.badge and marker.badge.visible:
			height = maxf(height, marker.badge.position.y)
		var high := camera.unproject_position(marker.global_position + Vector3.UP * height * span)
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
		if _drops.is_empty():
			return ""
		var origin := camera.project_ray_origin(mouse)
		var direction := camera.project_ray_normal(mouse)
		var closest := ""
		for id in _drops:
			var marker := _drops[id]
			if not marker.is_visible_in_tree():
				continue
			for part in marker.parts:
				if not is_instance_valid(part):
					continue
				var depth := preload("res://field_pick.gd").mesh_depth(part, camera, origin, direction)
				if depth >= camera.near and depth <= camera.far and depth < best:
					closest = id
					best = depth
		return closest
	if current in tied:
		return tied[(tied.find(current) + 1) % tied.size()]
	var preferred := tied[0]
	for id in tied:
		if _drops[id].priority > _drops[preferred].priority:
			preferred = id
	return preferred


# Radius and height of the leather body, gathered neck, brass tie and turned lip.
const PROFILE := [
	Vector2(.14, -.03), Vector2(.23, .055), Vector2(.24, .17), Vector2(.19, .24),
	Vector2(.09, .31), Vector2(.11, .32), Vector2(.11, .36), Vector2(.09, .37),
	Vector2(.15, .45), Vector2(.11, .45), Vector2(.02, .39)
]


static func pouch_mesh() -> ArrayMesh:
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
	material.vertex_color_is_srgb = not OS.has_feature("web")
	if OS.has_feature("web"):
		material.cull_mode = BaseMaterial3D.CULL_DISABLED
	body.set_material(material)
	return body.commit()


func _build_mesh() -> ArrayMesh:
	var mesh := pouch_mesh()

	# One halo and six drifting glints. Animate on the GPU, without point lights.
	var sprites := _stars()
	_glints = sprites.commit()
	_glints.custom_aabb = AABB(Vector3(-.95, -.6, -.95), Vector3(1.9, 2.5, 1.9))
	sprites.commit(mesh)
	mesh.custom_aabb = _glints.custom_aabb
	return mesh


static var _chest_light: ArrayMesh
static var _program: Shader


static func _light() -> MeshInstance3D:
	if not _chest_light:
		_chest_light = _stars().commit()
		_chest_light.custom_aabb = AABB(Vector3(-1., -.5, -1.), Vector3(2., 3., 2.))
	var light := MeshInstance3D.new()
	light.mesh = _chest_light
	light.material_override = _chest_light.surface_get_material(0).duplicate()
	light.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
	light.hide()
	return light


static func chest_light(chest: MeshInstance3D) -> MeshInstance3D:
	var light := _light()
	light.material_override.set_shader_parameter("coffer", true)
	light.visibility_range_end = chest.visibility_range_end
	light.visibility_range_end_margin = chest.visibility_range_end_margin
	chest.add_child(light)
	return light


static func _stars() -> SurfaceTool:
	var sprites := SurfaceTool.new()
	sprites.begin(Mesh.PRIMITIVE_TRIANGLES)
	for i in 7:
		for uv in [Vector2.ZERO, Vector2.RIGHT, Vector2.ONE, Vector2.ZERO, Vector2.ONE, Vector2.DOWN]:
			sprites.set_uv(uv)
			sprites.add_vertex(Vector3(uv.x, uv.y, i))
	var glow := ShaderMaterial.new()
	glow.shader = shared_shader()
	sprites.set_material(glow)
	return sprites


static func shared_shader() -> Shader:
	if not _program:
		_program = Shader.new()
		_program.code = GLOW
	return _program


const GLOW := """
shader_type spatial;
render_mode unshaded, blend_add, depth_draw_never, cull_disabled, fog_disabled, skip_vertex_transform;
instance uniform float loot_kind = 0.0;
uniform bool coffer = false;
uniform bool still = false;
uniform float opening = 0.0;
varying float intensity;
varying float spark;

void vertex() {
	float id = VERTEX.z;
	spark = step(0.5, id);
	float phase = dot(MODEL_MATRIX[3].xz, vec2(1.21, 0.73));
	float clock = still ? 0.0 : TIME;
	bool coins = loot_kind < 0.0;
	bool gear = loot_kind > 0.0;
	float count = coins ? 3. : (gear ? 5. : 6.);
	float t = fract(clock * 0.44 + phase + id / count);
	float turn = id * 2.4 + t * 3.0;
	float pulse = sin(clock * 3.0 + phase);
	vec3 p = vec3(0.0, 0.36, 0.0);
	p += spark * vec3(cos(turn) * 0.37, t * 0.98, sin(turn) * 0.37);
	bool jewel = gear && id > 5.5;
	if (coins) {
		p.y = .36 + spark * (.09 + t * .32);
		p.xz *= .76;
	} else if (gear) {
		p.xz *= 1.0 - t * .71;
		if (jewel) {
			p = vec3(0., 1.34 + .045 * pulse, 0.);
		}
	}
	float burst = sin(PI * opening);
	if (coffer) {
		float radius = .48 + .15 * burst;
		p = mix(vec3(0., .53, .43), vec3(cos(turn) * radius, .61 + .76 * t + .73 * opening, sin(turn) * radius), spark);
	}
	VERTEX = (MODELVIEW_MATRIX * vec4(p, 1.0)).xyz;
	// Keep the glints legible at party zoom without enlarging them in portraits.
	float wide = smoothstep(5.2, 11.4, -VERTEX.z);
	float size = mix(0.67 + 0.21 * wide, 0.109 + 0.049 * wide, spark);
	if (coffer) {
		size *= mix(.77, 1.26, spark) * (1. + .58 * burst);
	}
	if (coins) {
		size *= id > 3.5 ? 0. : mix(.67, .76, spark);
	}
	vec2 span = jewel ? vec2(.25, .42) * (1. + .12 * pulse) : vec2(size);
	VERTEX.xy += (UV * 2.0 - 1.0) * span;
	intensity = mix(0.67 + 0.12 * pulse, sin(t * PI), spark);
	if (coins) {
		intensity *= .83;
	} else if (jewel) {
		intensity = 1.;
	}
	if (coffer) {
		intensity *= (1. + burst) * (1. - smoothstep(.45, 1., opening));
	}
}

void fragment() {
	vec2 d = abs(UV * 2.0 - 1.0);
	float falloff = max(0.0, 1.0 - length(d));
	float rays = max(0.0, falloff - 4.0 * min(d.x, d.y));
	vec3 halo = vec3(1.0, 0.54, 0.09) * falloff * falloff;
	vec3 star = vec3(1.0, 0.79, 0.30) * (rays + falloff * falloff) * 1.8;
	if (loot_kind > 0.) {
		halo = vec3(.08, .58, .68) * falloff * falloff;
		star = vec3(.42, .98, 1.) * (rays + falloff * falloff) * 1.8;
	}
	ALBEDO = mix(halo, star, spark);
	ALPHA = intensity;
}
"""
