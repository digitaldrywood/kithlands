extends Node3D

const MASONRY := """
shader_type spatial;
render_mode cull_disabled;
#include "res://sightline.gdshaderinc"
uniform bool portcullis;
uniform float lift;
varying vec3 world;
varying vec3 p;
void vertex(){
	p = VERTEX;
	world = (MODEL_MATRIX * vec4(VERTEX, 1.)).xyz;
}
void fragment(){
	if (cuts_view(world, CAMERA_POSITION_WORLD, FRAGCOORD.xy, PROJECTION_MATRIX)) discard;
	if (portcullis && length(vec2(p.x,max(0.,p.y+lift-1.87)))>1.31) discard;
	float fleck = sin(dot(p,vec3(88.,141.,151.))) * sin(dot(p,vec3(-112.,115.,57.)));
	float stratum = sin(33.*p.y + sin(3.*p.x + 1.3*p.z) + .18*fleck);
	float stain = .8 + .08 * stratum + .067 * fleck;
	vec3 paint = COLOR.rgb;
	bool glaze = paint.b > paint.r * 1.45;
	if(dot(NORMAL,VIEW)<0.) NORMAL=-NORMAL;
	ALBEDO = paint * stain;
	ROUGHNESS = glaze ? .31 : .84;
	SPECULAR = glaze ? .49 : .21;
	if (portcullis) {
		float tarnish = smoothstep(.61, .91, .42*sin(7.*p.x+3.*p.y)+.31*stratum+.24*fleck);
		ALBEDO = mix(paint * (.92+.16*fleck), vec3(.035,.20,.155), tarnish);
		METALLIC = .48 - .29*tarnish;
		ROUGHNESS = .37 + .33*tarnish;
	}
}
"""

const CURRENT := """
shader_type spatial;
render_mode cull_disabled;
#include "res://sightline.gdshaderinc"
uniform float flow;
varying vec3 world;
varying vec3 p;
varying float sheet;
void vertex(){
	p = VERTEX;
	sheet = step(.5,COLOR.r);
	if (sheet > .5){
		VERTEX.y = mix(.205, p.y, flow);
		VERTEX.x *= .36 + .64 * flow;
		VERTEX.z += .014 * sin(p.x*23. + TIME*6.);
	} else {
		VERTEX.y += .009 * sin(TIME*2.2 + p.x*8. + p.z*13.);
	}
	world = (MODEL_MATRIX * vec4(VERTEX,1.)).xyz;
}
void fragment(){
	if (cuts_view(world,CAMERA_POSITION_WORLD,FRAGCOORD.xy,PROJECTION_MATRIX)) discard;
	float t = TIME;
	float chop = sin(17.*p.x + 3.*t + sin(p.z*6.)) * cos(19.*p.z - 3.7*t);
	float wake = p.z - .62 + .027 * chop;
	float foam = flow * exp(-13.*abs(wake)) * (1. - smoothstep(.81,1.,abs(p.x)));
	vec3 col = mix(vec3(.009,.126,.151),vec3(.025,.43,.40),.56 + .17*chop);
	if(sheet > .5) {
		if(flow<.035) discard;
		float v = p.z - p.y;
		float ripple = 1.7*sin(11.*p.x + 7.*v - 11.*t) + .68*sin(21.*v-32.*t+5.*p.x);
		float run = sin(p.x*49.+ripple+.6*chop) + .65*cos(33.*p.x-2.1*ripple+8.*v);
		float streak = smoothstep(.57,1.64,run)*(.59+.41*cos(15.*v-24.*t));
		foam += .22 * smoothstep(.12,.6,p.z) * (1.+chop);
		foam += .52*streak + .64*smoothstep(.83,.92,abs(p.x));
		col *= .25+.85*smoothstep(-.58,.36,p.z);
	} else {
		foam += flow * .35 * pow(max(0.,cos(57.*wake-8.*t)),6.) * smoothstep(.55,.85,p.z);
		NORMAL = normalize(mat3(VIEW_MATRIX)*vec3(.074*chop,1.,.061*sin(17.*wake-4.*t)));
	}
	if(dot(NORMAL,VIEW)<0.) NORMAL=-NORMAL;
	ALBEDO = mix(col, vec3(.66,.96,.96),min(1.,foam));
	ROUGHNESS = .24;
	SPECULAR = .42;
	EMISSION = vec3(.035,.17,.18)*foam;
}
"""

