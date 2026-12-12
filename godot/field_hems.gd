extends RefCounted
## Skirts respond to the legs inside them. Leave the chest, belt and sleeve
## meshes rigid and stretch only cloth below the hip along the lifted knee.
const LIFT := """
uniform float flexible;
uniform float length_scale;
uniform vec4 knee;
uniform vec4 ankle;
uniform vec3 hem_wake;
void drape(inout vec3 point) {
	float drop = max(0., .979 - point.y);
	if(drop>0.0001) {
		float side = smoothstep(-.099,.099,point.x);
		float shin = smoothstep(.38,.81,drop);
		vec4 delta = mix(knee, ankle, shin);
		float dir = sign(point.z);
		float push = max(0., dir*mix(delta.y,delta.w,side));
		float middle = 1.0 - smoothstep(.0,.105,abs(point.x));
		push = mix(push, max(push,max(dir*delta.y,dir*delta.w)), 0.72*middle);
		float gain = smoothstep(.0, length_scale, drop)*flexible;
		float edge = smoothstep(.003,.116,abs(point.z));
		push = min(.38, push);
		point.z += dir * push * gain * (.18+.82*edge);
		point.x += mix(delta.x, delta.z, side)*gain*.78;
		point.x += sign(point.x)*gain*push*.091;
		point.y += min(.092,push*push*.67)*gain*edge;
		// Spread the robe behind the supporting leg. Both the inset apron
		// and lining use identical coordinates so trim never separates.
		float loose = smoothstep(.35,.91,drop);
		float back = 1.-smoothstep(-.18,.03,point.z);
		float wave = sin(TIME*4.1+point.x*8.-drop*5.);
		point.z -= loose*back*(.109*hem_wake.z+.019*wave);
		point.x += loose*(.097*hem_wake.x+.046*point.x*hem_wake.z);
		float billow = smoothstep(.03,.26,abs(mix(delta.y,delta.w,side)));
		point.y += loose*(.014*abs(hem_wake.x)+(.056+.091*billow)*hem_wake.z+.009*wave);
	}
}
"""
const DRAPE := (
	"""
shader_type spatial;
render_mode cull_disabled;
uniform sampler2D pattern : source_color, repeat_enable, filter_linear_mipmap;
uniform sampler2D relief : repeat_enable, filter_linear_mipmap;
uniform vec3 tint : source_color;
uniform float gloss;
uniform float metal;
uniform float specular;
"""
	+ LIFT
	+ """
void vertex() { drape(VERTEX); }
void fragment() {
	ALBEDO = COLOR.rgb * tint * texture(pattern,UV).rgb;
	METALLIC = metal;
	vec4 tile = texture(relief,UV);
	SPECULAR=specular;
	ROUGHNESS = clamp(gloss*tile.a,.22,.95);
	AO = tile.b;
	AO_LIGHT_AFFECT = .38;
	ALBEDO *= mix(1.,tile.b,.27);
	NORMAL_MAP = vec3(tile.rg,1.);
}
"""
)
static var shader: Shader
var _surfaces: Array[ShaderMaterial] = []
var _coat: MeshInstance3D
var _right: Node3D
var _left: Node3D
var _shin_r: Node3D
var _shin_l: Node3D
var _flex := 1.


func bind(body: Node3D, coat: MeshInstance3D, armor: String) -> void:
	_surfaces.clear()
	_coat = coat
	if body.has_node("Tail") or not coat.mesh:
		return
	if not shader:
		shader = Shader.new()
		shader.code = DRAPE
	_flex = {"Plate": .68, "Cloth": .71, "Mail": 1.08}.get(armor, 1.)
	var reach: float = .412 if armor == "Cloth" else .325
	# The independent leg-slot apron must bend with its parent robe,
	# including the edge trim and gems. Its own paint leaves armor rigid.
	if armor == "Cloth":
		var apron := body.get_node_or_null("FittedLegs") as MeshInstance3D
		if apron:
			var overlay := apron.material_override as ShaderMaterial
			overlay.set_shader_parameter("length_scale", reach)
			overlay.set_shader_parameter("flexible", _flex)
			_surfaces.append(overlay)
	_right = body.get_node("ThighR")
	_left = body.get_node("ThighL")
	_shin_r = _right.get_node("BootR")
	_shin_l = _left.get_node("BootL")
	for i in coat.mesh.get_surface_count():
		var original := coat.get_active_material(i) as StandardMaterial3D
		if not original:
			continue
		var mat := ShaderMaterial.new()
		mat.shader = shader
		mat.set_shader_parameter("pattern", original.albedo_texture)
		mat.set_shader_parameter("specular", original.metallic_specular)
		mat.set_shader_parameter("relief", original.normal_texture)
		mat.set_shader_parameter("metal", original.metallic)
		mat.set_shader_parameter("gloss", original.roughness)
		mat.set_shader_parameter("tint", original.albedo_color)
		mat.set_shader_parameter("flexible", _flex)
		mat.set_shader_parameter("length_scale", reach)
		coat.set_surface_override_material(i, mat)
		_surfaces.append(mat)


func update(wake := Vector3.ZERO) -> void:
	if _surfaces.is_empty() or not _coat.is_visible_in_tree():
		return
	var inverse := _coat.global_transform.affine_inverse()
	var l := inverse * _shin_l.global_transform
	var r := inverse * _shin_r.global_transform
	var knee := Vector4(l.origin.x + .112, l.origin.z - .013, r.origin.x - .112, r.origin.z - .013)
	var a := l * Vector3(0, -.378, .041)
	var b := r * Vector3(0, -.378, .041)
	var ankle := Vector4(a.x + .112, a.z - .045, b.x - .112, b.z - .045)
	for mat in _surfaces:
		mat.set_shader_parameter("knee", knee)
		mat.set_shader_parameter("ankle", ankle)
		mat.set_shader_parameter("hem_wake", wake)
