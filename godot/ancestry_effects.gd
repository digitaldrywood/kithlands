extends Node3D
## One cached local-space mesh per ability and radius. The authoritative event
## supplies its origin and lifetime. No hit tests or damage ticks run here.
enum Motion { STILL, ROTATE, SURGE, EMBER, RISE, SPIN, SURF, TREMOR, GROW, FLOAT, FLAME, SEAM }
const TINTS := {
	"rally": ["ffd370", "fff6c5"],
	"caldera": ["ef3008", "ffdb60"],
	"moonwell": ["8271fb", "bdfaff"],
	"bedrock": ["5989da", "ffcc70"],
	"gale": ["27c8a4", "a4ffdf"],
	"tide": ["28badf", "79ffff"],
	"rime": ["72a0ff", "eeffff"],
	"roots": ["64d365", "dcff78"],
	"quake": ["d48c38", "fff6a1"]
}
const SCRIPT := """
shader_type spatial;
render_mode unshaded, cull_disabled, depth_draw_never, shadows_disabled, fog_disabled;
uniform float age;
uniform vec4 shelf = vec4(0.);
uniform bool reduced;
uniform float lifetime;
uniform vec3 ink : source_color;
uniform vec3 light : source_color;
varying float opacity;

void vertex(){
	float t=age;
	float phase=UV2.y;
	int mode=int(UV2.x+0.5);
	float fade=1.0-smoothstep(max(lifetime-0.40,lifetime*0.66),lifetime,t);
	float strike=exp(-max(t-0.34,0.0)*1.7);
	float show=smoothstep(0.0,0.23,t);
	float spin=0.0;
	float a=1.0;
	vec3 p=VERTEX;
	if(mode==1){
		spin=t*0.33;
	}else if(mode==2){
		float wave=fract(t);
		p.xz*=mix(0.06,1.0,1.0-pow(1.0-wave,2.0));
		a=1.0-smoothstep(0.45,1.0,wave);
	}else if(mode==3){
		float travel=fract(t+phase);
		p.xz*=0.6+0.48*travel;
		p.y+=travel*(1.0-travel)*6.3;
		a=sin(3.14159*travel);
	}else if(mode==4){
		float travel=fract(t*0.63+phase);
		p.y+=travel*2.3;
		spin=t*0.42;
		a=sin(3.14159*travel);
	}else if(mode==5){
		spin=t*3.5;
		p.xz*=0.63+0.37*smoothstep(0.0,0.61,t);
	}else if(mode==6){
		spin=-t*1.58;
		p.y+=0.08*sin(t*5.0+phase*6.283);
	}else if(mode==7){
		p.y*=0.86+0.31*sin(6.283*(t+phase));
		p.xz*=1.0+0.028*sin(t*24.0+phase*3.6)*strike;
	}else if(mode==8){
		p.y*=smoothstep(0.0,0.38,t-phase*0.19);
	}else if(mode==9){
		p.y+=0.12*sin(t*3.7+phase*6.283);
		spin=-t*0.29;
	}else if(mode==10){
		float flutter=sin(t*10.0+phase*31.4);
		p.xz+=vec2(flutter,sin(t*8.0+phase*19.0))*p.y*p.y*0.22;
		p.y*=0.80+flutter*0.20+0.35*exp(-fract(t)*5.);
		a=0.78+0.21*flutter;
	}else if(mode==11 && !reduced){
		a=0.83+0.49*exp(-fract(t-phase*0.12)*5.);
	}
	if(reduced){
		spin=0.;
		if(mode==2 || mode==3 || mode==4) a=0.;
		else p=VERTEX;
	}
	float c=cos(spin);
	float s=sin(spin);
	p.xz=mat2(vec2(c,-s),vec2(s,c))*p.xz*(reduced ? 1. : 0.35+0.65*show);
	if(!reduced) p.y*=fade;
	vec2 world=(MODEL_MATRIX*vec4(p,1.)).xz;
	p.y+=clamp(dot(world,shelf.xy)+shelf.z,0.,shelf.w);
	VERTEX=p;
	opacity=a*fade*show*(0.66+0.34*strike);
}

void fragment(){
	ALBEDO=mix(ink,light,UV.x)*(1.0+UV.x*0.32);
	ALPHA=clamp(opacity*UV.y,0.0,1.0);
}
"""

