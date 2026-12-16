extends "res://wild_carving.gd"

const STONE := ["485771", "586883", "394961", "677995", "4a607b"]
const SCREE := ["394254", "46546b", "596683", "414e66", "62728a"]
const SNOW := ["98b7d9", "bed7ed", "d5ecfc", "e8f7ff"]
const BRONZE := "bd9052"
const GATE := Vector3(0, 2.53, -2.58)
const GLOW := """
shader_type spatial;
render_mode blend_add, unshaded, cull_disabled, depth_draw_never, shadows_disabled;
varying float pulse;
void vertex() {
	vec3 center = MODEL_MATRIX[3].xyz;
	vec3 eye = CAMERA_POSITION_WORLD - center;
	vec3 to_eye = eye / max(length(eye), .001);
	pulse = .89 + .085 * sin(TIME * 2.6 + center.x * 3.) + .025 * sin(TIME * 7.7 + center.z);
	vec3 right = INV_VIEW_MATRIX[0].xyz;
	vec3 up = INV_VIEW_MATRIX[1].xyz;
	vec3 p = center + (VERTEX.x * right + VERTEX.y * up) * pulse + .18 * to_eye;
	POSITION = PROJECTION_MATRIX * VIEW_MATRIX * vec4(p, 1.);
}
void fragment() {
	vec2 p = UV - .5;
	float r = dot(p,p);
	float halo = exp(-18. * r) * (1. - smoothstep(.14,.25,r));
	ALBEDO = vec3(.18,.68,1.) * halo + vec3(.52, .65, .7) * exp(-114. * r);
	ALPHA = pulse * .5 * smoothstep(1., 3., length(VERTEX));
}
"""


func _init() -> void:
	super("Cloudbreak pass")


func mount(region: Node, pivot: Vector3, yaw: float, detail: MeshInstance3D) -> void:
	_landing()
	_gateway()
	_cliffs()
	var pass_stones := MeshInstance3D.new()
	pass_stones.name = "CloudbreakPass"
	pass_stones.mesh = finish()
	pass_stones.material_override = region.materials.Rock
	pass_stones.position = Vector3(pivot.x, detail.position.y, pivot.z)
	pass_stones.rotation.y = yaw
	pass_stones.visibility_range_end = 37.
	region.add_child(pass_stones)
	_lights(detail)


func _landing() -> void:
	for i in range(1, 6):
		var h := .238 * i
		slab(Vector3(0, h * .5 - .15, -.361 * i), Vector3(1.88, h + .09, .37), STONE[i % 5])
	for i in 5:
		var half := 1.78 - .05 * i
		for s in [-1., 1.]:
			slab(
				Vector3(s * half * .5, .052 + i * .293, -2.705),
				Vector3(half - .012, .286, 1.395),
				STONE[(i + int(s)) % 5]
			)
	slab(Vector3(0, 1.411, -2.713), Vector3(3.32, .094, 1.368), "9ebad7")
	var compass := Vector3(0, 1.463, -2.69)
	beam(compass - Y * .018, compass, .58, BRONZE, .58, 16)
	beam(compass, compass + Y * .006, .54, "263f62", .54, 16)
	_star(compass + Y * .014, Y, .491)
	for j in 3:
		for i in range(-1, 2):
			if j == 2 and i == 1:
				continue
			var p := Vector3(i * .709 + .12 * j, -.05 - .012 * j, .391 + .379 * j)
			slab(
				p,
				Vector3(.69, .16, .36),
				STONE[rng.randi_range(0, 4)],
				rng.randf_range(-.065, .065)
			)


func _star(center: Vector3, normal: Vector3, radius: float) -> void:
	for i in 8:
		var v := X.rotated(normal, TAU * i / 8.)
		var w := v.cross(normal) * radius * .126
		var root := center + v * radius * .235
		var tip := center + v * radius * (1. if i % 2 == 0 else .64)
		var peak := center + normal * radius * .116
		quad(peak, root - w, tip, peak, "e9c377")
		quad(peak, tip, root + w, peak, "ac7840")


