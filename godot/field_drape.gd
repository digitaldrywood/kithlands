extends RefCounted
## Two damped followers per actor. The ends of a plait catch up quickly,
## while heavy cloth carries a turn out past the wearer's shoulders.
const FINISH := preload("res://field_finish.gd")
const FOLDS := """
uniform vec3 draft = vec3(0.0);
void fold(inout vec3 p, float length_ratio) {
	float h = clamp(length_ratio, 0.0, 1.0);
	float weight = h * h * (2.0 - h);
	// A moving fold travels down the cloth, with gravity drawing the
	// hem back below the billowing middle. The neck seam stays pinned.
	float phase = TIME * 3.1 - h * 6.8 + p.x * 4.4;
	float ripple = (.009 + draft.z*.021)*sin(phase)+.004*sin(phase*2.3);
	float rise = sin(3.141593*h)*smoothstep(0.,.28,h);
	float curl = .095*draft.z*rise + .023*draft.y*rise;
	float drag = weight*(.055*draft.z+.013*abs(draft.x));
	float sway = weight*draft.x;
	p.x += .144*sway + weight*(.61*ripple+.05*p.x*draft.z);
	p.y += .54*curl + drag + weight*(.032*draft.y-.23*ripple);
	p.z += weight*ripple - curl - .49*drag - .093*sway*p.x;
}
"""
const CLOTH := (
	"""
shader_type spatial;
render_mode cull_disabled;
uniform sampler2D weave : source_color, repeat_enable, filter_linear_mipmap;
uniform float steel;
uniform sampler2D finish : repeat_enable, filter_linear_mipmap;
"""
	+ FOLDS
	+ """
void vertex() { fold(VERTEX, -VERTEX.y); }
void fragment() {
	ALBEDO = texture(weave, UV).rgb * COLOR.rgb;
	vec4 tile = texture(finish,UV);
	ROUGHNESS = tile.a;
	AO = tile.b;
	NORMAL_MAP = vec3(tile.rg,1.);
	SPECULAR = mix(.21,.5,steel);
	METALLIC = steel * 0.62;
}
"""
)
const HAIR := """
shader_type spatial;
render_mode cull_disabled;
uniform sampler2D fibers : source_color, repeat_enable, filter_linear_mipmap;
uniform vec3 wake = vec3(0.0);
varying float growth;
void vertex() {
	// Blender unwraps each strand from root to tip at 4.6 UV units/metre.
	growth = max(0.0, 1.0 - UV.y);
	float tip = smoothstep(0.19, 1.82, growth);
	float wind = sin(TIME*3.1 + VERTEX.x*11.0 - growth*2.6);
	float rear = 1.0 - smoothstep(-0.04, 0.07, VERTEX.z);
	float ripple = sin(TIME*5.4 - growth*4.6 + VERTEX.x*24.0);
	float fan = clamp(VERTEX.x*7.0,-1.0,1.0) * wake.z;
	// Long locks arc around the neckline during a turn. Front strands
	// ride outwards across the collar rather than through the chest.
	float sweep = wake.x * (.29 + .71*rear);
	float tension = .054 + .014*sin(growth*2.1);
	VERTEX += tip*vec3(tension*sweep+.008*wind+.021*fan+.003*ripple,
		.017*wake.y+(.018+.008*ripple)*wake.z+.013*abs(sweep)+.002*wind,
		-.059*wake.z*rear+.005*wind+.003*ripple+.09*VERTEX.x*sweep);
}
void fragment() {
	vec2 strand = UV;
	strand.x += 0.031 * sin(growth * 6.1) + 0.016 * sin(growth * 9.3);
	vec3 pigment = texture(fibers, strand).rgb;
	float grain = texture(fibers, strand * vec2(2.21,0.78)).r;
	float soft = smoothstep(0.04, 0.78, growth);
	ALBEDO = COLOR.rgb * pigment * (0.78 + 0.29 * grain) * (0.76 + soft * 0.28);
	ROUGHNESS = clamp(0.69 - grain * 0.23, 0.46, 0.68);
	SPECULAR = 0.24 + 0.12*grain;
}
"""
static var _cloth_shader: Shader
static var _hair_shader: Shader
var _hair: ShaderMaterial
var _coat: Array[ShaderMaterial] = []
var _cape: ShaderMaterial
var _mantle: MeshInstance3D
var _body: Node3D
var _head: Node3D
var _previous := Vector3.ZERO
var _began := false
var _swing := Vector3.ZERO
var _speed := Vector3.ZERO
var _lift := Vector3.ZERO
var _flutter := Vector3.ZERO


