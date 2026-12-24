extends RefCounted
## Damped followers per actor. The ends of a plait catch up quickly,
## while heavy cloth carries a turn out past the wearer's shoulders.
const FINISH := preload("res://field_finish.gd")
const CLOTH_DROP := "min(max(0.0, gap - edge) * sag, gap - 0.002)"
const BANK := """
uniform vec4 fabric_grade = vec4(0.);
uniform float fabric_deck = 0.;
vec4 fabric_plane(vec4 plane, mat4 model, vec3 vertex) {
	if (fabric_grade.w > 0.) {
		vec3 world = (model * vec4(vertex, 1.)).xyz;
		float ramp = dot(world.xz, fabric_grade.xy) + fabric_grade.z;
		world.y = clamp(ramp, 0., fabric_grade.w) + fabric_deck;
		plane.w = -dot(world, plane.xyz);
	}
	return plane * model;
}
"""
const FOLDS := BANK + """
uniform vec3 draft = vec3(0.0);
uniform vec3 trailing = vec3(0.0);
uniform vec4 bank_plane = vec4(0.0);
uniform float settled = 0.0;
void fold(inout vec3 p, inout vec3 normal, float length_ratio, mat4 model) {
	// Pin the yoke. The moving folds start below the shoulder seam.
	float h = clamp((length_ratio - .08) / .92, 0.0, 1.0);
	float weight = h*h*(2.-h);
	float reach = smoothstep(.20, 1., h);
	vec3 pull = mix(draft, trailing, reach);
	// Torso and lining share the collar. The last handspan of material
	// can still be travelling left after the shoulder turns right.
	vec3 rest = p;
	float phase = TIME * 3.1 - h * 6.8 + p.x * 4.4;
	float tension = clamp(abs(pull.x)*.54 + pull.z, 0., 1.);
	float ripple = (.006 + tension*.024)*sin(phase)+.004*sin(phase*2.3);
	float slope = (.006 + tension*.024)*cos(phase)+.0092*cos(phase*2.3);
	float rise = sin(3.141593*h)*smoothstep(0.,.28,h);
	float curl = .095*pull.z*rise + .023*pull.y*rise;
	float drag = weight*(.057*pull.z+.019*abs(pull.x));
	float sway = weight*pull.x;
	float twist = (draft.x-trailing.x)*rise;
	// Outside pleats open on the turn. The lee edge rolls away from the leg.
	float outer = smoothstep(.16,.36,abs(p.x))*weight;
	float roll = outer * max(0.,-sign(p.x)*pull.x);
	float billow = outer * tension * sin(phase + p.x*4.);
	p.x += .148*sway + weight*(.61*ripple+.05*p.x*pull.z)+.041*twist + .015*billow;
	p.y += .54*curl + drag + weight*(.032*pull.y-.23*ripple)+.024*sway*sway+.049*roll+.018*billow;
	p.z += weight*ripple - curl - .57*drag - .17*sway*p.x - .031*abs(twist) - .074*roll + .015*billow;
	// Never push the loaded inside fold through the back or the skirt.
	p.z = min(p.z, rest.z + .011*weight);
	// Turn the light along the travelling crest and the arc of the cloth.
	float bend = (weight*6.8*slope - (4.*h-3.*h*h)*ripple)
		+ (.095*pull.z+.023*pull.y)*3.141593*cos(3.141593*h)*smoothstep(0.,.28,h);
	normal.xy -= normal.z*vec2(4.4*weight*slope, bend);
	normal.y += dot(normal, p-rest)*1.56;
	normal.x += normal.z*(.17*sway + .26*sign(p.x)*roll);
	if(settled > 0.) {
		vec4 local_plane = fabric_plane(bank_plane, model, p);
		float gap = dot(local_plane, vec4(p, 1.));
		float sag = settled * smoothstep(.12, .94, h);
		float edge = .024 + .012 * sin(rest.x * 31. + h * 4.);
		float drop_by = """ + CLOTH_DROP + """;
		vec3 down = local_plane.xyz / max(.0001, dot(local_plane.xyz, local_plane.xyz));
		p -= down * drop_by;
		normal = mix(normal, normalize(local_plane.xyz) * sign(dot(normal, down)), sag * .78);
	}
	normal = normalize(normal);
}
"""
const CLOTH := (
	"""
shader_type spatial;
render_mode cull_disabled;
uniform sampler2D weave : source_color, repeat_enable, filter_linear_mipmap;
uniform float steel;
uniform vec2 drop;
uniform sampler2D finish : repeat_enable, filter_linear_mipmap;
"""
	+ FOLDS
	+ """
void vertex() {
	vec3 rest = NORMAL;
	fold(VERTEX, NORMAL, (drop.x - VERTEX.y) * drop.y, MODEL_MATRIX);
	// Parallel transport the original weave over the new surface.
	TANGENT = normalize(TANGENT - NORMAL * dot(TANGENT, NORMAL));
	BINORMAL = cross(NORMAL,TANGENT) * sign(dot(cross(rest,TANGENT),BINORMAL));
}
void fragment() {
	if(dot(NORMAL,VIEW)<0.) NORMAL = -NORMAL;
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
uniform sampler2D strands : repeat_enable, filter_linear_mipmap;
uniform bool has_strands = false;
uniform vec3 wake = vec3(0.0);
uniform vec3 ends = vec3(0.0);
uniform bool bound_front = false;
varying float growth;
void vertex() {
	// Blender unwraps each strand from root to tip at 4.6 UV units/metre.
	growth = max(0.0, 1.0 - UV.y);
	float tip = smoothstep(0.19, 1.82, growth);
	// The ties on the temple braids and beard are fixed to the Cowl.
	// Fade wind above those clasps, leaving the back of the head free.
	if (bound_front) {
		tip *= 1. - smoothstep(.045, .113, VERTEX.z) * (1. - smoothstep(-.066, .082, VERTEX.y));
	}
	vec3 air = mix(wake, ends, smoothstep(.57, 1.98, growth));
	float wind = sin(TIME*3.1 + VERTEX.x*11.0 - growth*2.6);
	float rear = 1.0 - smoothstep(-0.04, 0.07, VERTEX.z);
	float ripple = sin(TIME*5.4 - growth*4.6 + VERTEX.x*24.0);
	float fan = clamp(VERTEX.x*7.0,-1.0,1.0) * air.z;
	// Long locks arc around the neckline during a turn. Front strands
	// ride outwards across the collar rather than through the chest.
	float sweep = air.x * (.29 + .71*rear);
	float tension = .054 + .014*sin(growth*2.1);
	float lift = (.018+.008*ripple)*air.z+.015*abs(sweep);
	float collar = .021*abs(sweep)+.015*air.z;
	vec3 offset = tip*vec3(tension*sweep+.007*wind+.021*fan+.003*ripple,
		.017*air.y+lift+.002*wind,
		-.066*air.z*rear+.005*wind+.003*ripple+.07*VERTEX.x*sweep + (1.-rear)*collar);
	VERTEX += offset;
	NORMAL = normalize(NORMAL + vec3(0.,dot(NORMAL,offset)*2.,0.));
}
void fragment() {
	vec2 strand = UV;
	strand.x += 0.031 * sin(growth * 6.1) + 0.016 * sin(growth * 9.3);
	vec3 pigment = texture(fibers, strand).rgb;
	// U wraps at the back of each lock. All crosswise frequencies
	// must complete whole cycles so both sides share a highlight.
	float grain = texture(fibers, strand * vec2(2., .78)).r;
	float soft = smoothstep(.025, .73, growth);
	float comb = strand.x * TAU;
	// Fade narrow ridges before they shrink below a pixel at party zoom.
	float detail = 1. - smoothstep(.022, .091, fwidth(strand.x));
	float wave = sin(comb * 7. + growth * 3.1) * detail;
	float grooves = sin(comb * 13. + 1.4 * wave - growth * 2.3) * detail;
	float variation = (grain - .58) * .54 + .075 * wave + .055 * grooves;
	NORMAL = normalize(NORMAL + TANGENT * variation);
	// Light scatters across the width of a lock. Subdue the shine
	// along its length, particularly at a grazing camera angle.
	float across = 1. - abs(dot(BINORMAL, VIEW));
	float rim = 1. - clamp(dot(NORMAL, VIEW), 0., 1.);
	float sheen = rim * rim * across * (.18 + .16 * grain);
	float shade = (.65 + soft * .39) * (.73 + .36 * grain);
	ALBEDO = COLOR.rgb * pigment * (shade + sheen + .052 * grooves);
	ROUGHNESS = clamp(.76 - grain * .28 + .04 * wave, .46, .78);
	SPECULAR = .115 + .15 * grain * across;
	if (has_strands) {
		vec4 relief = texture(strands, strand);
		vec2 slope = (relief.rg * 2. - 1.) * .89;
		NORMAL = normalize(NORMAL + slope.x * TANGENT + slope.y * BINORMAL);
		ROUGHNESS = mix(ROUGHNESS, relief.a, .84);
		AO = relief.b;
	}
}
"""
# Authored plaits carry a separate gold ferrule. The UV length stays
# identical across each interlocked ring and across the end fitting.
const BRAID := """
shader_type spatial;
render_mode cull_disabled;
uniform vec3 follow;
void vertex() {
	float h = UV.x;
	float pull = smoothstep(.05,1.,h);
	float jewel = step(1.5,UV.y);
	float side = sign(VERTEX.x);
	float trail = sin(TIME*3.5 + side*.9 - h*2.1);
	float fan = abs(follow.x) + .51*follow.z;
	vec3 drift = vec3(.043*follow.x + side*.013*fan + .004*trail,
		.018*fan + .013*follow.y, .021*fan + .008*follow.z + .003*trail);
	// Earrings have a much shorter chain. Marks have h=0 at every vertex.
	VERTEX += drift * pull * mix(1.,.32,jewel);
}
void fragment(){
	float metal = step(.5,UV.y);
	// The three ropes carry growth along U and a third-turn across V.
	// Face marks stay at (0,0), glass and gold stay in V >= 1.
	float twist = sin(226.195*UV.y + 1.7*sin(UV.x*26.));
	float woven = (1. - metal)*step(.001, UV.x);
	ALBEDO = COLOR.rgb * (1. + woven*(.12*twist - .06));
	ROUGHNESS = mix(.59-.07*twist*woven,.32,metal);
	METALLIC = .57*metal;
	SPECULAR = mix(.24,.46,metal);
}
"""
const WIND := &"field_wind"
static var _cloth_shader: Shader
static var _hair_shader: Shader
static var _braid_shader: Shader
var hem := Vector3.ZERO
var _hair: ShaderMaterial
var _braid: ShaderMaterial
var _coat: Array[ShaderMaterial] = []
var _cape: ShaderMaterial
var _mantle: MeshInstance3D
var _body: Node3D
var _head: Node3D
var _wearer: Node3D
var _position := Vector3.ZERO
var _travel := Vector3.BACK
var _previous := Vector3.ZERO
var _began := false
var _swing := Vector3.ZERO
var _speed := Vector3.ZERO
var _lift := Vector3.ZERO
var _flutter := Vector3.ZERO
var _air := Vector3.ZERO
var _tail := Vector3.ZERO
var _tug := Vector3.ZERO
var _tips := Vector3.ZERO
var _tip_speed := Vector3.ZERO


# Viewport scope keeps save portraits, the creator and fitting rooms
# independent of the current weather outside.
static func climate(view: Viewport, zone: String, weather: String, sheltered: bool) -> void:
	var strength := .34
	if sheltered or zone in ["court", "vault", "brin", "rook", "fenn"]:
		strength = 0.
	elif weather == "Storm":
		strength = 1.
	elif weather in ["Rain", "Snow", "Ash"]:
		strength = .83
	elif zone == "vara":
		strength = .56
	view.set_meta(WIND, strength)


func _breeze() -> Vector3:
	var weather: float = _body.get_viewport().get_meta(WIND, .118)
	var point := _body.global_position
	var seconds := Time.get_ticks_msec() * .001
	# Use the same prevailing direction and wavelength as the local foliage.
	var pulse := sin(seconds * 1.5 + point.z * 1.7 + point.x)
	var eddy := sin(seconds * 3.8 + point.x * 3.)
	var force := weather * (.64 + .42 * pulse + .13 * eddy)
	return _body.global_basis.orthonormalized().transposed() * Vector3(force, 0., force * .45)


func bind(rig: Node3D, kind: String, embroidery: ShaderMaterial) -> void:
	_wearer = rig.get_parent_node_3d()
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
	var plait := _head.get_node_or_null("Tresses") as MeshInstance3D
	if plait:
		if not _braid_shader:
			_braid_shader = Shader.new()
			_braid_shader.code = BRAID
		_braid = ShaderMaterial.new()
		_braid.shader = _braid_shader
		plait.material_override = _braid
	if kind != "oren":
		_tresses(_head, kind)
	# Fin, feather and leaf fans retain the original pivot animation.
	if kind not in ["fenn", "kest", "oren"]:
		# One range for the entire garment. Measuring the piping or the
		# embroidered emblem separately would slide them across the fabric.
		var bounds := _mantle.mesh.get_aabb()
		var drop := Vector2(bounds.end.y, 1. / maxf(.001, bounds.size.y))
		for i in _mantle.mesh.get_surface_count():
			var source := _mantle.mesh.surface_get_material(i) as StandardMaterial3D
			var mat := ShaderMaterial.new()
			mat.shader = _cloth_shader
			mat.set_shader_parameter("drop", drop)
			mat.set_shader_parameter("weave", source.albedo_texture)
			mat.set_shader_parameter("finish", FINISH.TILES.get(source.resource_name, FINISH.TWILL))
			mat.set_shader_parameter("steel", float(source.resource_name == "steel"))
			_coat.append(mat)
			_mantle.set_surface_override_material(i, mat)


func _tresses(head: MeshInstance3D, kind: String) -> void:
	for i in head.mesh.get_surface_count():
		var source := head.mesh.surface_get_material(i) as StandardMaterial3D
		if source.resource_name.ends_with("locks"):
			_hair = ShaderMaterial.new()
			_hair.shader = _hair_shader
			_hair.set_shader_parameter("bound_front", kind in ["brin", "mira", "vara"])
			_hair.set_shader_parameter("fibers", source.albedo_texture)
			if kind in FINISH.HAIR_MODELS:
				_hair.set_shader_parameter("strands", FINISH.STRANDS)
				_hair.set_shader_parameter("has_strands", true)
			head.set_surface_override_material(i, _hair)
			preload("res://field_wisps.gd").new().fit(head, i, _hair)
			return


func settle(plane: Vector4, weight: float, grade: Vector4, deck: float) -> void:
	if _cape:
		_cape.set_shader_parameter("bank_plane", plane)
		_cape.set_shader_parameter("fabric_grade", grade)
		_cape.set_shader_parameter("fabric_deck", deck)
		_cape.set_shader_parameter("settled", weight)
	for surface in _coat:
		surface.set_shader_parameter("bank_plane", plane)
		surface.set_shader_parameter("fabric_grade", grade)
		surface.set_shader_parameter("fabric_deck", deck)
		surface.set_shader_parameter("settled", weight)


func advance(dt: float, movement: float, run := .5) -> void:
	var current := Vector3(
		_body.global_rotation.y, _head.global_position.y, _head.global_rotation.y
	)
	var displacement := _wearer.global_position - _position
	_position = _wearer.global_position
	displacement.y = 0.
	if not _began or dt > .24 or displacement.length_squared() > 2.25:
		_travel = Vector3.BACK
		_previous = current
		_began = true
	elif displacement.length_squared() > .000001:
		_travel = _wearer.global_basis.orthonormalized().transposed() * displacement.normalized()
	var inv := 1. / maxf(dt, .001)
	var turn := angle_difference(_previous.x, current.x) * inv
	var nod := clampf((_previous.y - current.y) * inv, -1., 1.)
	var toss := angle_difference(_previous.z, current.z) * inv
	_previous = current
	var speed := movement * (.58 + .42 * run)
	var side := _travel.x * speed
	var drag := speed * (.12 + .88 * maxf(0., _travel.z))
	var cloth := Vector3(clampf(turn * .14 - .62 * side, -1., 1.), nod, drag)
	var heading := _travel.rotated(Vector3.UP, _wearer.global_rotation.y - current.z)
	var hair := Vector3(
		clampf(toss * .12 - .74 * heading.x * speed, -1., 1.),
		nod,
		speed * (.12 + .88 * maxf(0., heading.z))
	)
	_air = _air.lerp(_breeze(), 1. - exp(-dt * 6.2))
	var gust := Vector3(_air.x, .17 * absf(_air.x), maxf(0., -_air.z) * .56)
	var breeze := gust * (1. - .49 * speed)
	# Semi-implicit steps are capped even on a render stall or scene change.
	var n := clampi(ceili(dt * 90.), 1, 9)
	var t := minf(dt / n, 1. / 90.)
	for step in n:
		_speed += ((cloth - _swing) * 94. - _speed * 12.) * t
		_swing += _speed * t
		_flutter += ((hair - _lift) * 284. - _flutter * 19.) * t
		_lift += _flutter * t
		_tug += ((_swing + breeze - _tail) * 136. - _tug * 18.) * t
		_tail += _tug * t
		_tip_speed += ((_lift + breeze - _tips) * 390. - _tip_speed * 26.) * t
		_tips += _tip_speed * t
	var pull := _swing + breeze * .68
	hem = pull.lerp(_tail, .48)
	if _hair:
		_hair.set_shader_parameter("wake", _lift + breeze * .74)
		_hair.set_shader_parameter("ends", _tips)
	if _braid:
		_braid.set_shader_parameter("follow", _tips.lerp(_tail, .29))
	if not _mantle.visible:
		return
	if not _mantle.mesh:
		_cape.set_shader_parameter("draft", pull)
		_cape.set_shader_parameter("trailing", _tail)
		return
	for i in _coat.size():
		# The active cloak slot temporarily removes the base mesh.
		if not _mantle.get_surface_override_material(i):
			_mantle.set_surface_override_material(i, _coat[i])
		_coat[i].set_shader_parameter("draft", pull)
		_coat[i].set_shader_parameter("trailing", _tail)