func _gateway() -> void:
	for s in [-1., 1.]:
		var base := Vector3(s * 1.42, 0, GATE.z)
		for i in 6:
			slab(
				base + Y * (.15 + .414 * i),
				Vector3(.62, .409, .85),
				STONE[(i + 2) % 5],
				rng.randf_range(-.024, .024)
			)
		for h in [.17, 1.41, 2.456]:
			slab(base + Y * h, Vector3(.81, .192, 1.01), "586c8a")
			slab(base + Y * (h + .06), Vector3(.823, .024, 1.022), BRONZE)
		var face := base + Z * .428 + Y * 1.92
		slab(face, Vector3(.46, .783, .062), "293c5a")
		_star(face + Z * .041, Z, .21)
		for row in 4:
			var cap := Vector3(s * 1.154, .42 + row * .238, -.36 - row * .361)
			slab(cap - Y * cap.y * .5, Vector3(.32, cap.y, .352), STONE[row])
			slab(cap, Vector3(.37, .056, .37), SNOW[1])
	arch(GATE, 1.107, .597, .85, STONE, 15)
	for i in 30:
		var a := X.rotated(Z, PI * i / 30.)
		var b := X.rotated(Z, PI * (i + 1) / 30.)
		var front := GATE + Z * .452
		beam(front + a * 1.226, front + b * 1.226, .029, BRONZE, .029, 5)
		if i % 2 == 1:
			var jewel := front + a * 1.441
			slab(jewel, Vector3(.133, .133, .088), "83c6e0", 0, PI * i / 30. + PI * .25)
		if i in [2, 7, 8, 9, 11, 17, 18, 20, 24]:
			var root := front + a * 1.118
			beam(
				root,
				root - Y * rng.randf_range(.13, .46),
				rng.randf_range(.033, .069),
				"a8e4ff",
				.003,
				5
			)
	for i in range(2, 13):
		var top := GATE + X.rotated(Z, PI * (i + .5) / 15.) * 1.62
		crag(top, Vector3(.274, rng.randf_range(.115, .205), .465), SNOW, 7, .71)
	var key := GATE + Y * 1.428
	slab(key, Vector3(.398, .735, 1.025), "304565")
	_star(key + Z * .518, Z, .196)


func _cliffs() -> void:
	for size in [
		Vector4(-2.52, -2.92, 1.04, 3.37),
		Vector4(-3.39, -3.28, .81, 2.42),
		Vector4(-2.13, -1.97, .74, 1.93),
		Vector4(-3.01, -1.63, .98, 1.13),
		Vector4(2.34, -2.71, .91, 2.11),
		Vector4(3.19, -3.22, 1.09, 2.79),
		Vector4(2.81, -1.91, .86, 1.29),
		Vector4(2.12, -1.45, .78, .85),
		Vector4(-.18, -3.72, 1.39, 1.47),
		Vector4(.81, -4.22, .96, .86),
	]:
		var foot := Vector3(size.x, -.16, size.y)
		crag(foot, Vector3(size.z, size.w, size.z * .92), SCREE, 7, .67)
		crag(foot + Y * (size.w - .153), Vector3(size.z * .68, .22, size.z * .64), SNOW, 8, .71)
	for s in [-1., 1.]:
		for i in 29:
			var p := Vector3(s * rng.randf_range(1.57, 3.81), -.073, rng.randf_range(-1.88, .46))
			var radius := rng.randf_range(.109, .446)
			crag(p, Vector3(radius, radius * 1.04, radius * .94), SCREE, 5)
			if i % 3 == 0:
				crag(p + Y * radius * .85, Vector3(radius * .76, .106, radius * .69), SNOW, 5)
		for j in 4:
			var foot := Vector3(s * (1.67 + j * .131), .037, -.61 - j * .076)
			var crown := foot + Vector3(s * (.15 * j - .28), rng.randf_range(.56, 1.06), .13)
			beam(foot, crown, .124, "6d9fc9", .074, 5)
			beam(crown, crown + (crown - foot) * .18, .076, "c3eeff", .004, 5)


func _lights(detail: MeshInstance3D) -> void:
	var lamps := MultiMesh.new()
	lamps.transform_format = MultiMesh.TRANSFORM_3D
	var quad_mesh := QuadMesh.new()
	quad_mesh.size = Vector2.ONE * 1.28
	lamps.mesh = quad_mesh
	lamps.instance_count = 6
	for i in 6:
		var p := Vector3(1.089 if i % 2 else -1.089, .932 + (i / 2) * .476, (i / 2) * -.722)
		lamps.set_instance_transform(i, Transform3D(Basis.IDENTITY, p))
	var glow := ShaderMaterial.new()
	glow.shader = Shader.new()
	glow.shader.code = GLOW
	var light := MultiMeshInstance3D.new()
	light.name = "ChoirLights"
	light.multimesh = lamps
	light.material_override = glow
	light.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
	light.visibility_range_end = 29.
	detail.add_child(light)