var _door := MeshInstance3D.new()
var _metal := ShaderMaterial.new()
var _water := ShaderMaterial.new()
var _motion: Tween
var _opened := false
var _fraction := 0.


func setup() -> void:
	var shell := Stonework.new("Sunwash")
	shell.arcade()
	shell.basin()
	var stone := ShaderMaterial.new()
	stone.shader = Shader.new()
	stone.shader.code = MASONRY
	_attach(MeshInstance3D.new(), shell.finish(), stone, "Spillway")
	var rack := Stonework.new("Bronze")
	rack.grate()
	_metal.shader = stone.shader
	_metal.set_shader_parameter("portcullis", true)
	_attach(_door, rack.finish(), _metal, "Portcullis")
	var river := Stonework.new("Channel")
	river.runoff()
	_water.shader = Shader.new()
	_water.shader.code = CURRENT
	var pool := MeshInstance3D.new()
	pool.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
	_attach(pool, river.finish(), _water, "SunwashRunoff")


func _attach(part: MeshInstance3D, mesh: ArrayMesh, surface: ShaderMaterial, label: String) -> void:
	part.name = label
	part.mesh = mesh
	part.material_override = surface
	part.visibility_range_end = 36.
	add_child(part)


func set_open(value: bool, instant: bool) -> void:
	if value == _opened and not instant:
		return
	_opened = value
	if _motion:
		_motion.kill()
	var target := float(value)
	if instant:
		_raise(target)
		return
	_motion = create_tween().set_trans(Tween.TRANS_SINE).set_ease(Tween.EASE_IN_OUT)
	_motion.tween_method(_raise, _fraction, target, 1.63 * absf(target - _fraction))


func _raise(amount: float) -> void:
	_fraction = amount
	_door.position.y = amount * 1.54
	_metal.set_shader_parameter("lift", _door.position.y)
	_water.set_shader_parameter("flow", smoothstep(.03, .68, amount))


