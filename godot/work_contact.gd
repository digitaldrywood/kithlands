extends RefCounted
## Solve only the two arm links, in rig space. Non-uniform dwarf and ogre
## scale must not skew the triangles or move the tool through the fingers.
const RIGHT := Vector3(.024, -.323, .132)
const LEFT := Vector3(-.024, -.323, .132)
var elbow := Vector2.ZERO
var rig: Node3D
var right: Node3D
var left: Node3D
var _local: Transform3D


func attach(model: Node3D) -> void:
	rig = model
	right = rig.find_child("WristR", true, false)
	left = rig.find_child("WristL", true, false)


func start() -> void:
	_local = rig.global_transform.affine_inverse()


func _aim(node: Node3D, arm: Vector3, target: Vector3, weight: float) -> void:
	var local := _local * node.global_transform
	var aim := local.basis.inverse() * (target - local.origin)
	if aim.length_squared() < .00001:
		return
	var delta := Quaternion(arm.normalized(), aim.normalized())
	node.basis *= Basis(Quaternion.IDENTITY.slerp(delta, weight))


func reach(wrist: Node3D, where: Vector3, amount: float) -> void:
	if amount <= .001:
		return
	var upper: Node3D = wrist.get_parent()
	var root := _local * upper.global_position
	var palm := RIGHT if wrist == right else LEFT
	var span := where - root
	var a := wrist.position.length()
	var b := palm.length()
	var c := clampf(span.length(), absf(a - b) + .002, a + b - .002)
	var axis := span.normalized()
	# Keep the endpoint locked while rotating the elbow around the reach axis.
	var bend := Vector3(.5 if wrist == right else -.5, -.55, -.72).slide(axis).normalized()
	var roll := elbow.x if wrist == right else -elbow.y
	if roll != 0. and axis.is_normalized():
		bend = bend.rotated(axis, roll)
	var along := (a * a - b * b + c * c) / (2. * c)
	var joint := root + axis * along + bend * sqrt(maxf(0., a * a - along * along))
	_aim(upper, wrist.position, joint, amount)
	_aim(wrist, palm, root + axis * c, amount)


func strike(tool: Node3D, tip: Vector3, target: Vector3, contact: float) -> void:
	# Rotate about the grip. The workpiece stays fixed during the whole stroke.
	_aim(tool, tip, target, contact)


func brace(tool: Node3D, at: Vector3, amount: float) -> void:
	reach(left, _local * tool.to_global(at), amount)