var _shader := Shader.new()
var _cache: Dictionary = {}
var _points := PackedVector3Array()
var _color := PackedVector2Array()
var _motion := PackedVector2Array()
var _stroke := Vector2.ZERO
var _rng := RandomNumberGenerator.new()


func _ready() -> void:
	_shader.code = SCRIPT


func play(event: Dictionary, ground = null, reduced := false) -> void:
	var kind: String = event.get("kind", "")
	var radius: float = event.get("radius", 0.0)
	if not TINTS.has(kind) or radius <= 0:
		return
	var life := maxf(0.65, event.get("duration", 1.0))
	var age := clampf(event.get("age", 0.), 0., life)
	if age >= life:
		return
	var key := [kind, radius]
	if not _cache.has(key):
		_cache[key] = _build(kind, radius)
	var paint := ShaderMaterial.new()
	paint.shader = _shader
	# Enemy warnings must stay legible through friendly spell layers.
	paint.render_priority = -1
	paint.set_shader_parameter("reduced", reduced)
	paint.set_shader_parameter("ink", Color(TINTS[kind][0]))
	paint.set_shader_parameter("light", Color(TINTS[kind][1]))
	paint.set_shader_parameter("lifetime", life)
	paint.set_shader_parameter("age", age)
	var rune := MeshInstance3D.new()
	rune.mesh = _cache[key]
	rune.material_override = paint
	rune.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
	rune.position = Vector3(event.x, 0.081, event.z)
	rune.extra_cull_margin = 3.0
	if ground:
		var bank: RefCounted = ground.grade(rune.position)
		if bank:
			paint.set_shader_parameter("shelf", bank.parameters())
	add_child(rune)
	var glow := OmniLight3D.new()
	glow.light_color = Color(TINTS[kind][0])
	glow.position.y = 1.41 + (ground.height(rune.position) if ground else 0.)
	glow.omni_range = radius * 1.37
	glow.light_energy = 0. if event.get("passive", false) else (1.4 if reduced else 4.5)
	rune.add_child(glow)
	var duration := rune.create_tween()
	duration.tween_method(func(t: float): paint.set_shader_parameter("age", t), age, life, life - age)
	duration.parallel().tween_property(glow, "light_energy", 0.0, minf(life - age, 0.87))
	duration.tween_callback(rune.queue_free)


func _direction(angle: float) -> Vector3:
	return Vector3(cos(angle), 0, sin(angle))


func _mode(code: Motion, phase := 0.0) -> void:
	_stroke = Vector2(code, phase)


func _triangle(a: Vector3, b: Vector3, c: Vector3, shade: float, alpha: float) -> void:
	for p in [a, b, c]:
		_points.append(p)
		_color.append(Vector2(shade, alpha))
		_motion.append(_stroke)


func _quad(a: Vector3, b: Vector3, c: Vector3, d: Vector3, shade: float, alpha: float) -> void:
	_triangle(a, b, c, shade, alpha)
	_triangle(a, c, d, shade, alpha)


func _line(a: Vector3, b: Vector3, width: float, shade := 0.75, opacity := 0.92) -> void:
	var n := (b - a).cross(Vector3.UP).normalized() * width * 0.5
	_quad(a + n, a - n, b - n, b + n, shade, opacity)


func _ring(r: float, w: float, shade: float, alpha: float, broken := false) -> void:
	for i in 120:
		if broken and i % 10 > 6:
			continue
		var p := _direction(TAU * i / 120)
		var q := _direction(TAU * (i + 1) / 120)
		_quad(p * r, q * r, q * (r - w), p * (r - w), shade, alpha)


func _gem(p: Vector3, h: Vector3, width: float, shade := 0.8) -> void:
	var a := h.normalized()
	var b := a.cross(Vector3.FORWARD)
	if b.length_squared() < 0.01:
		b = a.cross(Vector3.LEFT)
	b = b.normalized() * width
	var c := b.cross(a)
	var verts := [p + b, p + c, p - b, p - c]
	for i in 4:
		_triangle(verts[i], verts[i - 1], p + h, shade if i % 2 else 0.12, 0.95)
		_triangle(verts[i], verts[i - 1], p - h, 0.31 if i % 2 else shade, 0.81)


