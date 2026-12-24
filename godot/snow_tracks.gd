extends MultiMeshInstance3D

const CAPACITY := 24
const LIFETIME := 6.
var last_pose := Transform3D.IDENTITY
var _data: Array[Color] = []
var _elapsed := PackedFloat32Array()
var _next := 0
var _zone := ""


func _init() -> void:
	hide()
	cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF


func _prepare() -> void:
	var stamp := PlaneMesh.new()
	stamp.size = Vector2(.244, .408)
	var finish := ShaderMaterial.new()
	finish.shader = preload("res://snow_tracks.gdshader")
	stamp.material = finish
	var batch := MultiMesh.new()
	batch.transform_format = MultiMesh.TRANSFORM_3D
	batch.use_custom_data = true
	batch.mesh = stamp
	batch.instance_count = CAPACITY
	batch.visible_instance_count = 0
	multimesh = batch
	_elapsed.resize(CAPACITY)
	_data.resize(CAPACITY)


func _clear() -> void:
	hide()
	_next = 0
	multimesh.visible_instance_count = 0


func mark(foot: Transform3D, side: int, zone: String, footing: RefCounted) -> void:
	if zone not in ["vara", "rime"]:
		return
	var axis := foot.basis
	var at := foot.origin + axis.z * .057
	var front := at + axis.z * .16
	var rear := at - axis.z * .16
	if footing.sample(at) > .001 or footing.sample(front) > .001 or footing.sample(rear) > .001:
		return
	at.y = footing.height(at) + .009
	axis.z.y = (footing.height(front) - footing.height(rear)) / .32
	axis.x.y = (footing.height(at + axis.x * .1) - footing.height(at - axis.x * .1)) / .2
	axis.y = axis.z.cross(axis.x).normalized()
	if not multimesh:
		_prepare()
	if _zone != zone:
		_clear()
		_zone = zone
	var slot := _next
	_next = (slot + 1) % CAPACITY
	_elapsed[slot] = 0.
	last_pose = Transform3D(axis, at)
	_data[slot] = Color(1., float(side), fposmod(slot * .618, 1.), 1.)
	multimesh.set_instance_transform(slot, last_pose)
	multimesh.set_instance_custom_data(slot, _data[slot])
	multimesh.visible_instance_count = maxi(slot + 1, multimesh.visible_instance_count)
	show()


func advance(dt: float, zone: String, reduced: bool) -> void:
	if not visible:
		return
	if zone != _zone or reduced:
		_clear()
		return
	var alive := false
	for i in multimesh.visible_instance_count:
		if _elapsed[i] >= LIFETIME:
			continue
		_elapsed[i] += dt
		alive = alive or _elapsed[i] < LIFETIME
		if _elapsed[i] > 3.:
			_data[i].r = 1. - smoothstep(3., LIFETIME, _elapsed[i])
			multimesh.set_instance_custom_data(i, _data[i])
	if not alive:
		_clear()