class Stonework:
	extends "res://wild_carving.gd"
	const SAND := ["ce965e", "efc48a", "dca66d", "f3d49b", "d9ae7b"]
	const TILE := ["10556a", "119995", "203561", "4bbfbd", "087580"]
	const BRASS := "dba358"
	const NAVY := "172644"
	const CENTER := Vector3(0, 1.87, -.25)

	func arcade() -> void:
		slab(Vector3(0, .942, -.797), Vector3(2.31, 1.892, .22), "101c29")
		beam(Vector3(0, 1.87, -.928), Vector3(0, 1.87, -.69), 1.155, "101c29", 1.155, 32)
		slab(Vector3(0, .261, -.24), Vector3(2.28, .522, 1.02), "4f4535")
		for side in [-1., 1.]:
			var foot := Vector3(1.5 * side, 0, -.245)
			for i in 6:
				slab(foot + Y * (.153 + i * .308), Vector3(.785, .302, 1.31), SAND[(i + 2) % 5])
			for h in [.132, 1.79]:
				slab(foot + Y * h, Vector3(1.036, .247, 1.46), "e8be89")
				slab(foot + Y * (h + .021), Vector3(1.053, .074, 1.48), NAVY)
				slab(foot + Y * (h + .068), Vector3(1.061, .019, 1.488), BRASS)
			var panel := foot + Z * .669
			slab(panel + Y * .968, Vector3(.455, 1.39, .056), NAVY)
			for i in 8:
				var at := panel + Y * (.378 + .167 * i) + Z * .036
				slab(at, Vector3(.36, .158, .042), TILE[i % 5])
				slab(at + Z * .025, Vector3(.089, .089, .026), BRASS, 0, PI * .25)
			for s in [-1., 1.]:
				var pillar: Vector3 = panel + X * (s * .295)
				beam(pillar + Y * .25, pillar + Y * 1.67, .076, "f6d8a2", .062, 8)
			slab(Vector3(side * 1.071, 1.19, .156), Vector3(.124, 1.49, .302), "704427")
		arch(CENTER, 1.106, .585, 1.32, SAND, 21)
		var rim := CENTER + Z * .67
		for i in 36:
			var a := X.rotated(Z, PI * i / 36.)
			var b := X.rotated(Z, PI * (i + 1) / 36.)
			quad(rim + a * 1.237, rim + b * 1.237, rim + b * 1.507, rim + a * 1.507, TILE[i % 5])
			for r in [1.219, 1.523]:
				beam(rim + a * r, rim + b * r, .024, BRASS, .024, 5)
			if i % 2 == 1:
				var badge := rim + a * 1.368 + Z * .026
				slab(badge, Vector3(.104, .104, .047), "f2d284", 0, PI * i / 36. + PI * .25)
		var key := rim + Y * 1.376
		slab(key - Z * .277, Vector3(.419, .68, .702), "e3b471")
		beam(key + Z * .05, key + Z * .119, .244, NAVY, .244, 12)
		for i in 12:
			var ray := X.rotated(Z, TAU * i / 12.)
			beam(key + Z * .131 + ray * .084, key + Z * .131 + ray * .213, .028, BRASS, .004, 4)
		beam(key + Z * .11, key + Z * .159, .09, "fdd993", .073, 12)

	func basin() -> void:
		for side in [-1., 1.]:
			slab(Vector3(side * 1.28, .15, .663), Vector3(.274, .322, .837), "deb47c")
			slab(Vector3(side * 1.28, .292, .663), Vector3(.304, .085, .855), "ffe0aa")
		for i in range(-4, 5):
			var p := Vector3(.31 * i, .134, 1.06)
			slab(p, Vector3(.305, .306, .258), SAND[(i + 4) % 5])
			slab(p + Z * .132, Vector3(.301, .11, .02), TILE[(i + 4) % 5])
			slab(p + Y * .154, Vector3(.309, .062, .272), "f4d298")

	func grate() -> void:
		for i in range(-4, 5):
			var x := i * .227
			slab(Vector3(x, 1.727, .134), Vector3(.081, 2.27, .103), "ad6937")
			slab(Vector3(x - .021, 1.727, .189), Vector3(.014, 2.27, .014), "efbd73")
			beam(Vector3(x, .724, .134), Vector3(x, .472, .134), .082, "915631", .015, 4)
		for y in [.758, 1.42, 2.02, 2.604]:
			slab(Vector3(0, y, .201), Vector3(2.166, .11, .074), "94542e")
			slab(Vector3(0, y + .041, .243), Vector3(2.161, .017, .022), BRASS)
			for i in range(-4, 5):
				beam(
					Vector3(i * .227, y, .235), Vector3(i * .227, y, .276), .039, "eabe79", .022, 6
				)
		var hub := Vector3(0, 1.42, .27)
		beam(hub, hub + Z * .063, .24, BRASS, .224, 8)
		beam(hub + Z * .065, hub + Z * .091, .182, NAVY, .175, 8)
		slab(hub + Z * .113, Vector3(.153, .153, .043), "74ebe3", 0, PI * .25)

	func runoff() -> void:
		quad(
			Vector3(-1.19, .214, .211),
			Vector3(1.19, .214, .211),
			Vector3(1.19, .214, 1.026),
			Vector3(-1.19, .214, 1.026),
			"102031"
		)
		for i in 9:
			var a := float(i) / 9.
			var b := float(i + 1) / 9.
			var start := Vector3(
				0, .681 - .488 * pow(maxf(0., (a - .59) / .41), 2.), -.694 + 1.343 * a
			)
			var end := Vector3(
				0, .681 - .488 * pow(maxf(0., (b - .59) / .41), 2.), -.694 + 1.343 * b
			)
			quad(start - X * .919, start + X * .919, end + X * .919, end - X * .919, "ffffff")