func _build(kind: String, r: float) -> ArrayMesh:
	_rng.seed = kind.hash()
	_mode(Motion.STILL)
	if kind == "caldera":
		_ring(r, .043, .45, .89)
		_ring(r, .15, .13, .26)
		_mode(Motion.SURGE)
		_ring(r, .16, .39, .35)
	elif kind in ["moonwell", "rally"]:
		# Keep the feet and hazard markings clear inside the support radius.
		_ring(r, .035, .56, .57)
		_ring(r, .16, .04, .11)
		_mode(Motion.SURGE)
		_ring(r, .083, .69, .38)
	else:
		_ring(r, 0.052, 0.45, 0.98)
		_ring(r, 0.27, 0.04, 0.14)
		_mode(Motion.ROTATE)
		_ring(r - 0.17, 0.031, 0.97, 0.86, true)
		_ring(r * 0.38, 0.038, 0.53, 0.8)
		_ring(r * 0.38, r * 0.38, 0.26, 0.07)
		for i in 12:
			var d := _direction(TAU * i / 12)
			var p := d * (r - 0.17)
			var side := d.cross(Vector3.UP)
			_quad(p + d * 0.151, p + side * 0.094, p - d * 0.268, p - side * 0.094, 0.72, 1)
		_mode(Motion.SURGE)
		_ring(r, 0.1, 0.54, 0.65)
		_ring(r - 0.1, 0.41, 0.32, 0.15)
	match kind:
		"rally":
			_rally(r)
		"caldera":
			_caldera(r)
		"moonwell":
			_petals(r)
		"bedrock":
			_barrier(r)
		"gale":
			_wings(r)
		"tide":
			_surf(r)
		"rime":
			_ice(r)
		"roots":
			_roots(r)
		"quake":
			_quake(r)
	for j in (26 if kind in ["moonwell", "rally"] else 48):
		var phase := _rng.randf()
		_mode(Motion.EMBER if kind in ["quake", "caldera"] else Motion.RISE, phase)
		var p := _direction(j * 2.4) * _rng.randf_range(0.16 * r, 0.96 * r)
		var w := _rng.randf_range(0.024, 0.063)
		_gem(p, Vector3.UP * w * 2.2, w, 1)
	var data := []
	data.resize(Mesh.ARRAY_MAX)
	data[Mesh.ARRAY_VERTEX] = _points
	data[Mesh.ARRAY_TEX_UV] = _color
	data[Mesh.ARRAY_TEX_UV2] = _motion
	var model := ArrayMesh.new()
	model.add_surface_from_arrays(Mesh.PRIMITIVE_TRIANGLES, data)
	_points.clear()
	_color.clear()
	_motion.clear()
	return model


# Fade from a bright thread to a transparent edge using vertex opacity.
# All strips share the spell mesh, including the soft glow either side.
func _silk(a: Vector3, b: Vector3, c: Vector3, d: Vector3, alpha: float) -> void:
	for p in [a, b, c, a, c, d]:
		_points.append(p)
		_motion.append(_stroke)
	_color.append_array(PackedVector2Array([
		Vector2(.87, alpha), Vector2(.87, alpha), Vector2.ZERO,
		Vector2(.87, alpha), Vector2.ZERO, Vector2.ZERO
	]))


func _rally(r: float) -> void:
	_mode(Motion.ROTATE)
	for side in [-1., 1.]:
		var prev := Vector3.ZERO
		var normal := Vector3.ZERO
		for i in 121:
			var t := TAU * i / 120.
			var d := _direction(t)
			var at: Vector3 = d * r * (.71 + .053 * side * sin(t * 6.))
			at.y = .1 + .065 * side * cos(t * 6.)
			if i:
				for signum in [-1., 1.]:
					var w: float = signum * .092
					_silk(prev, at, at + d * w, prev + normal * w, .79)
			prev = at
			normal = d
	for j in 12:
		var knot := _direction(j * TAU / 12.) * r * .71 + Vector3.UP * .12
		_gem(knot, Vector3.UP * .15, .084, 1.)


