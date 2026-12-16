extends "res://wild_carving.gd"

const BLOOM := ["fff3dc", "f8ddd4", "ffe8d8", "f3d1c6"]
const LEAF := ["517436", "749542", "406237", "99ac54"]
const BREEZE := """
shader_type spatial;
render_mode cull_disabled;

void vertex() {
	float seed = COLOR.a;
	if (seed < 0.99) {
		float phase = TAU * seed;
		float t = fract(TIME * (0.145 + 0.025 * cos(phase)) + seed);
		float wave = 1.65 * TIME + 3.0 * phase;
		float flutter = 0.94 * sin(2.38 * wave) + 0.45 * sin(wave);
		float spin = phase + TIME * (0.7 + 0.46 * sin(phase));
		mat2 roll = mat2(vec2(cos(flutter), sin(flutter)), vec2(-sin(flutter), cos(flutter)));
		mat2 turn = mat2(vec2(cos(spin), sin(spin)), vec2(-sin(spin), cos(spin)));
		VERTEX.xy = roll * VERTEX.xy;
		VERTEX.xz = turn * VERTEX.xz;
		NORMAL.xy = roll * NORMAL.xy;
		NORMAL.xz = turn * NORMAL.xz;
		VERTEX *= smoothstep(0.0, 0.09, t) * (1.0 - smoothstep(0.94, 1.0, t));
		VERTEX.x += 1.52 * sin(phase * 5.0) - 0.8 * t + 0.34 * sin(wave);
		VERTEX.z += 0.54 * cos(phase * 3.0) + 1.37 * t + 0.19 * cos(wave);
		VERTEX.y += 0.052 + (1.0 - t) * (3.86 + 0.58 * sin(phase) + 0.13 * cos(wave));
	}
}
void fragment() {
	ALBEDO = COLOR.rgb;
	ROUGHNESS = 0.9;
}
"""


func _init() -> void:
	super("Hartwood windflowers")


func mount(region: Node, pivot: Vector3, yaw: float) -> void:
	for center in [
		Vector3(-1.36, 0, .41),
		Vector3(-1.69, 0, .16),
		Vector3(.99, 0, .55),
		Vector3(1.42, 0, -.07),
		Vector3(-2.63, 0, 1.84),
		Vector3(-4.75, 0, 2.01)
	]:
		_clump(center)
	for i in 86:
		var t := pow(rng.randf(), 1.62)
		var p := Vector3(
			.24 - 6.77 * t, rng.randf_range(.019, .043), 1.06 + 2.96 * t + .42 * sin(t * TAU)
		)
		p += X * rng.randf_range(-.41, .41) + Z * rng.randf_range(-.46, .46)
		_petal(p, X.rotated(Y, rng.randf_range(0., TAU)), Y, rng.randf_range(.072, .146))
	for i in 18:
		var start := _paint.size()
		_petal(Vector3.ZERO, X, Y, rng.randf_range(.092, .151))
		for j in range(start, _paint.size()):
			_paint[j].a = (i + .5) / 18.
	var flowers := MeshInstance3D.new()
	flowers.name = "HartwoodWindflowers"
	flowers.mesh = finish()
	var breeze := ShaderMaterial.new()
	breeze.shader = Shader.new()
	breeze.shader.code = BREEZE
	flowers.material_override = breeze
	flowers.custom_aabb = AABB(Vector3(-7.35, -.2, -1.1), Vector3(9.7, 5., 5.9))
	flowers.position = pivot
	flowers.rotation.y = yaw
	flowers.visibility_range_end = 34.
	region.add_child(flowers)


func _petal(p: Vector3, axis: Vector3, up: Vector3, length: float) -> void:
	var u := axis * length
	var w := up.cross(u) * .34
	var lift := up * (.14 * length)
	var mid := p + u * .61 + lift
	var tip := p + u + lift * .68
	var tint: String = BLOOM[rng.randi_range(0, BLOOM.size() - 1)]
	quad(p, mid + w, tip + w * .55, tip - lift * .44, tint)
	quad(p, tip - lift * .44, tip - w * .55, mid - w, tint)


func _clump(p: Vector3) -> void:
	for i in 13:
		var v := X.rotated(Y, 2.4 * i)
		var w := Y.cross(v) * rng.randf_range(.024, .052)
		var tip := p + v * rng.randf_range(.16, .33) + Y * rng.randf_range(.1, .29)
		var mid := p.lerp(tip, .53) + Y * .06
		quad(p, mid + w, tip, mid - w, LEAF[i % LEAF.size()])
	for i in 4:
		var lean := X.rotated(Y, 2.4 * i + p.z)
		var head := p + lean * rng.randf_range(.053, .21) + Y * rng.randf_range(.23, .47)
		beam(p, head, .012, "62853b", .007, 4)
		var up := (Y + lean * rng.randf_range(.28, .85)).normalized()
		var side := up.cross(lean)
		var size := rng.randf_range(.071, .112)
		for j in 5:
			_petal(head, (side.rotated(up, TAU * j / 5.) + up * .21).normalized(), up, size)
		crag(head, Vector3(.026, .031, .026), ["b76524", "e09432", "ffbd42"], 5)
