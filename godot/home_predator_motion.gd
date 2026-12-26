extends RefCounted
## Local gait cycles are distance-based. The server supplies attack, knockback
## and phase timing.
var joint := {}
var mantis := false
var strike_reach := .33
var step := 0.
var breath_offset := 0.
var span := .77
var bearing := Vector3.BACK
var curvature := 0.
var pivot := 0.
var stopped := .4
var stride_weight := 0.
var pivoting := false
var departure := 0.
var limbs: Array[Limb] = []
var _feet := PackedVector4Array()
var tail: Array[TailBend] = []


class TailBend:
	var segment: MeshInstance3D
	var bones := Skeleton3D.new()

	static func weighted(source: Mesh) -> ArrayMesh:
		if source.has_meta(&"_tail_skin"):
			var cached: ArrayMesh = source.get_meta(&"_tail_skin").get_ref()
			if cached:
				return cached
		var mesh := ArrayMesh.new()
		var reach := maxf(.133, -.42 * source.get_aabb().position.z)
		for surface in source.get_surface_count():
			var data := source.surface_get_arrays(surface)
			var points: PackedVector3Array = data[Mesh.ARRAY_VERTEX]
			var joints := PackedInt32Array()
			var weights := PackedFloat32Array()
			joints.resize(points.size() * 4)
			weights.resize(points.size() * 4)
			for index in points.size():
				var hold := smoothstep(-reach, .047, points[index].z)
				joints[index * 4 + 1] = 1
				weights[index * 4] = 1. - hold
				weights[index * 4 + 1] = hold
			data[Mesh.ARRAY_BONES] = joints
			data[Mesh.ARRAY_WEIGHTS] = weights
			mesh.add_surface_from_arrays(Mesh.PRIMITIVE_TRIANGLES, data)
			mesh.surface_set_material(surface, source.surface_get_material(surface))
		source.set_meta(&"_tail_skin", weakref(mesh))
		return mesh

	func _init(part: MeshInstance3D) -> void:
		segment = part
		bones.name = "TailFlex"
		segment.add_child(bones)
		bones.add_bone("Segment")
		bones.add_bone("Root")
		bones.set_bone_parent(1, 0)
		bones.reset_bone_poses()
		segment.mesh = weighted(segment.mesh)
		segment.skin = bones.create_skin_from_rest_transforms()
		segment.skeleton = segment.get_path_to(bones)
		preload("res://field_finish.gd").bind_pose(segment, bones)

	func flex() -> void:
		bones.set_bone_pose_rotation(1, segment.quaternion.inverse())