func _fissure(a: Vector3, b: Vector3, width: float) -> void:
	_mode(Motion.SEAM, a.length() / 3.)
	_line(a, b, width * 5., .01, .22)
	_line(a, b, width * 2.3, .14, .75)
	_line(a, b, width, .95, 1.)


func _flame(p: Vector3, side: Vector3, height: float) -> void:
	_mode(Motion.FLAME, _rng.randf())
	var brim := side * height * .22
	var neck := p + Vector3.UP * height * .43 + brim * .35
	var tip := p + Vector3.UP * height - brim * .4
	_quad(p - brim, p + brim, neck + brim * .65, neck - brim * .65, .25, .78)
	_triangle(neck - brim * .65, neck + brim * .65, tip, .04, .58)
	_triangle(p - brim * .6, p + brim * .6, neck, .98, 1.)


func _caldera(r: float) -> void:
	for j in 14:
		var d := _direction((j + _rng.randf_range(-.22, .22)) * TAU / 14.)
		var side := d.cross(Vector3.UP)
		var p := d * r * _rng.randf_range(.14, .33)
		for step in 5:
			var next := d * r * (.37 + .14 * step) + side * _rng.randf_range(-.22, .22)
			_fissure(p, next, .053 - .006 * step)
			if step == 2 or step == 4:
				var spur := p + side * _rng.randf_range(.22, .4) + d * .12
				_fissure(p, spur, .024)
				var height := _rng.randf_range(.26, .86)
				_flame(p, side, height)
				_flame(p, d, height * .78)
			p = next


func _petals(r: float) -> void:
	# Cupped water lilies with a fine vein, curved rim and dew at the tip.
	for i in 9:
		_mode(Motion.FLOAT, i / 9.)
		var d := _direction(TAU * i / 9.)
		var side := d.cross(Vector3.UP)
		var base := d * r * .29 + Vector3.UP * .14
		for signum in [-1., 1.]:
			var spine := base
			var rim := base
			for j in range(1, 13):
				var t := j / 12.
				var curve := sin(PI * t)
				var mid := d * r * (.29 + .5 * t) + side * (.21 * curve)
				mid.y = .14 + .64 * t * t * t
				var edge: Vector3 = mid + (side * (.54 * signum) + Vector3.UP * .17) * curve
				_silk(spine, mid, edge, rim, .29)
				_silk(rim, edge, mid.lerp(edge, .73), spine.lerp(rim, .73), .67)
				_silk(rim, edge, mid.lerp(edge, 1.23), spine.lerp(rim, 1.23), .41)
				spine = mid
				rim = edge
			if signum > 0.:
				_gem(spine, Vector3.UP * .096, .056, 1.)


func _barrier(r: float) -> void:
	_mode(Motion.GROW)
	for i in 8:
		var d := _direction(TAU * i / 8)
		var side := d.cross(Vector3.UP)
		var crest := d * r * 0.7 + Vector3.UP * 0.94
		var corners := [
			crest + Vector3.UP * 0.89,
			crest + side * 0.61 + Vector3.UP * 0.45,
			crest + side * 0.53 - Vector3.UP * 0.37,
			crest - Vector3.UP * 0.91,
			crest - side * 0.53 - Vector3.UP * 0.37,
			crest - side * 0.61 + Vector3.UP * 0.45
		]
		for k in 6:
			var a: Vector3 = corners[k]
			var b: Vector3 = corners[k - 1]
			_triangle(crest + d * 0.21, a, b, 0, 0.26 if k % 2 else 0.45)
			_quad(a, b, b.lerp(crest, 0.081), a.lerp(crest, 0.081), 0.84, 0.93)
		_gem(crest + d * 0.24, Vector3.UP * 0.34, 0.14, 1)


