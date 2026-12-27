extends RefCounted
## Support points on the outside of the roll, in bone or garment local space.
## These are measured in the mesh, not keyed to animation time. Project the
## landmarks instead of reading back vertex arrays on every frame.
## Recheck any resculpt with STUDIO_OUTFITS=1 and field_knockdown_test.gd.

# The toe, outsole edge and welt touch in sequence. Both feet face forward.
const BOOT := [
	Vector3(0., -.108, .192), Vector3(.028, -.108, .181), Vector3(.052, -.108, .150),
	Vector3(.052, -.081, .183), Vector3(.071, -.075, .158),
]
const FITTED := [
	Vector3(0., -.112, .209), Vector3(.037, -.112, .190),
	Vector3(.064, -.112, .137), Vector3(.074, -.112, .064),
	Vector3(.0758, -.051, .1721),
]
const NARROW := [
	Vector3(0., -.108, .172), Vector3(.024, -.108, .163), Vector3(.044, -.108, .136),
	Vector3(.045, -.081, .176), Vector3(.061, -.075, .154),
]
const TOES := {
	"hero": [
		Vector3(0., -.108, .185), Vector3(.028, -.108, .174), Vector3(.052, -.108, .144),
		Vector3(.054, -.081, .193), Vector3(.070, -.081, .167),
	],
	"rook": [
		Vector3(0., -.108, .191), Vector3(.028, -.108, .1804), Vector3(.052, -.108, .150),
		Vector3(.054, -.081, .199), Vector3(.070, -.081, .173),
	],
	"mira": NARROW, "vara": NARROW,
	"kest": [
		Vector3(-.087, -.106, .135), Vector3(0., -.106, .158), Vector3(.087, -.106, .135),
		Vector3(.0004, -.108, .1522), Vector3(.096, -.087, .124),
	],
	"oren": [
		Vector3(0., -.10, .202), Vector3(.06, -.095, .182), Vector3(.062, -.108, .098),
		Vector3(.097, -.097, .111), Vector3(.088, -.108, .036),
	],
}
# Palm, knuckles and, on nonhuman arms, the projecting wrist spur.
const HAND := [Vector3(.074, -.317, .147), Vector3(.065, -.333, .176), Vector3(.060, -.347, .177)]
const PALMS := {
	"brin": [Vector3(.057, -.345, .188), Vector3(.070, -.333, .146), Vector3(.075, -.317, .147)],
	"mira": [Vector3(.048, -.351, .177), Vector3(.061, -.331, .170), Vector3(.068, -.318, .144)],
	"vara": [Vector3(.041, -.359, .179), Vector3(.061, -.331, .170), Vector3(.069, -.318, .145)],
	"rook": [Vector3(.042, -.365, .187), Vector3(.056, -.345, .186), Vector3(.074, -.317, .147)],
	"sol": [Vector3(.051, -.358, .189), Vector3(.067, -.333, .179), Vector3(.076, -.317, .147)],
	"oren": [Vector3(.053, -.363, .196), Vector3(.071, -.335, .185), Vector3(.201, .061, -.033)],
	"kest": [Vector3(.201, .061, -.033), Vector3(.05764, -.34426, .17239), Vector3(.06231, -.33181, .17184)],
}
# The cloth cuff hangs below the elbow. Harder armor bears the load
# farther up the arm, where the pauldron or segmented plates project.
const SLEEVES := {
	"Cloth": [Vector3(.153, -.024, -.018), Vector3(.189, -.300, -.020)],
	"Leather": [Vector3(.162, -.092, -.036), Vector3(.167, -.092, 0.)],
	"Plate": [Vector3(.194, -.014, 0.), Vector3(.202, -.094, 0.), Vector3(.200, -.168, 0.)],
}
const HEMS := {
	"Plate": [Vector3(.28175, .69497, -.04651), Vector3(.289, .694, 0.)],
	"Cloth": [Vector3(.346, .171, .076), Vector3(.366, .202, -.019)],
	"Mail": [Vector3(.244, .626, -.088), Vector3(.259, .626, -.045)],
	"Leather": [Vector3(.285, .695, -.040), Vector3(.295, .672, .004)],
	"Highland": [Vector3(.432, .314, 0.)],
	"Falconer": [Vector3(.303, .626, -.125)],
	"Icewing": [Vector3(.305, .640, -.109)],
	"Reedwing": [Vector3(.371, .344, -.080)],
}


var _vertical: Vector3
var _gradient: Vector3
var _level: float
var _rise: float
var _base: float


func prepare(actor: Node3D, normal: Vector3) -> void:
	var grade: Vector4 = actor._footprint_grade
	var rig_space: Basis = actor.rig.basis.transposed()
	_rise = 0.
	if grade.w > 0.:
		var slope := Vector3(grade.x, 0., grade.y)
		_level = slope.dot(actor.position) + grade.z
		if minf(absf(_level), absf(grade.w - _level)) < slope.length() * 3.:
			_rise = grade.w
			_base = clampf(_level, 0., _rise)
			_gradient = rig_space * (actor.basis.transposed() * slope)
			_vertical = rig_space * Vector3.UP
			return
	_vertical = rig_space * normal / normal.y