# Build straight from the two links in the imported rest pose. The toe
# on a mantis ends at the ground, a newt has a separate flat webbed pad.
class Limb:
	var upper: Node3D
	var lower: Node3D
	var pad: Node3D
	var foot: Vector3
	var end: Vector3
	var pole: Vector3
	var offset: float
	var length: float
	var reach: float
	var yaw := 0.
	var swing_time := 0.
	var duration := .2
	var lift_height := 0.
	var stepped := false
	var launch := Vector3.ZERO
	var release := 0.
	var start_yaw := 0.
	var planted: Vector3
	var carry := Vector3.ZERO

	func _init(body: Node3D, leg: Node3D, ankle: Node3D, side: float, i: int, shell: bool) -> void:
		upper = leg
		lower = ankle
		var knee := lower.position
		var stance := body.position + upper.position + knee
		if shell:
			end = Vector3(side * .033, -.331, .211)
		else:
			pad = lower.get_node("Pad" + str(lower.name).trim_prefix("Ankle"))
			end = pad.position
		foot = stance + end
		planted = foot
		# The original knee establishes the outward bend for each leg.
		var axis := (end + knee).normalized()
		pole = knee.slide(axis).normalized()
		offset = .5 if (side > 0.) != (i % 2 == 0) else 0.
		length = knee.length()
		reach = length + end.length() - .002

	func reset_pivot() -> void:
		release = 0.
		yaw = 0.
		swing_time = 0.
		lift_height = 0.
		stepped = false
		carry = Vector3.ZERO
		planted = foot

	func begin_pivot() -> void:
		release = 0.
		carry = planted.rotated(Vector3.UP, -yaw) - foot
		if carry.length_squared() < .000001:
			carry = Vector3.ZERO

	func start_run(first: float) -> void:
		launch = planted
		start_yaw = yaw
		release = .44 if offset == first else .94

	func turn_foot(turn: float, dt: float, halt: float, can_step: bool) -> void:
		yaw -= turn
		var threshold := .14 if stepped or offset > 0. else .056
		var trailing := absf(yaw) >= threshold and yaw * turn < 0.
		var settling := halt > 0. and absf(yaw) > .0001
		if swing_time <= 0. and can_step and (trailing or settling or carry != Vector3.ZERO):
			duration = clampf(.075 * dt / maxf(absf(turn), .00001), maxf(2. * dt, .049), .2)
			swing_time = duration
			stepped = true
		if swing_time <= 0.:
			return
		var before := smoothstep(0., duration, swing_time)
		swing_time = 0. if swing_time <= dt + .00001 else swing_time - dt
		var rate := turn / maxf(dt, .001)
		var lead := maxf(minf(absf(rate) * .15, .06), absf(rate) * duration * .55)
		var target := signf(rate) * minf(.32, lead)
		var remaining := smoothstep(0., duration, swing_time) / maxf(before, .000001)
		yaw = lerpf(target, yaw, remaining)
		carry *= remaining
		lift_height = maxf(0., .067 - carry.y) * sin(PI * swing_time / duration)

	func place(frame: Transform3D, cycle: float, span: float, motion: float, bearing: Vector3, curvature: float, halt: float, turning: bool, surface: RefCounted, plane: Transform3D) -> void:
		var t := fposmod(cycle + offset, 1.)
		var air := smoothstep(.56, 1., t)
		var sweep := (.28 - t + air) * span
		var lift := sin(PI * clampf((t - .56) / .44, 0., 1.))
		var point := foot.rotated(Vector3.UP, sweep * motion * curvature)
		point += bearing * sweep * motion + Vector3.UP * lift * .093 * motion
		if release > 0.:
			var blend := 1. - smoothstep(0., .44, release)
			yaw = start_yaw * (1. - blend)
			point = launch.lerp(point, blend) + Vector3.UP * lift * .093 * motion * (1. - blend)
		if turning:
			point = (foot + carry).rotated(Vector3.UP, yaw) + Vector3.UP * lift_height
		elif halt >= .32:
			point = foot
			lift = 0.
		elif halt > 0.:
			var progress := clampf((halt - (.16 if t < .5 else 0.)) / .16, 0., 1.)
			var swing := sin(PI * progress)
			var height := .065 * motion * swing * (1. - lift)
			yaw *= 1. - smoothstep(0., 1., progress)
			point = point.lerp(foot, smoothstep(0., 1., progress)) + Vector3.UP * height
			lift = lerpf(lift, 0., progress) + swing * (1. - lift) * .7
		var pitch := (lift_height + carry.y) * -2. if turning else lift * motion * -.19
		var orientation := Quaternion(Vector3.UP, yaw) * Quaternion(Vector3.RIGHT, pitch) if pad else Quaternion.IDENTITY
		var adjustment := Vector3.ZERO
		if surface:
			var contact := Vector3(point.x, 0., point.z)
			if pad:
				contact += (orientation * Vector3(0., -.05, .10)).slide(Vector3.UP)
			var at := plane * contact
			adjustment = plane.basis.inverse() * Vector3.UP * (surface.resident_height(at) - at.y)
		var toe := point + adjustment - frame * upper.position
		# Limit horizontal reach during a lunge without raising the sole.
		var span_sq := toe.x * toe.x + toe.z * toe.z
		if span_sq + toe.y * toe.y > reach * reach:
			var shrink := sqrt(maxf(.0, reach * reach - toe.y * toe.y) / maxf(.0001, span_sq))
			toe.x *= shrink
			toe.z *= shrink
		planted = frame * upper.position + toe - adjustment
		var distance := toe.length()
		var axis := toe / distance
		var along := (length * length + distance * distance - end.length_squared()) / (2. * distance)
		var elbow := (
			axis * along + pole.slide(axis).normalized() * sqrt(maxf(0., length * length - along * along))
		)
		var hip := Quaternion(lower.position.normalized(), elbow.normalized())
		var shin := Quaternion(end.normalized(), (toe - elbow).normalized())
		upper.quaternion = frame.basis.get_rotation_quaternion().inverse() * hip
		lower.quaternion = hip.inverse() * shin
		if pad:
			pad.quaternion = shin.inverse() * orientation


