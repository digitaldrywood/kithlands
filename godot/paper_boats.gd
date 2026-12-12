extends Node3D
## The memorial flotilla drifts in the eddy below Kingfisher Bridge.
var boats: Array[MeshInstance3D] = []
var clock := 0.
var pattern: ArrayMesh


static func _fold(st: SurfaceTool, tint: Color, a: Vector3, b: Vector3, c: Vector3) -> void:
	st.set_color(tint)
	st.add_vertex(a)
	st.add_vertex(b)
	st.add_vertex(c)


static func _paper() -> ArrayMesh:
	var paper := StandardMaterial3D.new()
	paper.cull_mode = BaseMaterial3D.CULL_DISABLED
	paper.vertex_color_use_as_albedo = true
	paper.roughness = .84
	paper.emission_enabled = true
	paper.emission = Color("583711")
	paper.emission_energy_multiplier = .34
	var st := SurfaceTool.new()
	st.begin(Mesh.PRIMITIVE_TRIANGLES)
	st.set_material(paper)
	var keel := Vector3(0, -.03, 0)
	var ridge := Vector3(0, .22, 0)
	for side in [-1., 1.]:
		var lip := Vector3(.145 * side, .103, 0)
		var crease := Vector3(.076 * side, .056, 0)
		for tip in [-1., 1.]:
			var end := Vector3(0, .177, .387 * tip)
			var seam := Vector3(.061 * side, -.018, .187 * tip)
			var edge := lip.lerp(end, .48)
			_fold(st, Color("e2b983"), keel, lip, seam)
			_fold(st, Color("fcdda2"), seam, edge, lip)
			_fold(st, Color("bc754d"), seam, end, edge)
			_fold(st, Color("9f6538"), lip, crease, end)
			_fold(st, Color("efb54d"), lip, lip.lerp(keel, .14), end)
			_fold(st, Color("ffecb2"), ridge, crease, Vector3(0, .06, .18 * tip))
			_fold(st, Color("ffc66a"), ridge, ridge.lerp(crease, .44), Vector3(0, .16, .066 * tip))
	st.generate_normals()
	return st.commit()


func _launch() -> void:
	if not pattern:
		pattern = _paper()
	var skiff := MeshInstance3D.new()
	skiff.mesh = pattern
	skiff.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
	skiff.scale *= .82 + .09 * (boats.size() % 3)
	add_child(skiff)
	boats.append(skiff)


func drift(count: int, center: Vector3, dt: float) -> void:
	visible = count > 0 and absf(center.x) < 24 and absf(center.z) < 31
	if not visible:
		return
	while boats.size() < count:
		_launch()
	clock += dt
	for i in boats.size():
		var skiff := boats[i]
		skiff.visible = i < count
		var phase := i * TAU / count + .089 * clock
		var x := .83 * cos(phase) + .073 * sin(phase * 3. + clock)
		var z := 5.12 + 3.31 * sin(phase)
		var bob := .014 * sin(clock * 3.3 + phase * 4.)
		skiff.position = Vector3(x, -.282 + bob, z)
		var yaw := atan2(-.83 * sin(phase), 3.31 * cos(phase)) + .11 * sin(clock + i)
		skiff.rotation = Vector3(.06 * sin(clock * 2. + i), yaw, .08 * sin(clock * 3. + phase))
