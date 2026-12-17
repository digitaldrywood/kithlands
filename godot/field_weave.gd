extends RefCounted
## One reusable mesh per caster. Three tapered strands wind round a luminous
## seed, all moving in the same space as the grip. No per-frame allocations.
const PROGRAM := """
shader_type spatial;
render_mode unshaded, blend_add, cull_disabled, depth_draw_never, shadows_disabled;
uniform vec3 tone : source_color;
uniform float phase;
uniform float strength;
uniform float radius;
varying float core;
varying float along;
void vertex() {
	core = step(2.5, VERTEX.x);
	vec2 uv = UV * 2.0 - 1.0;
	float t = UV.x;
	float side = uv.y;
	float lane = VERTEX.x;
	float angle = lane * 2.094395 + phase * 7.4 - (1.0 - t) * 3.7;
	float span = (1.0 - t) * radius * (0.72 + phase * 0.51);
	vec3 p = vec3(cos(angle), sin(angle * 1.46 + lane) * .70, sin(angle)) * span;
	p.y += (t - 1.0) * .045;
	p += normalize(vec3(cos(angle), -0.4, sin(angle))) * side * (.013 + .034 * t);
	// The seed faces the camera, the strands retain their three-dimensional path.
	vec3 seed = transpose(mat3(MODELVIEW_MATRIX)) * vec3(uv * .155, 0.);
	VERTEX = mix(p, seed, core) * (.48 + .52 * strength);
	along = t;
}
void fragment() {
	vec2 uv = UV * 2.0 - 1.0;
	float r2 = dot(uv, uv);
	float halo = exp(-r2 * 4.8);
	float spark = exp(-r2 * 40.0);
	float taper = smoothstep(0.0, .41, along);
	float strand = taper * (1.0 - uv.y * uv.y);
	float fade = mix(strand, halo, core);
	ALBEDO = tone * mix(1.13, 1.44, core) + vec3(.94) * spark * core;
	ALPHA = fade * strength;
}
"""
static var _ribbons: ArrayMesh
static var _shader: Shader
var _visual: MeshInstance3D
var _paint: ShaderMaterial
var origin := Vector3.ZERO
var tone := Color.WHITE


static func shared_shader() -> Shader:
	if not _ribbons:
		_make_mesh()
	return _shader


static func _make_mesh() -> void:
	_shader = Shader.new()
	_shader.code = PROGRAM
	var surface := SurfaceTool.new()
	surface.begin(Mesh.PRIMITIVE_TRIANGLES)
	var index := 0
	for lane in 4:
		var count := 20 if lane < 3 else 1
		for i in count + 1:
			for side in 2:
				surface.set_uv(Vector2(float(i) / count, side))
				surface.add_vertex(Vector3(lane, i, side))
			if i > 0:
				for k in [-2, -1, 0, -1, 1, 0]:
					surface.add_index(index + k)
			index += 2
	_ribbons = surface.commit()


func present(bones: Skeleton3D, point: Vector3, color: Color, t: float, power: float, radius: float) -> void:
	origin = bones.to_global(point)
	tone = color
	if power < .01:
		if _visual:
			_visual.hide()
		return
	if not _visual:
		if not _ribbons:
			_make_mesh()
		_visual = MeshInstance3D.new()
		_visual.mesh = _ribbons
		_visual.custom_aabb = AABB(Vector3.ONE * -.6, Vector3.ONE * 1.2)
		_visual.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
		_paint = ShaderMaterial.new()
		_paint.shader = _shader
		_visual.material_override = _paint
		bones.add_child(_visual)
	_visual.position = point
	_visual.show()
	_paint.set_shader_parameter("tone", tone)
	_paint.set_shader_parameter("phase", t)
	_paint.set_shader_parameter("strength", power)
	_paint.set_shader_parameter("radius", radius)


func follow(bones, hand: MeshInstance3D) -> void:
	var healing: bool = bones.support.mending()
	var t: float = bones.support.phase if healing else 1. - bones.swing_clock
	var light := smoothstep(.07, .38, t) * (1. - smoothstep(.5, .78, t))
	if not healing and bones.volley.active:
		var wrist: Transform3D = bones.get_bone_global_pose(bones.find_bone("WristR"))
		var seed: Vector3 = wrist * (hand.transform * bones.volley.spark())
		light = smoothstep(.21, .49, t) * (1. - smoothstep(.61, .73, t))
		present(bones, seed, Color("6cfbd5"), t, light, .12)
		origin = bones.to_global(wrist * (hand.transform * bones.volley.tip()))
		return
	var palm: Transform3D = bones.get_bone_global_pose(bones.find_bone("WristL"))
	var seed := palm * Vector3(-.024, -.323, .132)
	# Clear the open book, flask or charm. With a free palm the light
	# follows the opening fingers instead of hovering above the forearm.
	var held := bones._hand.get_node_or_null("FittedOffHand") as MeshInstance3D
	if bones.career == "Oathkeeper" and held and held.visible:
		seed = palm * (held.transform * Vector3(0., 0., .17))
	elif healing and held and held.visible:
		# Rest the light on the cover emblem or the hanging lantern's ring.
		if held.get_meta("cast_book", false):
			seed = palm * (held.transform * Vector3(0., 0., .104))
		else:
			seed += Vector3(0., .111, .047)
	else:
		seed += Vector3(0., .235 if held and held.visible else .075, .047)
	var hue := Color("9efddd")
	var spread := .231
	match bones.career:
		"Oathkeeper":
			hue = Color("ffda82")
			spread = .265
		"Field Alchemist":
			hue = Color("51daff")
			spread = .18
		"Fen Druid":
			hue = Color("c1f86a")
			spread = .31
		"Ember Mage":
			hue = Color("ff883b")
			spread = .265
	if not healing:
		light = smoothstep(.015, .26, t) * (1. - smoothstep(.43, .66, t))
	present(bones, seed, hue, t, light * (1. - bones.fallen), spread)


func clear() -> void:
	if _visual and _visual.visible:
		_visual.hide()