func bind(body: Node3D) -> void:
	for node in body.find_children("*", "Node3D", true, false):
		joint[str(node.name)] = node
	mantis = joint.has("Fan")
	if not mantis:
		for j in 4:
			tail.append(TailBend.new(joint["Wake%d" % j]))
	_feet.resize(6)
	span = .71 if mantis else .77
	for side in ["L", "R"]:
		for i in (3 if mantis else 2):
			var key: String = side + str(i)
			limbs.append(Limb.new(
				body, joint["Leg" + key], joint["Ankle" + key], -1. if side == "L" else 1., i, mantis
			))


func reset() -> void:
	breath_offset = 0.
	step = 0.
	pivot = 0.
	curvature = 0.
	bearing = Vector3.BACK
	stopped = .4
	stride_weight = 0.
	departure = 0.
	pivoting = false
	for limb in limbs:
		limb.reset_pivot()
	for bend in tail:
		bend.flex()


func _adjusting(leg: Limb) -> bool:
	return leg.swing_time > 0. or absf(leg.yaw) > .0001


func travel(displacement: Vector3, turn: float, dt: float) -> void:
	var distance := displacement.length() + absf(turn) * .59
	var response := 1. - exp(-dt * 18.)
	pivot = lerpf(pivot, smoothstep(.4, 3., absf(turn) / maxf(dt, .001)), response)
	if distance > .00001:
		stopped = 0.
		bearing = bearing.lerp(displacement / distance, response)
		curvature = lerpf(curvature, turn / distance, response)
	else:
		stopped = minf(.4, stopped + dt)
	var stationary := displacement.length_squared() < .00000001
	if stationary and absf(turn) > .00001:
		if not pivoting:
			for limb in limbs:
				limb.begin_pivot()
		departure = 0.
		pivoting = true
	elif pivoting and (not stationary or (stopped >= .4 and not limbs.any(_adjusting))):
		pivoting = false
		if stationary:
			for limb in limbs:
				limb.reset_pivot()
		else:
			var first := 0.
			for limb in limbs:
				if limb.swing_time > 0.:
					first = limb.offset
					break
			departure = 1.
			step = (.56 - first) * TAU
			bearing = displacement / distance
			curvature = turn / distance
			for limb in limbs:
				limb.start_run(first)
	var advance := distance / span
	if pivoting:
		var active := -1.
		for limb in limbs:
			if limb.swing_time > 0. or limb.carry.y > .001:
				active = limb.offset
				break
		for limb in limbs:
			limb.turn_foot(turn, dt, stopped, active < 0. or active == limb.offset)
			if limb.swing_time > 0.:
				active = limb.offset
	elif departure > 0.:
		advance += minf(advance, maxf(0., departure - .56) * .5)
		departure = maxf(0., departure - advance) if stopped < .32 else 0.
		for limb in limbs:
			if limb.release <= 0.:
				continue
			limb.start_yaw -= turn
			limb.launch = limb.launch.rotated(Vector3.UP, -turn) - displacement
			limb.release -= advance
			if limb.release <= 0. or stopped >= .32:
				limb.reset_pivot()
	step = fposmod(step + TAU * advance, TAU)


