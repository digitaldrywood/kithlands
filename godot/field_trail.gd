extends MultiMeshInstance3D

const CAPACITY := 12
const MOTES := 14
var _age := PackedFloat32Array()
var _marks: Array[Color] = []
var _next := 0
var _zone := ""


func _init() -> void:
	hide()
	cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF


func _prepare() -> void:
	var shape := SurfaceTool.new()
	shape.begin(Mesh.PRIMITIVE_TRIANGLES)
	for i in MOTES:
		for corner in [Vector2.ZERO, Vector2.DOWN, Vector2.ONE, Vector2.ONE, Vector2.RIGHT, Vector2.ZERO]:
			shape.set_uv(corner)
			shape.set_uv2(Vector2(float(i), fposmod(i * .75487766, 1.)))
			shape.add_vertex(Vector3(corner.x - .5, corner.y - .5, 0.))
	var batch := MultiMesh.new()
	batch.transform_format = MultiMesh.TRANSFORM_3D
	batch.use_custom_data = true
	batch.mesh = shape.commit()
	batch.instance_count = CAPACITY
	batch.visible_instance_count = 0
	multimesh = batch
	var finish := ShaderMaterial.new()
	finish.shader = preload("res://field_trail.gdshader")
	material_override = finish
	_age.resize(CAPACITY)
	_marks.resize(CAPACITY)
	_age.fill(1.)
	extra_cull_margin = 2.


func mark(at: Vector3, zone: String, force: float) -> void:
	if zone not in ["fenn", "rook"]:
		return
	if not multimesh:
		_prepare()
	if _zone != zone:
		clear()
		_zone = zone
	var slot := _next
	_next = (slot + 1) % CAPACITY
	_age[slot] = 0.
	_marks[slot] = Color(0., float(zone == "fenn"), force, fposmod(slot * .618034, 1.))
	multimesh.set_instance_transform(slot, Transform3D(Basis.IDENTITY, at))
	multimesh.set_instance_custom_data(slot, _marks[slot])
	multimesh.visible_instance_count = maxi(slot + 1, multimesh.visible_instance_count)
	show()


func clear() -> void:
	hide()
	_next = 0
	if multimesh:
		multimesh.visible_instance_count = 0
		_age.fill(1.)


func advance(dt: float, zone: String, reduced: bool) -> void:
	if not visible:
		return
	if zone != _zone or reduced:
		clear()
		return
	var alive := false
	for i in multimesh.visible_instance_count:
		if _age[i] >= 1.:
			continue
		_age[i] = minf(1., _age[i] + dt / (1.16 if zone == "fenn" else .72))
		_marks[i].r = _age[i]
		multimesh.set_instance_custom_data(i, _marks[i])
		alive = alive or _age[i] < 1.
	if not alive:
		clear()