func bind(rig: Node3D, kind: String, embroidery: ShaderMaterial) -> void:
	_cape = embroidery
	_body = rig.find_child("Traveler", true, false)
	_head = _body.get_node("Cowl")
	FINISH.cover(_head)
	FINISH.cover(_body)
	_mantle = _body.get_node("Mantle")
	if not _hair_shader:
		_hair_shader = Shader.new()
		_hair_shader.code = HAIR
		_cloth_shader = Shader.new()
		_cloth_shader.code = CLOTH
	if kind != "oren":
		_tresses(_head)
	# Fin, feather and leaf fans retain the original pivot animation.
	if kind not in ["fenn", "kest", "oren"]:
		for i in _mantle.mesh.get_surface_count():
			var source := _mantle.mesh.surface_get_material(i) as StandardMaterial3D
			var mat := ShaderMaterial.new()
			mat.shader = _cloth_shader
			mat.set_shader_parameter("weave", source.albedo_texture)
			mat.set_shader_parameter("finish", FINISH.TILES.get(source.resource_name, FINISH.TWILL))
			mat.set_shader_parameter("steel", float(source.resource_name == "steel"))
			_coat.append(mat)
			_mantle.set_surface_override_material(i, mat)


func _tresses(head: MeshInstance3D) -> void:
	for i in head.mesh.get_surface_count():
		var source := head.mesh.surface_get_material(i) as StandardMaterial3D
		if source.resource_name.ends_with("locks"):
			_hair = ShaderMaterial.new()
			_hair.shader = _hair_shader
			_hair.set_shader_parameter("fibers", source.albedo_texture)
			head.set_surface_override_material(i, _hair)
			preload("res://field_wisps.gd").new().fit(head, i, _hair)
			return


func advance(dt: float, movement: float, run := .5) -> void:
	var current := Vector3(
		_body.global_rotation.y, _head.global_position.y, _head.global_rotation.y
	)
	if not _began or dt > .24:
		_previous = current
		_began = true
	var inv := 1. / maxf(dt, .001)
	var turn := angle_difference(_previous.x, current.x) * inv
	var nod := clampf((_previous.y - current.y) * inv, -1., 1.)
	var toss := angle_difference(_previous.z, current.z) * inv
	_previous = current
	var speed := movement * (.58 + .42 * run)
	var cloth := Vector3(clampf(turn * .14, -1., 1.), nod, speed)
	var hair := Vector3(clampf(toss * .12, -1., 1.), nod, speed)
	# Semi-implicit steps are capped even on a render stall or scene change.
	var n := clampi(ceili(dt * 90.), 1, 9)
	var t := minf(dt / n, 1. / 90.)
	for step in n:
		_speed += ((cloth - _swing) * 94. - _speed * 12.) * t
		_swing += _speed * t
		_flutter += ((hair - _lift) * 284. - _flutter * 19.) * t
		_lift += _flutter * t
	if _hair:
		_hair.set_shader_parameter("wake", _lift)
	if not _mantle.visible:
		return
	if not _mantle.mesh:
		_cape.set_shader_parameter("draft", _swing)
		return
	for i in _coat.size():
		# The active cloak slot temporarily removes the base mesh.
		if not _mantle.get_surface_override_material(i):
			_mantle.set_surface_override_material(i, _coat[i])
		_coat[i].set_shader_parameter("draft", _swing)