func advance(actor: Node3D, hit: float, opening: float, flinch: float, effort: float, stagger := 0., cast_pose := Vector2.ZERO, vent := Vector2.ZERO) -> void:
	var body: Node3D = actor.body
	var rig: Node3D = actor.rig
	var motion := maxf(actor.motion, pivot)
	var phase: float = actor.phase
	var size: float = actor._rest_scale.y
	var stride := motion * sin(step)
	var breath := sin(phase * 3.2 + breath_offset)
	var pulse := .012 * breath + .016 * absf(stride)
	var base: Basis = actor.shadow.basis
	var normal := Vector3(-base.x.y, 1., -base.z.y).normalized()
	var grade := Quaternion(Vector3.UP, normal)
	rig.quaternion = grade
	if actor._melee_lunge and actor._strike_aim.is_finite():
		var offset: Vector3 = actor._strike_aim - actor.position
		var distance := Vector2(offset.x, offset.z).length()
		if mantis:
			strike_reach = clampf((distance - .06) / size - 1.06, -.16, .62)
		else:
			strike_reach = clampf((distance - .15) / size - .9, -.16, .66)
	var reach := strike_reach if actor._melee_lunge else .33 * (1. - .61 * motion)
	var shift := reach * hit - (.15 * flinch + .1 * opening) * (1. - .61 * motion)
	var brace := .025 * hit if not mantis else 0.
	var sink := (.092 if mantis else .062) * stagger
	var translation := Vector3(0., pulse - brace - sink - .076 * vent.x + .055 * vent.y, shift)
	rig.position = grade * translation * size
	body.rotation = Vector3(.045 * hit - .08 * flinch + .062 * stagger, -.084 * stride, .025 * stride - .036 * stagger)
	var base_pose := body.transform
	base_pose.origin += translation
	if stopped == 0.:
		stride_weight = 1. if departure > 0. else motion
	var surface: RefCounted = actor.ground if actor.position.x < -150. else null
	var plane := actor.transform * Transform3D(Basis(grade).scaled(Vector3.ONE * size), Vector3.ZERO)
	for limb in limbs:
		limb.place(base_pose, step / TAU, span, stride_weight, bearing, curvature, stopped, pivoting, surface, plane)
	if mantis and actor._melee_lunge:
		opening *= 1. - smoothstep(.7, .96, hit)
	var bite := hit
	opening = maxf(opening, cast_pose.x)
	hit = maxf(hit, cast_pose.y)
	joint.Mask.rotation = Vector3(
		(.27 if mantis else .12) * hit - .11 * opening - .18 * flinch + breath * .018 + .226 * stagger,
		.05 * sin(phase * 1.84) + stride * .08,
		-.055 * stride - .095 * stagger
	)
	joint.Crown.rotation.x = -.13 * opening + .19 * flinch + .05 * breath + .19 * stagger
	if mantis:
		joint.Fan.rotation = Vector3(.13 * breath + .35 * hit + .26 * stagger, .2 * stride - .16 * stagger, .07 * breath)
	else:
		joint.Mask.rotation.x += .06 * vent.x - .28 * vent.y
		joint.Crown.rotation.x -= .18 * vent.x + .09 * vent.y
		var gape := .048 + .031 * breath + .41 * vent.y + .48 * opening + .21 * bite + .07 * stagger
		if actor._melee_lunge:
			var close := smoothstep(.24, .49, actor.attack) * (1. - smoothstep(actor.LUNGE_PEAK, .80, actor.attack))
			gape = lerpf(gape, .036, close)
		joint.Chin.rotation.x = gape
		for j in tail.size():
			tail[j].segment.rotation.x = (.36 - .045 * j) * (cast_pose.x + vent.x) + .047 * j * (cast_pose.y + vent.y)
			tail[j].segment.rotation.y = (
				(.09 * sin(phase * 2.7 - j * .72) + .22 * motion * sin(step - .7 * j)) * (1. - .78 * stagger)
				+ .08 * hit + (.16 - .035 * j) * stagger
			)
			tail[j].flex()
	for side in ["L", "R"]:
		var s := -1. if side == "L" else 1.
		if mantis:
			var sense := phase * 3.9 + s * .63
			joint["Feeler" + side].rotation = Vector3(
				.127 * sin(sense) - .22 * opening + .34 * hit + .43 * stagger,
				s * (.19 * cos(sense * .67) - .28 * hit), .052 * stride
			)
			joint["Lens" + side].rotation.y = .26 * sin(phase * 2.7 + s) + .13 * s * flinch
			joint["Strike" + side].rotation = Vector3(
				-.19 * opening + .125 * hit + .17 * stagger,
				s * (.23 * opening - (.58 if actor._melee_lunge else .46) * hit + .22 * stagger),
				s * (.11 * breath + .27 * opening)
			)
			joint["Hammer" + side].rotation.x = (
				-.51 * opening + .78 * hit + .13 * stride * s + .08 * sin(phase * 3.4 + s) + (.61 + .09 * s) * stagger
			)
		else:
			var flare := vent.x + .72 * vent.y
			joint["Gill" + side].rotation = Vector3(
				0., s * (.086 * sin(phase * 4.1) + .53 * opening + .18 * effort - .26 * flinch - .56 * stagger - .64 * flare),
				-.42 * s * flare
			)

	_project(actor, size)


