extends "res://wild_carving.gd"

const COAL := ["292426", "3d3434", "594740", "504643"]
const GREEN := ["465627", "658038", "729342", "8caa42", "a2b848"]
const EDGE := [.08, .55, .31, .84, .5, 1., .66, .84, .51, .03]


func stump(node: MeshInstance3D) -> MultiMeshInstance3D:
	crag(-Y * .08, Vector3(1.89, .14, 1.56), COAL, 19, .63)
	crag(-Y * .06, Vector3(.66, .61, .54), COAL, 13, .72)
	for i in 11:
		var d := X.rotated(Y, TAU * i / 11. + rng.randf_range(-.13, .13))
		var elbow := d * rng.randf_range(.62, .92) + Y * rng.randf_range(.08, .23)
		var end := elbow + d.rotated(Y, rng.randf_range(-.5, .5)) * rng.randf_range(.54, 1.22)
		end.y = -.04
		beam(d * .22 + Y * .37, elbow, .23, COAL[i % 3], .132)
		beam(elbow, end, .14, COAL[(i + 1) % 3], .029)
		beam(elbow, elbow + d.rotated(Y, .81) * .57 - Y * .19, .082, "342723", .021)
		var split := d * .42 + Y * .36
		beam(split, split + d * .06 + Y * rng.randf_range(.16, .69), .105, COAL[i % 3], .023)
	for i in 69:
		var p := X.rotated(Y, i * 2.4) * rng.randf_range(.7, 2.19)
		var r := rng.randf_range(.03, .16)
		crag(p, Vector3(r, r * .67, r * .71), COAL, 4)
	node.mesh = finish()
	var vents := MultiMesh.new()
	vents.transform_format = MultiMesh.TRANSFORM_3D
	vents.use_custom_data = true
	vents.mesh = QuadMesh.new()
	vents.instance_count = 3
	for i in 3:
		var spot := Vector3(.42, .16, .13).rotated(Y, i * 2.1)
		vents.set_instance_transform(i, Transform3D(Basis.IDENTITY, spot))
		vents.set_instance_custom_data(i, Color(.29 * i, .42 * i, .92, float(i > 0)))
	var haze := ShaderMaterial.new()
	haze.shader = preload("res://caldera_smoke.gdshader")
	if node.material_override is ShaderMaterial:
		haze.set_shader_parameter("grain", node.material_override.get_shader_parameter("grain"))
	var smoke := MultiMeshInstance3D.new()
	smoke.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
	smoke.extra_cull_margin = 5.
	smoke.multimesh = vents
	smoke.material_override = haze
	node.add_child(smoke)
	return smoke


func sprout() -> ArrayMesh:
	var axis := Vector3.ZERO
	for i in 10:
		var p := Vector3(.14 * sin(i * .85), .31 * (i + 1), .09 * cos(i * .9))
		var r := .127 - i * .011
		beam(axis, p, r, "68452b", r - .011, 8)
		axis = p
		if i < 2:
			continue
		var d := X.rotated(Y, 2.4 * i)
		var fork := p + d * (.69 - .056 * i) + Y * rng.randf_range(.12, .34)
		beam(p, fork, r * .59, "705233", .028)
		for j in 3:
			var out := d.rotated(Y, (j - 1) * .92)
			var tip := fork + out * (.68 - .041 * i) + Y * rng.randf_range(.04, .39)
			beam(fork, tip, .029, "865727", .009, 5)
			_cluster(tip, .39)
			if j != 1:
				_cluster(fork.lerp(tip, .47), .29)
	_cluster(axis, .43)
	for i in 19:
		var foot := X.rotated(Y, i * 2.4) * rng.randf_range(.63, 1.71) + Y * .047
		_cluster(foot, .21)
	return finish()


func _cluster(p: Vector3, size: float) -> void:
	for j in 6:
		var a := 2.4 * j + p.x
		var length := size * rng.randf_range(.72, 1.26)
		var forward := Vector3(1., .21 + j * .24, 0).normalized().rotated(Y, a)
		var side := Z.rotated(Y, a) * length * .29
		var green: String = GREEN[rng.randi_range(0, GREEN.size() - 1)]
		var mid := p
		var width := Vector3.ZERO
		for k in EDGE.size():
			var t := float(k + 1) / EDGE.size()
			var tip := p + length * (forward * t - Y * t * t * .32)
			var edge: Vector3 = side * EDGE[k]
			var fold := Y * length * .065
			for sign_x in [-1., 1.]:
				var old: Vector3 = mid + width * sign_x + fold
				var next: Vector3 = tip + edge * sign_x + fold
				if sign_x < 0:
					quad(mid, tip, next, old, green)
				else:
					quad(old, next, tip, mid, green)
			mid = tip
			width = edge