func _wings(r: float) -> void:
	_mode(Motion.SPIN)
	for j in 3:
		var base := TAU * j / 3
		for k in 10:
			var t := k / 10.0
			var d := _direction(base + t * 1.27)
			var root := d * r * (0.22 + t * 0.28) + Vector3.UP * 0.46
			var tip := (
				_direction(base + t * 1.8 + 0.42) * r * (0.61 + t * 0.42)
				+ Vector3.UP * (0.68 + t * 1.14)
			)
			var middle := root.lerp(tip, 0.46) + Vector3.UP * 0.32
			var edge: Vector3 = d.cross(Vector3.UP) * 0.23
			_quad(root, middle + edge, tip, middle, 0.02, 0.57)
			_quad(root, middle - edge, tip, middle, 0.77, 0.69)
			_line(root, middle, 0.04)
			_line(middle, tip, 0.04)


func _surf(r: float) -> void:
	for j in 4:
		_mode(Motion.SURF, j / 4.0)
		var prev := Vector3.ZERO
		var low := Vector3.ZERO
		for k in 27:
			var t := k / 26.0
			var a := TAU * j / 4 + t * 1.56
			var d := _direction(a)
			var foot := d * r * (0.91 - 0.44 * t)
			var high := d * r * (0.91 - 0.51 * t) + Vector3.UP * (0.12 + 1.27 * sin(PI * t))
			if k > 0:
				_quad(low, prev, high, foot, 0.06, 0.39)
				_line(prev, high, 0.108, 0.98)
				_line(prev * 0.83, high * 0.83, 0.044, 0.66)
			if k % 3 == 0:
				_gem(high + Vector3.UP * 0.23, Vector3.UP * 0.076, 0.074, 0.95)
			prev = high
			low = foot


func _ice(r: float) -> void:
	for j in 6:
		_mode(Motion.GROW, j / 6.0)
		var d := _direction(TAU * j / 6)
		var side := d.cross(Vector3.UP)
		_line(d * 0.35, d * r, 0.071)
		for limb in [-1, 1]:
			for k in 2:
				var base := d * r * (0.32 + k * 0.249)
				var edge: Vector3 = d * 0.46 + side * 0.47 * limb
				_line(base, base + edge, 0.067)
			var shard: Vector3 = d * r * 0.704 + side * limb * 0.23 + Vector3.UP * 0.531
			_gem(shard, side * limb * 0.26 + Vector3.UP * 0.57, 0.148, 0.66)
		_gem(d * r * 0.72 + Vector3.UP * 0.87, d * 0.32 + Vector3.UP * 0.99, 0.236, 1)


func _roots(r: float) -> void:
	for i in 9:
		_mode(Motion.GROW, i / 9.0)
		var a := TAU * i / 9
		var last := _direction(a) * 0.61
		for k in 18:
			var t := (k + 1) / 18.0
			var d := _direction(a + 0.27 * sin(t * 6.0))
			var side := d.cross(Vector3.UP)
			var p := (
				d * r * (0.11 + 0.74 * t)
				+ Vector3.UP * (0.21 + 0.16 * cos(t * 11.0) + t * t * 0.84)
			)
			_line(last, p, 0.219 - 0.114 * t, 0.06)
			_line(last + Vector3.UP * 0.018, p + Vector3.UP * 0.018, 0.046, 0.91)
			if k % 4 == 1:
				var tip := p + side * 0.46 * (-1 if k % 8 == 1 else 1) + Vector3.UP * 0.447
				var mid := p.lerp(tip, 0.55)
				_quad(p, mid - d * 0.17, tip, mid + d * 0.17, 0.53, 0.93)
			last = p


func _quake(r: float) -> void:
	_mode(Motion.STILL)
	for i in 11:
		var a := TAU * i / 11
		var prev := _direction(a) * 0.47
		for k in 7:
			var d := _direction(a + _rng.randf_range(-0.188, 0.188))
			var p := d * r * (k + 2) / 8.0
			_line(prev, p, 0.24, 0.13, 0.44)
			_line(prev, p, 0.069, 1.0, 1.0)
			if k == 4:
				_mode(Motion.TREMOR, i / 11.0)
				_gem(p + Vector3.UP * 0.43, d * 0.32 + Vector3.UP * 0.26, 0.23, 0.27)
				_mode(Motion.STILL)
			prev = p
