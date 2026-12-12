extends RefCounted
## Mesh-local support samples from the imported rigs. Project just the changing
## contacts (foot to flank, ankle to shell) instead of reading vertex buffers
## at runtime. Recheck against full meshes with field_landing_test.gd.
const TOUCH := {
	"wolf":
	{
		"ForeLPad": [Vector3(-.026, -.092, .125), Vector3(-.078, -.077, .196)],
		"ForeRPad": [Vector3(0, -.094, .04)],
		"HindLPad": [Vector3(-.095, -.085, .104), Vector3(-.106, -.069, .104)],
		"HindL": [Vector3(-.155, -.285, -.065), Vector3(-.152, -.206, -.183)],
		"Snout": [Vector3(-.359, .032, .173)],
		"PinnaL": [Vector3(-.115, .332, -.079)]
	},
	"goblin":
	{
		"BootL":
		[Vector3(.02, -.115, .217), Vector3(.091, -.115, .057), Vector3(.02, -.115, -.103)],
		"BootR":
		[Vector3(-.02, -.115, .217), Vector3(-.082, -.115, -.014), Vector3(-.02, -.115, -.103)],
		"Beast": [Vector3(-.12, .194, -.401), Vector3(.12, .194, -.401)]
	},
	"reef_mantis":
	{
		"AnkleL0": [Vector3(-.033, -.337, .206)],
		"AnkleR0": [Vector3(.033, -.337, .206)],
		"AnkleR2": [Vector3(.033, -.337, .206)],
		"Beast": [Vector3(0, -.374, -.815)],
		"HammerR": [Vector3(-.149, .16, .31), Vector3(-.149, .282, .376)]
	},
	"kiln_newt":
	{
		"PadL0": [Vector3(-.108, -.05, .108), Vector3(.052, -.047, .1)],
		"PadR0": [Vector3(.108, -.05, .108), Vector3(-.052, -.047, .1)],
		"PadL1": [Vector3(-.108, -.05, .108), Vector3(.052, -.047, .1)],
		"PadR1": [Vector3(.108, -.05, .108), Vector3(-.052, -.047, .1)],
		"Wake1": [Vector3(0, -.168, -.191)],
		"Beast": [Vector3(0, -.282, -.046)]
	},
	"tollkeeper":
	{
		"Beast": [Vector3(-.243, -.375, -.044)],
		"PincerL": [Vector3(-.222, -.254, .181), Vector3(-.341, -.064, .825)],
		"PincerR": [Vector3(.250, -.264, .149), Vector3(.494, -.137, .590)],
		"Stilt2L": [Vector3(-.613, -.518, -.501)],
		"Stilt0L": [Vector3(-.685, -.518, .391)],
		"Stilt1L": [Vector3(-.649, -.518, -.055)],
		"Stilt1R": [Vector3(.657, -.518, -.062)],
		"Stilt2R": [Vector3(.616, -.518, -.507)]
	},
	"lockjaw":
	{
		"Beast": [Vector3(0, -.34, .15)],
		"Jaw": [Vector3(.120, -.074, .77), Vector3(.229, -.061, .662)],
		"HindL":
		[Vector3(-.222, -.406, -.065), Vector3(-.406, -.415, -.061), Vector3(-.324, -.398, .140)],
		"HindR":
		[Vector3(.240, -.415, -.061), Vector3(.388, -.415, -.055), Vector3(.324, -.398, .140)],
		"Scull0": [Vector3(0, -.318, -.230)],
		"Scull1": [Vector3(0, -.222, -.212)],
		"ForeL": [Vector3(-.406, -.415, .127), Vector3(-.216, -.398, .302)],
		"ForeR": [Vector3(.323, -.414, .088), Vector3(.24, -.415, .127), Vector3(.216, -.398, .302)]
	},
	"archivist":
	{
		"Arm4": [Vector3(-.438, -.951, -.826)],
		"Arm5":
		[Vector3(.186, -.939, -.856), Vector3(.208, -.94, -.843), Vector3(.174, -.903, -.714)],
		"Beast": [Vector3(.654, -.715, -.779)]
	},
	"boss": {"Beast": [Vector3(0, -.672, -.376)], "HindwingR": [Vector3(1.092, -1.213, -.343)]},
	"bat":
	{
		"Flitter": [Vector3(-.024, 1.153, .299), Vector3(.024, 1.153, .299)],
		"WingL": [Vector3(-.428, .446, .195), Vector3(-.43, .351, .192)],
		"WingR": [Vector3(.427, .446, .195), Vector3(.43, .351, .192)]
	},
	"slime":
	{"Beast": [Vector3(.53, 0, 0), Vector3(-.53, 0, 0), Vector3(0, 0, .5), Vector3(0, 0, -.5)]}
}
var shadow: Transform3D
var landed: Basis
var normal: Vector3
var _parts := {}
var _center: Vector3


func _init(actor: Node3D) -> void:
	shadow = actor.shadow.transform
	normal = Vector3(-shadow.basis.x.y, 1., -shadow.basis.z.y).normalized()
	_center = actor.body.get_aabb().get_center()
	var sites: Dictionary = TOUCH.get(actor.kind, {})
	for key: String in sites:
		var joint := actor.rig.find_child(key, true, false) as Node3D
		if joint:
			_parts[joint] = sites[key]


func follow(actor: Node3D, progress: float, impact: float, airborne: bool) -> void:
	var inverse := actor.global_transform.affine_inverse()
	var low := INF
	for joint: Node3D in _parts:
		var pose: Transform3D = inverse * joint.global_transform
		var axis := pose.basis.transposed() * normal
		var depth := pose.origin.dot(normal)
		for point: Vector3 in _parts[joint]:
			low = minf(low, axis.dot(point) + depth)
	if is_finite(low):
		# Keep flight and hopping arcs intact until they reach the ground.
		var contact := smoothstep(.015, .13, progress)
		if low > 0. and actor.kind == "slime":
			contact = smoothstep(.21, .403, progress)
		elif low > 0. and airborne:
			contact = smoothstep(.46, .56, progress)
		actor.rig.position -= normal * (low + .003) * contact
	# Move the soft contact under the displaced chest, including a side roll
	# or sideways bank. A fading plane must retain the original grade.
	var chest: Vector3 = inverse * (actor.body.global_transform * _center)
	var mark := shadow.basis.x * chest.x + shadow.basis.z * chest.z
	actor.shadow.position = shadow.origin + mark * impact
	var width := clampf(actor._rest_scale.x, .88, 1.6)
	if actor.kind in ["boss", "archivist", "lockjaw", "tollkeeper"]:
		width *= 1.38
	if actor.kind == "slime":
		width *= 1.26
	landed = shadow.basis.scaled(Vector3.ONE * lerpf(1., width, impact))
	actor.shadow.basis = landed


# A diagonal front through the resting chest. Derive the span from the mesh
# bounds so a flattened gel and a broad wing don't disappear in one flash.
func release_plane(actor: Node3D) -> Vector4:
	var torso: Transform3D = actor.body.global_transform
	var axis: Vector3 = actor.global_basis * (normal + Vector3(.51, 0., .24))
	var box: AABB = actor.body.get_aabb()
	var extent := (torso.basis.transposed() * axis).abs().dot(box.size)
	axis /= maxf(.42, extent * 1.13)
	return Vector4(axis.x, axis.y, axis.z, .5 - axis.dot(torso * _center))
