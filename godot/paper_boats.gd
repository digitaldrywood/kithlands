extends Node3D
## The memorial flotilla drifts in the eddy below Kingfisher Bridge.
const MOORINGS := [0, 2, 5, 3, 6, 1, 4]
var boats: Array[MeshInstance3D] = []
var lamps: Array[ShaderMaterial] = []
var lamp_tint := Vector3.ONE
var clock := 0.
var ceremony := 0.
var pattern: ArrayMesh
var gleam: Shader


static func _fold(st: SurfaceTool, tint: Color, a: Vector3, b: Vector3, c: Vector3) -> void:
	st.set_color(tint)
	st.add_vertex(a)
	st.add_vertex(b)
	st.add_vertex(c)


static func _paper() -> ArrayMesh:
	var paper := StandardMaterial3D.new()
	paper.cull_mode = BaseMaterial3D.CULL_DISABLED
	paper.vertex_color_use_as_albedo = true
	paper.vertex_color_is_srgb = true
	paper.roughness = .84
	paper.emission_enabled = true
	paper.emission = Color("583711")
	paper.emission_energy_multiplier = .34
	var st := SurfaceTool.new()
	st.begin(Mesh.PRIMITIVE_TRIANGLES)
	st.set_material(paper)
	var keel := Vector3(0, -.073, 0)
	var ridge := Vector3(0, .258, 0)
	for side: float in [-1., 1.]:
		var lip := Vector3(.173 * side, .117, 0)
		var crease := Vector3(.074 * side, .038, 0)
		var chine := Vector3(.104 * side, -.043, 0)
		for tip: float in [-1., 1.]:
			var end := Vector3(0, .202, .426 * tip)
			var seam := Vector3(0, -.042, .241 * tip)
			var deck := Vector3(0, .061, .214 * tip)
			var rim := lip.lerp(chine, .15)
			var prow := end.lerp(seam, .092)
			_fold(st, Color("935332"), keel, chine, seam)
			_fold(st, Color("ffe7be"), chine, rim, seam)
			_fold(st, Color("d5a372"), rim, prow, seam)
			_fold(st, Color("a35618"), rim, lip, prow)
			_fold(st, Color("ffcf58"), lip, end, prow)
			_fold(st, Color("aa653e"), lip, crease, end)
			_fold(st, Color("87502c"), end, deck, crease)
			_fold(st, Color("ffeac7"), ridge, crease, deck)
			var fold := crease.lerp(ridge, .53)
			_fold(st, Color("e59c32"), fold, ridge, deck.lerp(ridge, .45))
			_fold(st, Color("706031"), ridge, Vector3(side * .018, .244, 0), Vector3(0, .31, tip * .01))
	st.generate_normals()
	var mesh := st.commit()
	var sheen := SurfaceTool.new()
	sheen.begin(Mesh.PRIMITIVE_TRIANGLES)
	for layer in 2:
		for uv: Vector2 in [Vector2.ZERO, Vector2.RIGHT, Vector2.ONE, Vector2.ZERO, Vector2.ONE, Vector2.DOWN]:
			sheen.set_uv(uv)
			sheen.add_vertex(Vector3(uv.x - .5, layer, uv.y - .5))
	sheen.commit(mesh)
	mesh.custom_aabb = AABB(Vector3(-.75, -.4, -1.), Vector3(1.5, 1.5, 1.75))
	return mesh


func _launch() -> void:
	if not pattern:
		pattern = _paper()
		gleam = Shader.new()
		gleam.code = WICK
	var skiff := MeshInstance3D.new()
	skiff.mesh = pattern
	skiff.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
	skiff.scale *= .64 + .042 * (boats.size() % 3)
	var lamp := ShaderMaterial.new()
	lamp.shader = gleam
	lamp.set_shader_parameter(&"tint", lamp_tint)
	skiff.set_surface_override_material(1, lamp)
	add_child(skiff)
	boats.append(skiff)
	lamps.append(lamp)