func support(joint: Transform3D, marks: Array) -> float:
	var low := INF
	for mark in marks:
		var point: Vector3 = joint * mark
		var gap := _vertical.dot(point)
		if _rise > 0.:
			gap += _base - clampf(_level + _gradient.dot(point), 0., _rise)
		low = minf(low, gap)
	return low


# High-rank pauldrons have projecting lames and crests. Retain the
# outermost point per grid cell on each generated shoulder or glove.
# The shared mesh owns this cache for exactly its library lifetime.
static func _marks(mesh: Mesh, threshold: float) -> Array:
	if mesh.has_meta(&"contact_points"):
		return mesh.get_meta(&"contact_points")
	var envelope := {}
	for i in mesh.get_surface_count():
		var arrays := mesh.surface_get_arrays(i)
		var vertices: PackedVector3Array = arrays[Mesh.ARRAY_VERTEX]
		var indices = arrays[Mesh.ARRAY_INDEX]
		for index in (indices if indices != null else range(vertices.size())):
			var p := vertices[index]
			if p.x < threshold:
				continue
			var band := Vector2i(roundi(p.y * 25.), roundi(p.z * 16.))
			if not envelope.has(band) or p.x > envelope[band].x:
				envelope[band] = p
	var points := envelope.values()
	mesh.set_meta(&"contact_points", points)
	return points


func shoulder(actor: Node3D) -> float:
	var bones: Skeleton3D = actor.bones
	var sleeve: MeshInstance3D = actor.attire._costume.pieces.Right
	var plate := sleeve.get_parent().get_node_or_null("FittedShoulders") as MeshInstance3D
	var arm := bones.get_bone_global_pose(bones._ids.GloveR)
	if plate and plate.mesh and plate.visible:
		return support(arm * plate.transform, _marks(plate.mesh, .10))
	var trim: MeshInstance3D = actor.attire._costume.trims[1]
	if not sleeve.visible or not trim.visible or not trim.mesh:
		return INF
	return support(arm * sleeve.transform * trim.transform, _marks(trim.mesh, .10))


func glove(actor: Node3D, wrist: Transform3D) -> float:
	var low := INF
	var cuff: MeshInstance3D = actor.attire._anchors.R
	if cuff.visible and cuff.mesh:
		low = support(wrist * cuff.transform, _marks(cuff.mesh, .03))
	if not actor.attire._worn.has("hands"):
		return low
	var root: Node3D = actor.attire.relics.harness._root
	var fitted := root.get_node("GloveR/WristR/FittedHands") as MeshInstance3D
	if not fitted.mesh:
		return low
	return minf(low, support(wrist * fitted.transform, _marks(fitted.mesh, .03)))


func height(actor: Node3D, deck_height: float) -> float:
	var kind: String = actor.kind
	var bones: Skeleton3D = actor.bones
	var armor: String = actor.attire._armor
	var costume = actor.attire._costume
	var low := shoulder(actor)
	var shod: bool = actor.attire._worn.has("feet")
	for leg in bones._legs:
		var sole := bones.get_bone_global_pose(leg.foot)
		if shod:
			sole.basis = sole.basis.scaled_local(Vector3(leg.size, 1., leg.size))
			low = minf(low, support(sole, FITTED))
		else:
			low = minf(low, support(sole, TOES.get(kind, BOOT)))
	var wrist := bones.get_bone_global_pose(bones._ids.WristR)
	low = minf(low, support(wrist, PALMS.get(kind, HAND)))
	low = minf(low, glove(actor, wrist))
	var arm := bones.get_bone_global_pose(bones._ids.GloveR)
	var sleeve: MeshInstance3D = costume.pieces.Right
	if sleeve.visible and sleeve.mesh and SLEEVES.has(armor):
		low = minf(low, support(arm * sleeve.transform, SLEEVES[armor]))
	elif sleeve.visible:
		low = minf(low, support(arm, [Vector3(.15, -.069, -.035)]))
	var coat: MeshInstance3D = costume.pieces.Coat
	if coat.mesh:
		var torso := bones.get_bone_global_pose(bones._ids.Traveler)
		var cut: String = costume.skirt if costume.skirt else armor
		if cut == "Pinion":
			# A feather can touch before the hand as Kest rolls upright.
			var marks := _marks(costume.shapes[cut], .25)
			low = minf(low, support(torso * coat.transform, marks))
		elif HEMS.has(cut) and (cut == "Cloth" or not (costume.cut & 4)):
			low = minf(low, support(torso * coat.transform, HEMS[cut]))
		else:
			low = minf(low, support(torso * coat.transform, _marks(coat.mesh, .10)))
	var lift := deck_height - low
	return (lift if _rise > 0. else maxf(0., lift)) * smoothstep(.0, .08, actor._loss)
