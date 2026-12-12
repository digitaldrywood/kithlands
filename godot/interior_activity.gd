extends RefCounted
## An active room has one articulated prop and one small particle emitter.
## Motion runs with the existing follow call and sleeps outside the room.
const TINT := {
	"alden": Color("ffd28a"),
	"rook": Color("ff8321"),
	"mira": Color("ccffa1"),
	"brin": Color("65dcff"),
	"kest": Color("ffa46b"),
	"fenn": Color("69fff5"),
	"vara": Color("c598ff"),
	"oren": Color("b0ff78"),
	"sol": Color("ffbb45")
}
var origin: String
var moving: MeshInstance3D
var motes: CPUParticles3D
var pivot: Vector3
var radius := 1.0


static func mount(
	parent: Node3D, mesh: Mesh, surface: Material, at := Vector3.ZERO
) -> MeshInstance3D:
	var part := MeshInstance3D.new()
	parent.add_child(part)
	part.mesh = mesh
	part.material_override = surface
	part.position = at
	return part


static func stall(parent: Node3D, anchor: Dictionary) -> Node3D:
	# Local coordinates mirror Go's workshop layout. The fixture itself is
	# recessed outside the 6 by 5 metre floor of legal character centres.
	var bay := Node3D.new()
	parent.add_child(bay)
	if absf(anchor.x) < 2.0:
		bay.position = Vector3(anchor.x, 0, -3.127)
	else:
		var side := signf(anchor.x)
		bay.rotation.y = -side * PI / 2
		bay.position = Vector3(side * 3.562, 0, anchor.z)
	return bay


func display(
	parent: Node3D, id: String, library: Dictionary, surface: Material, shop := false
) -> void:
	origin = id
	radius = .73 if shop else 1.
	pivot = Vector3(-.714, 2.048, .084) if shop else Vector3(-2.546, 2.139, 2.934)
	moving = mount(parent, library[id + "Motion"], surface, pivot)
	moving.scale = Vector3.ONE * radius
	var dust := SphereMesh.new()
	dust.radius = .022
	dust.height = .051
	dust.radial_segments = 5
	dust.rings = 2
	var glow := StandardMaterial3D.new()
	glow.shading_mode = BaseMaterial3D.SHADING_MODE_UNSHADED
	glow.albedo_color = TINT[id]
	dust.material = glow
	motes = CPUParticles3D.new()
	motes.emitting = false
	motes.mesh = dust
	motes.amount = 14
	motes.lifetime = 1.75
	motes.direction = Vector3.UP
	motes.spread = 24.
	motes.initial_velocity_min = .17
	motes.initial_velocity_max = .42
	motes.scale_amount_min = .31
	motes.scale_amount_max = .94
	motes.gravity = Vector3(.035, .136, 0)
	motes.position = pivot
	match id:
		"sol", "rook":
			motes.gravity = Vector3(.08, .442, 0)
			motes.lifetime = 1.04
			motes.emission_shape = CPUParticles3D.EMISSION_SHAPE_SPHERE
			motes.emission_sphere_radius = .16
		"alden", "brin", "vara":
			motes.direction = Vector3.DOWN
			motes.gravity = Vector3(-.085, -.323, 0)
			motes.scale_amount_max = .54
			motes.lifetime = 1.25
		"fenn":
			motes.lifetime = 2.27
			motes.amount = 19
	parent.add_child(motes)


func follow(inside: bool) -> void:
	if not moving:
		return
	if motes.emitting != inside:
		motes.emitting = inside
		motes.visible = inside
	if not inside:
		return
	var t := Time.get_ticks_msec() * .001
	match origin:
		"alden":
			moving.rotation.z = -.76 * t
		"brin":
			# Ratchet forward in discrete catches.
			moving.rotation.z = (floor(t * 1.74) + smoothstep(.0, .28, fmod(t * 1.74, 1.))) * PI / 6
		"mira":
			moving.rotation.z = t * .524
			moving.rotation.x = .16 * sin(t * 1.3)
		"rook":
			moving.scale.y = radius * (1. + .088 * sin(t * 8.4) + .041 * sin(t * 15.2))
		"sol":
			moving.rotation.z = .39 * sin(t * 3.3) * (1. - smoothstep(.8, 3., fmod(t, 4.76)))
		"kest":
			moving.rotation.z = .19 * sin(t * 2.21)
			moving.rotation.y = .34 * cos(t * 1.48)
		"fenn":
			moving.rotation.y = t * .67
			moving.position.y = pivot.y + .072 * sin(t * 2.91)
		"oren":
			moving.rotation.y = .91 * t
			moving.rotation.x = .15 * cos(t * 2.47)
		"vara":
			moving.rotation.y = 2.7 * t + .49 * sin(t * 1.74)