func drift(count: int, center: Vector3, dt: float, lit: bool = false) -> void:
	visible = count > 0 and absf(center.x) < 24 and absf(center.z) < 31
	if ceremony > 0. and (not lit or count <= 0):
		ceremony = 0.
		for lamp in lamps:
			lamp.set_shader_parameter(&"fire", 0.)
	if not visible:
		return
	while boats.size() < count:
		_launch()
	clock += dt
	var previous := ceremony
	if lit:
		ceremony = minf(3., ceremony + dt)
	for i in boats.size():
		var skiff := boats[i]
		skiff.visible = i < count
		if not skiff.visible:
			continue
		var slot := float(i) / count
		if lamp_tint == Vector3.ONE and count <= MOORINGS.size():
			slot = float(MOORINGS[i]) / MOORINGS.size()
		var phase := slot * TAU + .21 * clock
		var x := .81 * cos(phase) + .016 * sin(phase * 3. + clock)
		var z := 2.32 + .82 * sin(phase)
		var bob := .011 * sin(clock * 3.3 + phase * 4.)
		skiff.position = Vector3(x, -.288 + bob, z)
		var yaw := atan2(-.81 * sin(phase), .82 * cos(phase)) + .08 * sin(clock + i)
		skiff.rotation = Vector3(.046 * sin(clock * 2. + i), yaw, .066 * sin(clock * 3. + phase))
		if ceremony != previous:
			lamps[i].set_shader_parameter(&"fire", smoothstep(.24 * i, .24 * i + .44, ceremony))


const WICK := """
shader_type spatial;
render_mode unshaded, blend_add, depth_draw_never, cull_disabled, skip_vertex_transform;
uniform vec3 tint = vec3(1.0);
uniform float fire = 0.0;
varying float layer;
varying float pulse;

void vertex() {
	layer = VERTEX.y;
	float t = TIME + dot(MODEL_MATRIX[3].xz, vec2(2.3, 1.4));
	pulse = 0.91 + 0.06 * sin(t * 11.3) + 0.03 * cos(t * 17.5);
	if (layer > 0.5) {
		VERTEX = (MODELVIEW_MATRIX * vec4(0.0, 0.333, 0.0, 1.0)).xyz;
		VERTEX.xy += (UV - 0.5) * 1.06 * fire;
	} else {
		vec4 world = MODEL_MATRIX * vec4(VERTEX.x * 1.23, 0., VERTEX.z * 1.62 - 0.18, 1.0);
		world.y = -0.269;
		VERTEX = (VIEW_MATRIX * world).xyz;
	}
}

void fragment() {
	vec2 p = UV * 2.0 - 1.0;
	if (layer > 0.5) {
		float halo = max(0.0, 1.0 - length(p));
		p.x += p.y * sin(TIME * 6.) * 0.13;
		float flame = 1.0 - smoothstep(0.02, 0.14, length(p * vec2(1.3 + p.y * 2., 0.78 / pulse)));
		ALBEDO = tint * (vec3(.72, .24, .04) * halo * halo * halo + vec3(2.1, 1.45, .53) * flame);
		ALPHA = fire * pulse;
	} else {
		p.y -= .22;
		float trailing = max(0., -p.y);
		float wake = abs(p.x) - .2 - trailing * .49;
		float edge = 1. - smoothstep(.003, .063, abs(wake + .024 * sin(p.y * 21. + TIME * 4.)));
		float ripple = edge * smoothstep(.04, .39, trailing) * (1. - smoothstep(.46, 1.13, trailing));
		float glint = .68 + .32 * sin(28. * p.y + TIME * 6. + 2. * sin(p.x * 9.));
		float falloff = max(0., 1. - length(p * vec2(1.08, 1.39)));
		ALBEDO = tint * vec3(.88, .39, .075) * fire * falloff * falloff + vec3(.26,.41,.4) * ripple;
		ALPHA = glint * pulse;
	}
}
"""