func _project(actor: Node3D, size: float) -> void:
	# Sample the final joints after reach limits and pad rotation, never
	# the requested stride. The inverse includes the sampled bank.
	var inverse: Transform3D = actor.shadow.global_transform.affine_inverse()
	var mat := actor.shadow.material_override as ShaderMaterial
	for i in limbs.size():
		var limb := limbs[i]
		var at := limb.lower.to_global(limb.end)
		if limb.pad:
			at = limb.pad.to_global(Vector3(0., -.05, .10))
		var p := inverse * at
		_feet[i] = Vector4(p.x, p.z, p.y + actor.PATCH_HEIGHT, size * (.081 if mantis else .135))
	var chest: Vector3 = inverse * actor.body.global_position
	var tip: Vector3 = chest if mantis else inverse * joint.Wake3.global_position
	mat.set_shader_parameter(&"chest", Vector2(chest.x, chest.z))
	mat.set_shader_parameter(&"tail", Vector2(tip.x, tip.z))
	mat.set_shader_parameter(&"feet", _feet)
	mat.set_shader_parameter(&"support", 1.)


func fall(buckle: float, trail: float, slump: Callable) -> void:
	slump.call(joint.Mask, Vector3(.23 if mantis else .13, -.22, 0.), trail)
	for side in ["L", "R"]:
		var s := -1. if side == "L" else 1.
		for i in (3 if mantis else 2):
			slump.call(joint["Leg" + side + str(i)], Vector3(0., .21 * s, .57 * s), buckle)
		if mantis:
			slump.call(joint["Feeler" + side], Vector3(.48, .19 * s, 0.), trail)
			slump.call(joint["Strike" + side], Vector3(.24, -.14 * s, .15 * s), buckle)
			slump.call(joint["Hammer" + side], Vector3(.86, 0., 0.), trail)
		else:
			slump.call(joint["Gill" + side], Vector3(0., -.49 * s, 0.), trail)
	if mantis:
		slump.call(joint.Fan, Vector3(.39, -.18, 0.), trail)
	else:
		slump.call(joint.Chin, Vector3.ZERO, buckle)
		for bend in tail:
			slump.call(bend.segment, Vector3(.075, .24, 0.), trail)
			bend.flex()
