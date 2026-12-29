extends Node3D
## Local ambience only. Named residents use the exact authoritative site coordinates.
## Scene instances share the same ancestry geometry as party models.
const Flotilla := preload("res://paper_boats.gd")
const Circle := preload("res://street_circle.gd")
const Pose = preload("res://pose.gd")
const SHADOW = preload("res://contact.gdshader")
const FOREARM := Vector3(.036, -.323, .132)
const GUIDE_CATCHUP_SPEED := 6.5
const GUIDE_LAUNCH := .09
const PASSING_LIMIT := 2.85
const VISITOR_SIZE := Vector2(.5, .5)
const COURIER_RAMP := .28
const COURIER_BRAKE := .26
const SIZE := {
	"brin": Vector3(1.16, 0.81, 1.14),
	"sol": Vector3(1.41, 1.19, 1.33),
	"fenn": Vector3(0.96, 0.99, 1.01),
	"oren": Vector3(1.07, 1.06, 1.07)
}
const FIT := preload("res://headwear.gd").FIT
const FINISH := preload("res://field_finish.gd")
const CIVIC := preload("res://assets/civic.glb")
const POST_GUIDE := "order_post_patient"
const HOST_APPROACH := 32.
const HOST_IMMEDIATE := 27.
const HOST_SCAN_STEP := 4.
const HOST_PORTRAIT_MS := 30000
const VALE_APPROACH := preload("res://world_packs.gd").VALE_APPROACH
const CUTS := {
	"Trader": "021012",
	"Courier": "110210",
	"Weaver": "012332",
	"Hermit": "032040",
	"Miner": "222010",
	"Warden": "010233"
}
var elevation: Callable
var visitor_face := Vector3.INF
var visitor_right := Vector3.RIGHT
var fellow := preload("res://field_fellow.gd").new()
var tav_home := false
var locals: Array[Dictionary] = []
var _memorial: Flotilla
var _joined_late := false
var _onlookers := false
var captions: Array[Label3D] = []
var report: Dictionary = {}
var circles: Dictionary = {}
var traditions: Dictionary = {}
var habitats: Dictionary = {}
var _paths: Array[Rect2] = []
var _blocks: Array[Rect2] = []
var _critters := preload("res://hedgerow.gd").new()
var _wildlife := preload("res://plaza_fauna.gd").new()
var _paint := StandardMaterial3D.new()
const Portraits := preload("res://lineage_style.gd")
var _portraits: Portraits
var _host_portraits: Portraits
var _host_portraits_until := 0
var defer_vale := false
var _vale_hosts: Array[Callable] = []
var _vale_square := Vector2.INF
var _unvisited_hosts: Array[Dictionary] = []
var _last_host_scan := Vector3.INF
var keep_host_portraits := true
var _mesh_cache: Dictionary = {}
var _work_hide := StandardMaterial3D.new()
var _shadow := ShaderMaterial.new()
var _halo := PlaneMesh.new()
var _soles := PlaneMesh.new()



class Swim extends Skeleton3D:
	var fin: Node3D

	func fit(tail: MeshInstance3D) -> void:
		name = "Swim"
		fin = tail.get_node("Fluke")
		tail.add_child(self)
		add_bone("Tail")
		add_bone("Fluke")
		set_bone_parent(1, 0)
		set_bone_rest(1, fin.transform)
		reset_bone_poses()
		preload("res://field_swimmer.gd").attach(tail, fin, self, tail.get_aabb().grow(.35))


class CourierLeg extends Skeleton3D:
	var thigh: Node3D
	var shin: MeshInstance3D
	var shoe: MeshInstance3D
	var ankle: Vector3
	var correction := Transform3D.IDENTITY
	const SOLE_HEIGHT := .108
	var aspect: float
	var length: float
	var reach: float
	var rest: float
	var ground: Callable
	var planted := Vector3.INF
	var plant_yaw := 0.
	var stride_pose := Vector3.ZERO
	var stride_turn := Vector2.ZERO

	func fit(body: Node3D, side: String) -> void:
		thigh = body.get_node("Thigh" + side)
		shin = thigh.get_node("Boot" + side)
		shoe = shin if shin.mesh else shin.get_node("StreetShoe")
		var scale_y := shoe.transform.basis.y.length()
		aspect = shoe.transform.basis.z.length() / scale_y
		ankle = Vector3.UP * (shoe.get_aabb().position.y + SOLE_HEIGHT / scale_y)
		length = shin.position.length()
		reach = -ankle.y * scale_y
		rest = atan2(shin.position.z, -shin.position.y)
		name = "CourierAnkle"
		shoe.add_child(self)
		add_bone("Shin")
		add_bone("Sole")
		add_bone("Thigh")
		set_bone_parent(2, 0)
		set_bone_parent(1, 0)
		set_bone_rest(1, Transform3D(Basis.IDENTITY, ankle))
		reset_bone_poses()
		shoe.mesh = preload("res://field_skeleton.gd")._weighted_boot(shoe, ankle)
		shoe.skin = create_skin_from_rest_transforms()
		shoe.skeleton = NodePath("CourierAnkle")
		FINISH.bind_pose(shoe, self)

	func run_step(rig: Node3D, phase: float, offset: float, lift: float, pitch: float, bank: Basis, settle: float, destination: Vector3, swing_span: float) -> void:
		if settle >= .0:
			var walking := swing_span < .5
			var start := (.115 if walking else .086) if planted.is_finite() else 0.
			if walking and planted.is_finite():
				lift = 0.
				pitch = 0.
			var progress := clampf((settle - start) / .135, 0., 1.)
			var land := smoothstep(.24, .76, progress)
			var rest_at := rig.transform.affine_inverse() * destination
			var hold := 1. - land
			var fixed := rig.transform.affine_inverse() * planted if planted.is_finite() else Vector3.ZERO
			var lateral := lerpf(fixed.x - thigh.position.x if planted.is_finite() else 0., rest_at.x, land)
			var forward := fixed.z - shin.position.z if planted.is_finite() else offset
			var arc := sin(PI * progress) ** 2
			place(lerpf(forward, rest_at.z, land), lift * hold + .065 * arc, pitch * hold, bank, 0., lateral, 1. - arc)
			return
		var landing := 1. - swing_span
		var release := maxf(.64, landing + .12)
		if phase >= release:
			planted = Vector3.INF
		elif phase <= maxf(.43, landing) and not planted.is_finite():
			planted = rig.transform * Vector3(thigh.position.x, 0., shin.position.z + offset)
			plant_yaw = rig.rotation.y
		if not planted.is_finite():
			place(offset, lift, pitch, bank)
			return
		var hold := 1. - smoothstep(maxf(.43, landing), release, phase)
		var pivot := angle_difference(rig.rotation.y, plant_yaw) * hold
		var fixed := Basis(Vector3.UP, -pivot) * (rig.transform.affine_inverse() * planted)
		var lateral := (fixed.x - thigh.position.x) * hold
		place(lerpf(offset, fixed.z - shin.position.z, hold), lift, pitch, bank, pivot, lateral, hold, .022 + .012 * absf(sin(pivot)))

	func place(offset: float, lift: float, pitch: float, bank: Basis, pivot := 0., side := 0., support := 0., sole_travel := .022) -> void:
		stride_pose = Vector3(offset, lift, pitch)
		stride_turn = Vector2(pivot, side)
		var body := thigh.get_parent() as Node3D
		var foot := Basis(Vector3.UP, pivot)
		var hip := foot.inverse() * (body.transform * thigh.position)
		var plane := bank * foot
		var slope := plane.z.y
		var lateral := thigh.position.x + side - hip.x
		var height := plane.x.y * (hip.x + lateral) + slope * (offset + shin.position.z)
		if ground.is_valid():
			var rig := body.get_parent() as Node3D
			var center := rig.transform * (foot * Vector3(hip.x + lateral, 0., offset + shin.position.z))
			var box := shoe.get_aabb()
			center += rig.basis * foot.x * (box.get_center().x * shoe.scale.x)
			var rear := (box.position.z + box.size.z * .12) * shoe.scale.z
			var front := (box.position.z + box.size.z * .88) * shoe.scale.z
			var axis := rig.basis * foot.z
			var heel := (float(ground.call(center + axis * rear)) - center.y) / rig.scale.y
			var toe := (float(ground.call(center + axis * front)) - center.y) / rig.scale.y
			slope = (toe - heel) / (front - rear)
			height = heel - slope * rear
			for sample in range(1, 8):
				var z := lerpf(rear, front, sample * .125)
				var level := (float(ground.call(center + axis * z)) - center.y) / rig.scale.y
				height = maxf(height, level - slope * z)
		var down := hip.y - SOLE_HEIGHT * sqrt(1. + slope * slope) - lift - height
		pitch -= atan(slope)
		var roll := atan2(lateral, down)
		down = Vector2(lateral, down).length()
		var forward := offset + shin.position.z - hip.z
		var d := sqrt(down * down + forward * forward)
		var direction := atan2(forward, down)
		var upper := direction + acos(clampf((length * length + d * d - reach * reach) / (2. * d * length), -1., 1.))
		var lower := direction - acos(clampf((reach * reach + d * d - length * length) / (2. * d * reach), -1., 1.))
		thigh.basis = body.basis.inverse() * foot * Basis(Vector3.BACK, roll) * Basis(Vector3.RIGHT, rest - upper)
		shin.rotation.x = upper - rest - lower
		set_bone_pose_rotation(2, Quaternion(Vector3.RIGHT, -shin.rotation.x))
		var turn := atan2(sin(lower + pitch) * aspect, cos(lower + pitch))
		var joint := Basis(Vector3.RIGHT, turn)
		var local := body.transform * thigh.transform * shin.transform
		if shoe != shin:
			local *= shoe.transform
		var normal := local.basis.transposed() * (foot * Vector3(-plane.x.y, 1., -slope))
		joint *= Basis(Vector3.BACK, atan2(-normal.x, normal.dot(joint.y)))
		set_bone_pose_rotation(1, joint.get_rotation_quaternion())
		correction = Transform3D(joint, ankle - joint * ankle)
		var shift := Vector3.ZERO
		if support > 0.:
			var sole := Vector3(0., shoe.get_aabb().position.y, 0.)
			var goal := foot * Vector3(thigh.position.x + side, height + lift, offset + shin.position.z)
			shift = (local.affine_inverse() * goal - correction * sole).limit_length(sole_travel) * support
			correction.origin += shift
		set_bone_pose_position(1, ankle + shift)


class Contact:
	extends MeshInstance3D
	const HEIGHT := .047
	const DETAIL_START := 9.5
	const DETAIL_END := 12.
	var detail := 1.
	var ink: ShaderMaterial
	var feet: Array[MeshInstance3D] = []
	var tail: Node3D
	var fin: Node3D
	var swim: Swim
	var sampled := Vector3.INF
	var gradient := Vector3.ZERO
	var curved := false
	var compression := 0.

	func bind(body: Node3D) -> void:
		ink = ShaderMaterial.new()
		ink.shader = preload("res://sole.gdshader")
		ink.set_shader_parameter(&"standing", 1.)
		tail = body.get_node_or_null("Tail")
		if tail:
			fin = tail.get_node("Fluke")
		else:
			for side in ["L", "R"]:
				var boot: MeshInstance3D = body.get_node("Thigh" + side + "/Boot" + side)
				feet.append(boot if boot.mesh else boot.get_node("StreetShoe"))

	func blend(distance: float, halo_size: Vector2) -> void:
		var weight := 1. - smoothstep(DETAIL_START, DETAIL_END, distance)
		if weight == detail:
			return
		detail = weight
		ink.set_shader_parameter(&"standing", detail)
		ink.set_shader_parameter(&"body_radius", (halo_size * .5).lerp(Vector2(.675, .84), detail))

	func slope(rig: Node3D, elevation: Callable) -> Basis:
		var at := rig.position
		if sampled != at:
			sampled = at
			gradient = Vector3.ZERO
			curved = false
			compression = 0.
			if elevation.is_valid():
				for axis in [Vector3.RIGHT, Vector3.BACK]:
					var a := float(elevation.call(at + axis * .4)) - at.y
					var b := at.y - float(elevation.call(at - axis * .4))
					var bend := absf(a - b)
					curved = curved or (bend > .0001 and bend <= .08)
					var weight := 1. - smoothstep(.08, .14, bend)
					compression = maxf(compression, bend * weight * .4)
					gradient += axis * ((a + b) / .8 * weight)
		var bank := Basis.IDENTITY
		bank.x.y = gradient.dot(rig.basis.x) / rig.scale.y
		bank.z.y = gradient.dot(rig.basis.z) / rig.scale.y
		return bank

	func check_lanes(rig: Node3D, body: Node3D, elevation: Callable) -> void:
		if curved or not elevation.is_valid():
			return
		for side in ["L", "R"]:
			var thigh: Node3D = body.get_node("Thigh" + side)
			var probe := rig.basis.x * thigh.position.x
			var ground := float(elevation.call(rig.position + probe))
			if absf(ground - rig.position.y - gradient.dot(probe)) > .001:
				curved = true
				return

	func project() -> void:
		var plane := global_transform.affine_inverse()
		for i in 2:
			var heel: Vector3
			var toe: Vector3
			var width: float
			if tail:
				var side := -1. if i == 0 else 1.
				heel = plane * tail.to_global(Vector3(.244 * side, -.681, -.224))
				toe = plane * fin.to_global(Vector3(.318 * side, .186, -.297))
				width = .139
			else:
				var foot := feet[i]
				var box := foot.get_aabb()
				var local := plane * foot.global_transform
				var joint := foot.get_node_or_null("CourierAnkle") as CourierLeg
				if joint:
					local *= joint.correction
				var base := Vector3(box.get_center().x, box.position.y, box.position.z)
				heel = local * (base + Vector3.BACK * box.size.z * .12)
				toe = local * (base + Vector3.BACK * box.size.z * .88)
				width = box.size.x * .55 * local.basis.x.length()
			ink.set_shader_parameter(&"heel_l" if i == 0 else &"heel_r", Vector4(heel.x, heel.z, heel.y + HEIGHT, width))
			ink.set_shader_parameter(&"toe_l" if i == 0 else &"toe_r", Vector4(toe.x, toe.z, toe.y + HEIGHT, width))


func _ready() -> void:
	_shadow.shader = SHADOW
	_halo.size = Vector2(1.14, 1.28)
	_soles.size = Vector2(1.82, 2.7)
	_paint.vertex_color_use_as_albedo = true
	_paint.roughness = .88
	_paint.cull_mode = BaseMaterial3D.CULL_DISABLED
	_paint.albedo_texture = preload("res://assets/hero_Handworked cloth.png")
	FINISH.detail(_paint, "cloth")
	_work_hide.vertex_color_use_as_albedo = true
	_work_hide.cull_mode = BaseMaterial3D.CULL_DISABLED
	_work_hide.albedo_texture = preload("res://assets/hero_Handworked leather.png")
	FINISH.detail(_work_hide, "leather")
	_stock(CIVIC)
	add_child(fellow)
	add_child(_wildlife)
	add_child(_critters)


func _stock(scene: PackedScene) -> void:
	var wardrobe := scene.instantiate()
	for part: MeshInstance3D in wardrobe.get_children():
		_mesh_cache[str(part.name)] = part.mesh
	wardrobe.free()


func configure(world: Dictionary) -> void:
	circles = world.almanac.circles
	traditions = world.almanac.get("traditions", {}).get("towns", {})
	habitats = world.almanac.places
	_paths.clear()
	_blocks.clear()
	for key in ["areas", "blocks"]:
		var rectangles := _paths if key == "areas" else _blocks
		for zone in world.get(key, []):
			var size := Vector2(zone.w, zone.d)
			rectangles.append(Rect2(Vector2(zone.x, zone.z) - size * .5, size))
	for site in world.sites:
		if site.id == "camp":
			_vale_square = Vector2(site.x, site.z)
			if not defer_vale:
				populate_vale()
			break


func vale_host(site: Dictionary, role: String) -> void:
	var at := Vector3(site.x, 0., site.z)
	if site.get("kind") in ["side", "toll", "work_order"] and site.id != POST_GUIDE:
		_queue_host(at, townsfolk.bind(role, at, site.id))
	elif defer_vale:
		_vale_hosts.append(townsfolk.bind(role, at, site.id))
	else:
		townsfolk(role, at, site.id)


func _queue_host(at: Vector3, spawn: Callable) -> void:
	_unvisited_hosts.append({"at": at, "spawn": spawn})
	_last_host_scan = Vector3.INF


func _end_host_batch() -> void:
	if not _portraits:
		return
	_host_portraits = null if _unvisited_hosts.is_empty() or not keep_host_portraits else _portraits
	_host_portraits_until = Time.get_ticks_msec() + HOST_PORTRAIT_MS
	_portraits = null


func _approach_hosts(point: Vector3) -> void:
	if _host_portraits and (absf(point.x) > VALE_APPROACH or Time.get_ticks_msec() >= _host_portraits_until):
		_host_portraits = null
	if _unvisited_hosts.is_empty() or _last_host_scan.distance_squared_to(point) < HOST_SCAN_STEP * HOST_SCAN_STEP:
		return
	_last_host_scan = point
	var index := 0
	var built := false
	while index < _unvisited_hosts.size():
		var host := _unvisited_hosts[index]
		var distance := point.distance_squared_to(host.at)
		if distance > HOST_APPROACH * HOST_APPROACH:
			index += 1
			continue
		if built and distance > HOST_IMMEDIATE * HOST_IMMEDIATE:
			_last_host_scan = Vector3.INF
			index += 1
			continue
		if not _portraits:
			_portraits = _host_portraits if _host_portraits else Portraits.new()
		host.spawn.call()
		built = true
		_unvisited_hosts.remove_at(index)
	_end_host_batch()


func populate_vale() -> void:
	defer_vale = false
	_portraits = Portraits.new()
	for spawn in _vale_hosts:
		spawn.call()
	_vale_hosts.clear()
	if _vale_square.is_finite():
		_critters.populate("", _vale_square, habitats.vale.model)
		_circle("vale", _vale_square)
		_instructor("vale", Vector3(_vale_square.x - 2., .022, _vale_square.y + 1.08))
		_vale_square = Vector2.INF
	_end_host_batch()


func roadside(book: Dictionary, site: Dictionary) -> void:
	circles = book.circles
	traditions = book.get("traditions", {}).get("towns", {})
	var id: String = site.id.trim_suffix("_camp")
	if id == "sun":
		id = "delta"
	if not circles.has(id):
		return
	var center := Vector2(site.x, site.z)
	var meeting := Vector3(center.x + circles[id].x, 0., center.y + circles[id].z)
	_queue_host(meeting, _camp.bind(id, center, "" if id == "delta" else book.places[id].model))


func _camp(id: String, center: Vector2, model: String) -> void:
	_circle(id, center)
	if model:
		_critters.populate(id, center, model)


func _circle(id: String, center: Vector2) -> void:
	if not circles.has(id):
		return
	var c: Dictionary = circles[id]
	for i in 2:
		var side := float(2 * i - 1)
		var at := Vector3(center.x + c.x + side * .74, .024, center.y + c.z)
		_person(c.race, at, 1, c.roles[i])
		var actor: Dictionary = locals.back()
		actor.origin = id
		Circle.join(actor, id, c, side)
		actor.work_span = .15 + .6 * maxf(0., actor.rig.scale.x - 1.)
		if i == 1:
			actor.partner = locals[-2]
		if traditions.has(id):
			actor.custom = traditions[id]
			actor.visitor = circles[actor.custom.source]


func speaker_clearance(batches: Dictionary, library: Dictionary) -> void:
	var hosts := locals.filter(func(entry): return entry.has("talk_site") and entry.has("home") and not entry.has("guide"))
	for host in hosts:
		host.obstacles = []
	for key in batches:
		if key[0] not in ["Kelp", "Coral", "Fan", "Atoll", "Cinder", "Basalt", "Glasshouse", "Dispensary", "Caldera"]:
			continue
		var bounds: AABB = library[key[0]].get_aabb()
		for placement: Transform3D in batches[key]:
			var box := placement * bounds
			var area := Rect2(box.position.x, box.position.z, box.size.x, box.size.z).grow(.38)
			var nearby := area.grow(2.4)
			for host in hosts:
				if nearby.has_point(Vector2(host.home.x, host.home.z)):
					host.obstacles.append(area)


func road_host(id: String, site: Dictionary) -> void:
	if site.kind == "aid" or site.id == fellow.NIGHT_WATCH:
		_site(id, site)
	else:
		_queue_host(Vector3(site.x, 0., site.z), _site.bind(id, site))


func _site(id: String, site: Dictionary) -> void:
	var variant := 0 if site.id.ends_with("_-2") else 1
	_person(id, Vector3(site.x, 0, site.z), variant, site.get("model", "Warden"))
	if site.id == "assay_tav":
		locals.back().tav = true
	if site.get("kind") == "merchant" or (
		site.get("kind") in ["npc", "detour", "shift", "wild", "story", "aid", "testimony", "apiary", "side", "flue", "swarm", "quorum", "lift", "choir", "wage", "toll"] and site.get("prop") == "npc"
	):
		locals.back().talk_site = site.id
	if site.get("kind", "") == "aid" or site.id == fellow.NIGHT_WATCH:
		locals.back().guide = site.id


func populate(id: String, sites: Array, rooms: Array) -> Array[Vector2]:
	var lanes: Array[Vector2] = []
	_portraits = Portraits.new()
	for site in sites:
		_site(id, site)
	for room in rooms:
		if room.key not in ["refuge", "summit"]:
			continue
		var rect: Rect2 = room.rect
		var plaza := rect.get_center()
		if room.key == "refuge":
			_circle(id, plaza)
			_instructor(id, Vector3(plaza.x, .022, plaza.y))
		# Follow a short east-west path in front of the houses, outside navigation.
		for edge in [] if room.key == "refuge" else [-1, 1]:
			var lane := plaza + Vector2(edge * 4.79, rect.size.y / 2 + 0.79)
			var blocked := false
			for other in rooms:
				if other.rect.grow(0.27).intersects(
					Rect2(lane - Vector2(1.86, 0.08), Vector2(3.72, 0.16))
				):
					blocked = true
					break
			if blocked:
				continue
			var p := Vector3(lane.x, 0.022, lane.y)
			lanes.append(lane)
			_person(id, p, 2, "Courier")
			break
		_critters.populate(id, plaza, habitats.get(id, {}).get("model", ""))
		_wildlife.populate(id, plaza, Color.WHITE, room.key == "refuge" and circles.has(id))

	_portraits = null
	return lanes


func river_gathering(boats: Flotilla, invited: bool) -> void:
	if not invited or not boats.visible or boats.boats.is_empty():
		_memorial = null
		return
	if not _memorial or boats.ceremony == 0.:
		_joined_late = boats.ceremony > 0.
	_memorial = boats
	if _onlookers:
		return
	_onlookers = true
	var banks := [Vector3(2.95, 0, 1.86), Vector3(2.58, 0, 2.92), Vector3(-2.55, 0, 2.24), Vector3(-2.81, 0, 3.26)]
	for i in banks.size():
		_person("alden", banks[i], 0, ["Miner", "Trader", "Weaver", "Courier"][i], true)
		var guest := locals.back() as Dictionary
		guest.prop.hide()
		guest.river = i
		guest.hips = guest.body.get_node("ThighL").position.lerp(guest.body.get_node("ThighR").position, .5)
		guest.rig.rotation.y = atan2(-banks[i].x, 2.32 - banks[i].z)
		guest.rig.scale *= [1.03, .9, .94, .85][i]


func _watch_boats(entry: Dictionary, point: Vector3, clock: float, blend: float) -> void:
	var rig: Node3D = entry.rig
	var body: Node3D = entry.body
	var head: Node3D = body.get_node("Cowl")
	var watch: float = clock + entry.phase
	Pose.pose(rig, watch, false, 0., false)
	var boat: MeshInstance3D = _memorial.boats[mini(entry.river, _memorial.boats.size() - 1)]
	var wick := boat.to_global(Vector3(0., .333, 0.))
	var local := rig.to_local(wick) - Vector3.UP * 1.58
	var yaw := atan2(local.x, local.z)
	var pitch := clampf(-atan2(local.y, Vector2(local.x, local.z).length()), .28, .68)
	var elapsed: float = (3. if _joined_late else _memorial.ceremony) - .24 * entry.river
	var look := smoothstep(.08, .68, elapsed)
	var lean := smoothstep(.24, 1.04, elapsed)
	var bow := lean * (1. - smoothstep(1.17, 2.18, elapsed))
	body.rotation = Vector3(.064 * lean + .094 * bow, .33 * lean * yaw, 0.)
	var hips: Vector3 = entry.hips
	body.position = hips - body.basis * hips
	head.rotation = Vector3(
		lerpf(.24 + .05 * sin(watch), pitch + .15 * bow, look) - body.rotation.x,
		lerpf(.28 * sin(watch * .58), yaw, look) - body.rotation.y, 0.
	)
	_plant_stance(entry, body)
	if elapsed > .04:
		entry.listener = wick
	_glance(entry, point, clock, blend)
	entry.erase("listener")


func townsfolk(role: String, at: Vector3, talk_site := "") -> void:
	_person("alden", at, 0, role, true)
	if talk_site:
		locals.back().talk_site = talk_site
		if talk_site == POST_GUIDE:
			locals.back().guide = talk_site
	if role in ["Weaver", "Hermit", "Miner"]:
		_critters.populate("", Vector2(at.x, at.z), "Newt" if role == "Miner" else "Hare")


func _person(id: String, at: Vector3, variant: int, role: String, valley := false, outfit := "") -> void:
	locals.append(resident(id, at, variant, role, valley, outfit))


func resident(id: String, at: Vector3, variant: int, role: String, valley: bool, outfit := "") -> Dictionary:
	var file := "hero" if id == "alden" else id
	# Instantiation keeps the meshes but drops the scene reference. Keep one
	# shared template alive as long as any resident of this ancestry is here.
	var template: PackedScene = load("res://assets/%s.glb" % file)
	var rig: Node3D = template.instantiate()
	add_child(rig)
	rig.position = at
	rig.scale = SIZE.get(id, Vector3.ONE) * (0.91 if variant == 2 else 1.0)
	var body := rig.find_child("Traveler", true, false) as MeshInstance3D
	var style := role if CUTS.has(role) else "Warden"
	if role == "Clerk":
		style = "Weaver"
		outfit = "Clerk"
	if file == "hero" and role in ["Warden", "Courier", "Weaver", "Clerk"]:
		_shave(body.get_node("Cowl"))
	# Home positions are stable across visits, even if the resident goes on a walk.
	var seed_key := "%s:%s:%d:%d" % [id, style, roundi(at.x * 10), roundi(at.z * 10)]
	var look := absi(seed_key.hash())
	var portrait := _portrait(style, look)
	var portraits := _portraits if _portraits else Portraits.new()
	portraits.sculpt(rig, file, portrait)
	var carried := _clothe(body, style, file, look, outfit)
	FINISH.bind_expressions(rig)
	var contact := Contact.new()
	if body.has_node("Tail"):
		contact.swim = Swim.new()
		contact.swim.fit(body.get_node("Tail"))
	FINISH.apply_tone(rig, file, portrait)
	for piece: MeshInstance3D in rig.find_children("*", "MeshInstance3D", true, false):
		if piece.layers:
			piece.set_layer_mask_value(preload("res://bridge_lights.gd").ACTOR_LAYER, true)
	contact.mesh = _halo
	contact.position.y = Contact.HEIGHT
	contact.material_override = _shadow
	contact.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
	rig.add_child(contact)
	return {
		"template": template,
		"contact": contact,
		"origin": "" if valley else id,
		"prop": carried,
		"eyes": body.get_node("Cowl/Expression"),
		"head_scale": body.get_node("Cowl").scale,
		"hand": body.get_node("GloveR/WristR/Palm"),
		"rig": rig,
		"home": at,
		"phase": fmod(absf(at.x * 0.31 + at.z), TAU),
		"walking": variant == 2,
		"body": body,
		"role": style,
		"close": false,
		"greeted": -100.0
	}


# Keep individual identities independent of spawn order, time and motion.
# The occupation still weights the frame, while two residents with the
# same job can differ in cheek structure, hair, marks and jewellery.
static func _portrait(style: String, look: int) -> String:
	# Nearby addresses can hash to adjacent numbers. Mix their low bits
	# before assigning features so neighbours need not look related.
	var variation := RandomNumberGenerator.new()
	variation.seed = look
	look = variation.randi()
	var defaults: String = CUTS[style]
	var build := int(defaults[0]) if look % 3 else (look >> 2) % 4
	var cut := int(defaults[3]) if (look >> 20) % 3 == 0 else (look >> 22) % 4
	var mark := int(defaults[5]) if (look >> 25) % 3 == 0 else (look >> 27) % 6
	return "%d%d%d%d%d%d" % [build, (look >> 4) % 4, (look >> 7) % 4, cut, (look >> 10) % 5, mark]


# The shared Riverfolk Cowl combines hair and facial hair. Make one
# local clean-shaven base for Elin, Tess and couriers. Keep eyes, fingers
# and the shared playable model untouched. Coordinates are chin-relative.
func _shave(head: MeshInstance3D) -> void:
	if not _mesh_cache.has("Shaved"):
		var source := head.mesh
		var shaved := ArrayMesh.new()
		for i in source.get_surface_count():
			var material := source.surface_get_material(i)
			var data := source.surface_get_arrays(i)
			if material.resource_name.ends_with("skin"):
				_clear_contact(data)
			if material.resource_name.ends_with("locks"):
				var points: PackedVector3Array = data[Mesh.ARRAY_VERTEX]
				var indices: PackedInt32Array = data[Mesh.ARRAY_INDEX]
				var keep := PackedInt32Array()
				for j in range(0, indices.size(), 3):
					var p := points[indices[j]]
					if p.y < .136 and p.z > .021 and absf(p.x) < .086:
						continue
					keep.append(indices[j])
					keep.append(indices[j + 1])
					keep.append(indices[j + 2])
				data[Mesh.ARRAY_INDEX] = keep
			shaved.add_surface_from_arrays(Mesh.PRIMITIVE_TRIANGLES, data)
			shaved.surface_set_material(i, material)
		_mesh_cache.Shaved = shaved
	head.mesh = _mesh_cache.Shaved


# Soften the beard's baked contact shadow on skin only. Sample the
# cheek above the whisker line, retaining freckles and lips on other surfaces.
func _clear_contact(data: Array) -> void:
	var vertices: PackedVector3Array = data[Mesh.ARRAY_VERTEX]
	var colors: PackedColorArray = data[Mesh.ARRAY_COLOR]
	var cheek := Color(0, 0, 0, 0)
	for j in vertices.size():
		var p := vertices[j]
		if absf(p.x) > .025 and absf(p.x) < .057 and p.y > .081 and p.y < .102 and p.z > .055:
			cheek += colors[j]
	if cheek.a < 1.:
		return
	cheek /= cheek.a
	for j in vertices.size():
		var p := vertices[j]
		if p.y < -.003 or p.y > .112 or p.z < .019:
			continue
		var blend := (1. - smoothstep(.067, .112, p.y)) * smoothstep(.019, .044, p.z)
		var amount := clampf(1. - colors[j].r / cheek.r, 0., .61)
		var light := colors[j].lerp(cheek, blend * smoothstep(.0, .32, amount) * .89)
		light.a = 1.
		colors[j] = light
	data[Mesh.ARRAY_COLOR] = colors


func _piece(parent: Node3D, key: String, left := false) -> MeshInstance3D:
	var piece := MeshInstance3D.new()
	piece.mesh = FINISH.mirrored(_mesh_cache[key]) if left else _mesh_cache[key]
	piece.material_override = _paint
	parent.add_child(piece)
	return piece


# Preserve the imported joints for the pose driver while replacing military
# clothing with a work garment. Leave room for fins, horns and living crowns.
func _clothe(body: MeshInstance3D, role: String, file: String, look: int, outfit := "") -> MeshInstance3D:
	if not _mesh_cache.has(file + "Wrap"):
		_stock(load("res://assets/tailor_civic_%s.scn" % file))
	body.mesh = null
	body.get_node("Mantle").hide()
	var shoulder: Vector3 = body.get_node("GloveR").position
	var width := clampf(shoulder.x / .26, .81, 1.32)
	var height := shoulder.y / 1.483
	var wardrobe := role if outfit.is_empty() or outfit == "Clerk" else outfit
	var jacket := _piece(body, wardrobe + "Jacket")
	jacket.scale = Vector3(width, height, sqrt(width))
	if file == "fenn" and role != "Courier":
		jacket.scale.y *= .74
		jacket.position.y = height * .39
	var wrap := _piece(body, file + "Wrap")
	wrap.transform = jacket.transform
	if outfit.is_empty() and file != "fenn" and role in ["Trader", "Courier", "Warden"] and (look >> 14) % 2:
		_piece(body, "TownCoat").transform = jacket.transform
	var head: MeshInstance3D = body.get_node("Cowl")
	FINISH.cover(head, file)
	var bare := outfit in ["Clerk", "varaInstructor"]
	if outfit.is_empty():
		bare = role in ["Trader", "Courier", "Weaver", "Hermit"] and (look >> 19) % 3 == 1
	if not bare and file not in ["rook", "kest", "oren", "sol", "fenn"]:
		var hat_key: String = {"Pip": "MinerHat", "Pella": "WeaverHat", "brinInstructor": "MinerHat", "miraInstructor": "ReedHat"}.get(outfit, role + "Hat")
		if outfit.is_empty() and role in ["Trader", "Courier", "Weaver", "Warden"]:
			match (look >> 17) % 4:
				1:
					hat_key = "ReedHat"
				2:
					hat_key = "DrapedHat"
		var hat := _piece(head, hat_key)
		var fit: Vector3 = FIT[file]
		hat.position.y = fit.x + (.017 if outfit == "brinInstructor" else -.007)
		hat.rotation.x = -.085
		hat.scale = Vector3(fit.y / .12, 1., fit.z / .12)
	for side in ["L", "R"]:
		var arm: MeshInstance3D = body.get_node("Glove" + side)
		arm.mesh = null
		# Hold onto the original wrist mesh and finger shape keys.
		var cuff := arm.get_node("Wrist" + side) as MeshInstance3D
		if side == "R":
			# Combat rigs keep a closed right grip. Mirror the expressive
			# left mesh below the elbow, leaving its pose transform intact.
			var palm := MeshInstance3D.new()
			palm.name = "Palm"
			palm.mesh = FINISH.mirrored(body.get_node("GloveL/WristL").mesh)
			cuff.mesh = null
			cuff.add_child(palm)
			cuff = palm
		for index in cuff.mesh.get_surface_count():
			var source := cuff.mesh.surface_get_material(index)
			if source and source.resource_name in ["steel", "leather"]:
				cuff.set_surface_override_material(index, _work_hide)
		if file not in ["fenn", "oren", "kest"]:
			_footwear(body, side, width, role)
		var sleeve := _piece(arm, role + "Sleeve", side == "L")
		sleeve.name = "Sleeve"
		sleeve.scale = Vector3(sqrt(width), height, sqrt(width))
	var wrist: MeshInstance3D = body.get_node("GloveL/WristL")
	var wares := role == "Trader" and (look >> 13) % 2 == 1
	var tool := "ProduceWork" if wares else wardrobe + "Work"
	var carried := _piece(wrist, "TraderWork" if outfit == "Clerk" else tool)
	carried.position = Vector3(-.036, -.323, .132)
	if role in ["Warden", "Courier"]:
		var light := OmniLight3D.new()
		carried.add_child(light)
		light.visible = role == "Warden"
		light.position.y = -.307
		light.light_color = Color("ffba59")
		light.omni_range = 1.85
		light.light_energy = .76
	return carried


# Measure the original hip and knee pivots, preserving their gait and
# shin reach. Bird talons, flukes and root feet keep their authored form.
func _footwear(body: Node3D, side: String, width: float, role: String) -> void:
	var thigh := body.get_node("Thigh" + side) as MeshInstance3D
	var boot := thigh.get_node("Boot" + side) as MeshInstance3D
	thigh.mesh = null
	boot.mesh = null
	var reach := -boot.position.y
	var trousers := _piece(thigh, "Breeches")
	var covered := .62 if role in ["Weaver", "Hermit"] else .24 if role == "Miner" else 0.
	trousers.position.y = -covered * reach
	trousers.scale = Vector3(width, (1. - covered) * reach / .45, sqrt(width))
	if covered > 0.:
		trousers.scale.x *= .85
		trousers.scale.z *= .86
	var shoe := _piece(boot, "StreetShoe", side == "L")
	shoe.scale = Vector3(width, (thigh.position.y - reach) / .47, sqrt(width))
	shoe.name = "StreetShoe"
	shoe.material_override = _work_hide


func _instructor(place: String, at: Vector3) -> void:
	var valley := place == "vale"
	var outfit: String = {"vale": "Pip", "alden": "Pella"}.get(place, place + "Instructor")
	_person("alden" if valley else place, at, 2, "Courier", valley, outfit)
	var entry: Dictionary = locals.back()
	entry.day_tool = entry.prop.mesh
	entry.duty = place
	entry.stride = 0.
	var tag := Label3D.new()
	tag.layers = preload("res://field_sign.gd").HUD_MASK
	tag.billboard = BaseMaterial3D.BILLBOARD_ENABLED
	tag.font_size = 32
	tag.outline_size = 8
	tag.pixel_size = .007
	tag.modulate = Color("ffdc92")
	tag.position.y = 2.36
	entry.rig.add_child(tag)
	entry.nameplate = tag


func _resume_head(entry: Dictionary) -> void:
	if entry.has("head_pose"):
		var head: Node3D = entry.eyes.get_parent()
		head.scale = entry.head_scale
		head.rotation = entry.head_pose
		entry.erase("head_pose")


func _ground(entry: Dictionary, point: Vector3) -> void:
	var rig: Node3D = entry.rig
	if not rig.visible:
		return
	var size := rig.scale
	if not size.is_equal_approx(Vector3.ONE * size.y) and not entry.has("head_pose"):
		var head: Node3D = entry.eyes.get_parent()
		var chest: Basis = entry.body.basis
		entry.head_pose = head.rotation
		var facing := chest * head.basis
		head.basis = chest.inverse() * facing.scaled_local(size).scaled(Vector3.ONE / size)
	if elevation.is_valid() and not (entry.walking and entry.has("legs")):
		rig.position.y = elevation.call(rig.position)
	var contact: Contact = entry.contact
	if contact.swim:
		contact.swim.set_bone_pose(1, contact.swim.fin.transform)
	contact.basis = contact.slope(rig, elevation)
	var distance := rig.position.distance_to(point)
	if distance >= Contact.DETAIL_END:
		if contact.mesh != _halo:
			contact.mesh = _halo
			contact.material_override = _shadow
		return
	if not contact.ink:
		contact.bind(entry.body)
	if contact.mesh != _soles:
		contact.mesh = _soles
		contact.material_override = contact.ink
	contact.blend(distance, _halo.size)
	contact.project()


# An approaching companion catches the eyes before the shoulders turn.
# Away from visitors, a brief glance breaks the unblinking forward stare.
func _glance(entry: Dictionary, point: Vector3, clock: float, blend: float) -> void:
	var rig: Node3D = entry.rig
	var target := point - rig.position
	var t: float = clock + entry.phase
	var beat := fmod(t, 4. + entry.phase * .16)
	var shut := Pose.blink(beat, clock - float(entry.get("last_glance", clock)))
	entry.last_glance = clock
	var focus := 0.
	var near := target.length_squared() < 23. and target.length_squared() > .03
	if entry.has("work_seen") and not entry.has("work_glance"):
		near = false
	if entry.has("listener") or (near and visitor_face.is_finite() and not entry.get("yielding", false)):
		var face: MeshInstance3D = entry.eyes
		var sight: Vector3 = entry.get("listener", visitor_face) - face.to_global(face.get_aabb().get_center())
		var local := face.global_basis.inverse() * sight
		if local.z > .05:
			focus = clampf(local.normalized().x * 2., -.88, .88)
	elif entry.get("yielding", false):
		focus = clampf(2. * (entry.look_target - entry.look_yaw), -.88, .88)
	elif near:
		var forward := rig.global_basis.z.normalized()
		var turn := target.normalized()
		if turn.dot(forward) > -.17:
			focus = clampf(turn.dot(rig.global_basis.x.normalized()) * 1.9, -.88, .88)
	elif beat > 1.15 and beat < 1.81:
		focus = .56 * sin(t * .67)
	var eyes: MeshInstance3D = entry.eyes
	eyes.set_blend_shape_value(0, shut)
	var old := eyes.get_blend_shape_value(3) - eyes.get_blend_shape_value(2)
	var response := 1. - pow(1. - blend, 5.) if entry.has("listener") else minf(1., blend * 3.)
	var direction := lerpf(old, focus, response) * (1. - shut)
	eyes.set_blend_shape_value(2, maxf(-direction, 0.))
	eyes.set_blend_shape_value(3, maxf(direction, 0.))


func visitor_bounds(at: Vector3) -> Rect2:
	return Rect2(Vector2(at.x, at.z) - VISITOR_SIZE * .5, VISITOR_SIZE)


func _square_visitors(visitors: Array[Rect2], point: Vector3) -> Array[Rect2]:
	var crowd: Array[Rect2] = visitors.duplicate()
	for entry in locals:
		if entry.get("walking", false) and not entry.has("square") and entry.rig.visible and entry.rig.position.distance_squared_to(point) < 625.:
			var stride: Vector3 = entry.rig.basis.z * .48
			crowd.append(visitor_bounds(entry.rig.position).merge(visitor_bounds(entry.rig.position + stride)))
	return crowd


func follow(point: Vector3, night := false, visitors: Array[Rect2] = []) -> void:
	var clock := Time.get_ticks_msec() * 0.001
	var blend := 1.0 - exp(-get_process_delta_time() * 5)
	_approach_hosts(point)
	_wildlife.follow(point, clock, report)
	_critters.follow(point, clock, report)
	captions.clear()
	var crowd: Array[Rect2] = []
	var scanned := false
	for entry in locals:
		var rig: Node3D = entry.rig
		if entry.has("river"):
			rig.visible = _memorial != null and rig.position.distance_squared_to(point) < 400.
			if rig.visible:
				_resume_head(entry)
				_watch_boats(entry, point, clock, blend)
				_ground(entry, point)
			continue
		if rig.visible:
			_glance(entry, point, clock, blend)
		_resume_head(entry)
		if entry.has("duty"):
			_round(entry, point, clock, clampf(get_process_delta_time(), .0001, .1), visitors)
			_ground(entry, point)
			continue
		if entry.has("rescue_target"):
			_rescue(entry, point, clock, clampf(get_process_delta_time(), .0001, .1), visitors)
			_ground(entry, point)
			continue
		if entry.has("guide"):
			if _escort(entry, point, clock, clampf(get_process_delta_time(), .0001, .1), visitors):
				_ground(entry, point)
				continue
			entry.talk_site = entry.guide
		var p: Vector3 = entry.home
		var distance := p.distance_squared_to(point)
		rig.visible = distance < 450.0 and (not entry.has("tav") or tav_home)
		if not rig.visible:
			if entry.close or entry.greeted > -100.:
				_end_greeting(entry)
			continue
		var t: float = clock + entry.phase
		if entry.has("square"):
			if not scanned:
				crowd = _square_visitors(visitors, point)
				scanned = true
			_work_shift(entry, point, clock, clampf(get_process_delta_time(), .0001, .1), report, crowd)
			if entry.has("cue") and entry.cue.visible:
				captions.append(entry.cue)
			_ground(entry, point)
			continue
		if entry.walking:
			var watch := int(report.get("watch", 3 if night else 1))
			_courier(entry, t, get_process_delta_time(), watch, visitors)
			_ground(entry, point)
			continue
		_greet(entry, point, t, get_process_delta_time(), visitors)


func _end_greeting(entry: Dictionary) -> void:
	entry.close = false
	entry.erase("welcome_pending")
	entry.erase("withdraw")
	entry.greeted = -100.


func _greet(entry: Dictionary, point: Vector3, t: float, dt: float, visitors: Array[Rect2] = []) -> void:
	_resume_head(entry)
	var visitor := Vector3(visitor_face.x, point.y, visitor_face.z) if visitor_face.is_finite() else point
	var distance: float = entry.home.distance_squared_to(visitor)
	if distance > 36.:
		entry.close = false
	if distance < 17. and not entry.close:
		entry.close = true
		entry.welcome_pending = true
	var direction: Vector3 = visitor - entry.rig.position
	direction.y = 0.
	var facing: float = entry.rig.basis.z.normalized().dot(direction.normalized())
	if distance > 25. or entry.get("speaking", false) or (not entry.has("welcome_pending") and facing < -.08):
		entry.erase("welcome_pending")
		if t - entry.greeted < 2.25 and not entry.has("withdraw"):
			entry.withdraw = t
	elif entry.has("welcome_pending") and facing > .54:
		if not entry.has("withdraw") or t - entry.withdraw >= .46:
			entry.erase("welcome_pending")
			entry.erase("withdraw")
			entry.greeted = t + .11 * (1. - cos(entry.phase))
	_receive(entry, point, t, dt, visitors)
	_ground(entry, point)


func _make_room(entry: Dictionary, visitors: Array[Rect2]) -> void:
	if entry.has("talk_site") and not entry.has("sidestep") and (entry.has("guide") or (entry.close and not entry.has("speaking"))):
		var at: Vector3 = entry.rig.global_position
		for box in visitors:
			if box.size != VISITOR_SIZE:
				continue
			var center := box.get_center()
			if center.distance_squared_to(Vector2(at.x, at.z)) < .36:
				separate_speaker(entry, Vector3(center.x, at.y, center.y), visitor_right, visitors, _lane_width)
				break


func _work_shift(entry: Dictionary, point: Vector3, t: float, dt: float, sky: Dictionary, visitors: Array[Rect2] = []) -> void:
	var rig: Node3D = entry.rig
	var facing := rig.rotation.y
	Circle.advance(entry, point, t, dt, sky, visitors)
	_worker_glance(entry, point, dt)
	var body: Node3D = entry.body
	if body.has_node("Tail"):
		_swim_turn(entry, angle_difference(facing, rig.rotation.y) / maxf(dt, .0001), dt)
		return
	_shift_feet(entry, dt)


func _worker_glance(entry: Dictionary, point: Vector3, dt: float) -> void:
	var distance := point.distance_squared_to(entry.home)
	if not visitor_face.is_finite() or distance > 6.25:
		entry.erase("work_seen")
	elif distance < 3.4 and not entry.has("work_seen"):
		entry.work_seen = true
		entry.work_glance = 0.
	if not entry.has("work_glance"):
		return
	var head: Node3D = entry.eyes.get_parent()
	var elapsed: float = entry.work_glance + dt
	var weight := smoothstep(0., .46, elapsed) * (1. - smoothstep(1.25, 2., elapsed))
	var rest := Vector2(head.rotation.x, head.rotation.y)
	var goal := rest
	if entry.has("work_seen") and weight > 0.:
		var eyes: MeshInstance3D = entry.eyes
		var sight := visitor_face - eyes.to_global(eyes.get_aabb().get_center())
		var local: Vector3 = entry.body.global_basis.orthonormalized().inverse() * sight
		var pitch := -atan2(local.y, maxf(.6, Vector2(local.x, local.z).length()))
		var yaw := atan2(local.x, local.z)
		var aim := Vector2(clampf(pitch, -.65, .51), clampf(yaw, -.62, .62))
		goal = rest.lerp(aim, weight * smoothstep(-.3, .35, local.z))
	var previous: Vector2 = entry.get("work_angles", rest)
	var turn := previous.move_toward(goal, dt * 3.6)
	head.rotation.x = turn.x
	head.rotation.y = turn.y
	if (elapsed >= 2. or not entry.has("work_seen")) and turn.is_equal_approx(rest):
		entry.erase("work_glance")
		entry.erase("work_angles")
	else:
		entry.work_glance = elapsed
		entry.work_angles = turn


func _shift_feet(entry: Dictionary, dt: float) -> void:
	var rig: Node3D = entry.rig
	var body: Node3D = entry.body
	var bank := _prepare_legs(entry)
	var legs: Array = entry.legs
	var swing := int(entry.get("swing", -1))
	var passing: bool = entry.has("refuge") and entry.refuge.has("stop")
	var furthest := .035 if passing else .104
	var next := -1
	for i in 2:
		var leg: CourierLeg = legs[i]
		var rest := rig.transform * Vector3(leg.thigh.position.x, 0., leg.shin.position.z)
		if not leg.planted.is_finite():
			leg.planted = rest
			leg.plant_yaw = rig.rotation.y
		var error := rest.distance_to(leg.planted) + .13 * absf(angle_difference(leg.plant_yaw, rig.rotation.y))
		if error > furthest:
			furthest = error
			next = i
	if swing < 0 and next >= 0:
		swing = next
		entry.swing = swing
		entry.step_time = 0.
	var phase := 0.
	if swing >= 0:
		entry.step_time += dt
		phase = minf(1., entry.step_time / (.13 if passing else .19))
	var arc := sin(phase * PI) ** 2
	body.position.y = -.025 - .017 * arc - .18 * absf(bank.x.y) - .15 * absf(bank.z.y)
	for i in 2:
		var leg: CourierLeg = legs[i]
		var pivot := angle_difference(rig.rotation.y, leg.plant_yaw)
		var at := leg.planted
		var lift := 0.
		if i == swing:
			var target := rig.transform * Vector3(leg.thigh.position.x, 0., leg.shin.position.z)
			target += entry.velocity.limit_length(.9) * .09
			var reach := smoothstep(0., 1., phase)
			at = at.lerp(target, reach)
			pivot *= 1. - reach
			lift = .061 * arc
			if phase >= 1.:
				leg.planted = at
				leg.plant_yaw = rig.rotation.y
				entry.swing = -1
		var local := Basis(Vector3.UP, -pivot) * (rig.transform.affine_inverse() * at)
		leg.place(local.z - leg.shin.position.z, lift, 0., bank, pivot, local.x - leg.thigh.position.x, 1., .042)


static func separate_speaker(speaker: Dictionary, visitor: Vector3, across: Vector3, visitors: Array[Rect2] = [], lane_width := Callable()) -> void:
	if speaker.has("sidestep") or not is_instance_valid(speaker.get("rig")):
		return
	var guide := speaker.has("guide")
	if (guide and not lane_width.is_valid()) or speaker.has("duty"):
		return
	var rig: Node3D = speaker.rig
	var gap := (rig.global_position - visitor).slide(Vector3.UP)
	if gap.length_squared() >= .64:
		return
	var side := across.slide(Vector3.UP).normalized()
	if side.is_zero_approx():
		return
	var origin := rig.global_position
	var offset := side * (-1. if gap.dot(side) < 0. else 1.) * (1.1 if guide else 1.55)
	var obstacles: Array = speaker.get("obstacles", [])
	for turn: float in [0., PI, .55, -.55, PI + .55, PI - .55, 1.1, -1.1, PI + 1.1, PI - 1.1]:
		var travel := offset.rotated(Vector3.UP, turn) - gap
		if guide:
			var axis := Vector2(travel.x, travel.z).normalized()
			var width: float = lane_width.call(Vector2(origin.x, origin.z), axis)
			travel = travel.limit_length(minf(1.1, width))
		var spot := origin + travel
		if _sidestep_blocked(origin, spot, visitors):
			continue
		var blocked := false
		for area: Rect2 in obstacles:
			var wall := AABB(Vector3(area.position.x, origin.y - 1., area.position.y), Vector3(area.size.x, 2., area.size.y))
			if wall.has_point(spot) or (not wall.has_point(origin) and wall.intersects_segment(origin, spot) != null):
				blocked = true
				break
		if not blocked:
			speaker.sidestep = {"origin": origin, "travel": travel, "steps": ceilf(travel.length() / .4), "phase": 0.}
			return


static func _sidestep_blocked(at: Vector3, home: Vector3, visitors: Array[Rect2]) -> bool:
	var start := Vector2(at.x, at.z)
	var goal := Vector2(home.x, home.z)
	for box in visitors:
		var area := box.grow(.38)
		if area.has_point(goal):
			return true
		if area.has_point(start) and (start - box.get_center()).dot(goal - start) >= -.0001:
			continue
		var wall := AABB(Vector3(area.position.x, -1., area.position.y), Vector3(area.size.x, 2., area.size.y))
		if wall.intersects_segment(Vector3(at.x, 0., at.z), Vector3(home.x, 0., home.z)) != null:
			return true
	return false


func _step_aside(entry: Dictionary, dt: float, visitors: Array[Rect2]) -> bool:
	var move: Dictionary = entry.sidestep
	var rig: Node3D = entry.rig
	var hold := entry.has("speaking") or _sidestep_blocked(rig.global_position, move.origin, visitors)
	var end: float = move.steps if hold else 0.
	if move.phase == end:
		if end == 0.:
			entry.erase("sidestep")
		return false
	if entry.has("pivot"):
		return false
	var blocked := hold and _sidestep_blocked(rig.global_position, move.origin + move.travel, visitors)
	var step := minf(dt, .1) / .38
	if blocked or move.has("feet"):
		if is_equal_approx(move.phase, roundf(move.phase)) or entry.contact.swim:
			return false
		var target: float = snappedf(move.phase, .5) if blocked else move.phase
		move.feet = move_toward(move.get("feet", move.phase), target, step)
		if not blocked and move.feet == move.phase:
			move.erase("feet")
		return true
	move.phase = move_toward(move.phase, end, step)
	var fraction: float = move.phase / move.steps
	if entry.contact.swim:
		fraction = _courier_fraction(move.phase, move.steps, .45)
	var next: Vector3 = move.origin + move.travel * fraction
	next.y = rig.global_position.y
	rig.global_position = next
	return true


func _step_aside_feet(entry: Dictionary) -> void:
	_release_stance(entry)
	var bank := _prepare_legs(entry)
	var move: Dictionary = entry.sidestep
	var stride: Vector3 = entry.rig.global_basis.inverse() * move.travel / move.steps
	var phase := fmod(float(move.phase), 1.)
	var feet: float = move.get("feet", move.phase) - floorf(move.phase)
	var bend := sin(PI * feet) ** 2
	entry.body.position.y = -entry.contact.compression - .049 * bend
	for leg: CourierLeg in entry.legs:
		var delay := .5 if (leg.thigh.position.x < 0.) != (stride.x < 0.) else 0.
		var swing := clampf((feet - delay - .05) / .4, 0., 1.)
		var delta := stride * (smoothstep(0., 1., swing) - phase)
		var lift := sin(PI * swing) ** 2
		leg.place(delta.z, .069 * lift, 0., bank, 0., delta.x, 1. - lift)
	entry.turn_angle = 0.


func _receive(entry: Dictionary, point: Vector3, t: float, dt: float, visitors: Array[Rect2] = []) -> void:
	var rig: Node3D = entry.rig
	var body: Node3D = entry.body
	var start := rig.position
	_make_room(entry, visitors)
	var stepping := entry.has("sidestep") and _step_aside(entry, dt, visitors)
	var diff: Vector3 = point - rig.position
	var distance := diff.length_squared()
	var speaking: bool = entry.get("speaking", false)
	var attention := move_toward(float(entry.get("attention", 0.)), 1. if speaking else 0., dt * 2.5)
	entry.attention = attention
	var listen := smoothstep(0., 1., attention)
	entry.pause = entry.get("pause", 0.) + dt * listen
	var greeting := 0.
	if visitor_face.is_finite() and distance < 25.:
		greeting = 1. - smoothstep(4., 9., distance)
		if t - entry.greeted < 2.25:
			greeting = 1. - smoothstep(12., 25., distance)
	var glance := move_toward(float(entry.get("glance", 0.)), greeting, dt * 3.)
	if glance > 0.:
		entry.glance = glance
	else:
		entry.erase("glance")
	var gaze := maxf(listen, smoothstep(0., 1., glance))
	var pitch := 0.
	if entry.has("listener") or greeting > 0.:
		var face: Vector3 = entry.get("listener", visitor_face)
		var eyes: MeshInstance3D = entry.eyes
		var sight: Vector3 = face - eyes.to_global(eyes.get_aabb().get_center())
		diff = face - rig.position
		var local := rig.global_basis.inverse() * sight
		pitch = clampf(-atan2(local.y, maxf(.6, Vector2(local.x, local.z).length())), -.65, .51)
	var turn_range_squared := 144. if entry.has("talk_site") and not entry.has("guide") else 66.
	var yaw := atan2(diff.x, diff.z) if distance < turn_range_squared or speaking else .46 * sin(.57 * t)
	var offset := angle_difference(rig.rotation.y, yaw) if diff.x * diff.x + diff.z * diff.z > .06 else 0.
	var grounded := not body.has_node("Tail")
	if grounded and not stepping:
		_pivot(entry, offset, dt)
		if entry.has("pivot"):
			offset = angle_difference(rig.rotation.y, yaw)
	if not grounded:
		var pace := clampf(offset * 5., -3.3, 3.3)
		var rate := move_toward(float(entry.get("rate", 0.)), pace, 14. * dt)
		entry.rate = rate
		rig.rotation.y += rate * dt
		offset -= rate * dt
	var target := clampf(offset, -.65, .65)
	var look := lerpf(entry.get("look", 0.), target, 1. - exp(-dt * 10.))
	entry.look = look
	if grounded and (entry.has("stance") or entry.has("turn_angle")):
		Pose.planted_greeting(body, t)
	else:
		Pose.pose(rig, t, false, 0., false)
	_gesture(entry, t, listen, dt)
	var focus := maxf(listen, 1. - smoothstep(17., 66., distance))
	body.rotation.y += look * .36 * focus
	var head: Node3D = body.get_node("Cowl")
	head.rotation.y = lerp_angle(head.rotation.y, look - body.rotation.y, focus)
	if gaze > 0. or entry.has("inclination"):
		var previous := float(entry.get("inclination", 0.))
		var inclination := move_toward(previous, lerpf(previous, pitch, 1. - exp(-dt * 8.)), 3.6 * dt)
		head.rotation.x = lerp_angle(head.rotation.x, inclination - body.rotation.x, gaze)
		if gaze > 0.:
			entry.inclination = inclination
		else:
			entry.erase("inclination")
	if entry.has("reply_time"):
		var since := float(entry.reply_time) + dt
		head.rotation.x += Pose.reply_nod(since, entry.phase)
		Pose.reply_expression(entry.eyes, since, entry.phase)
		if since >= .9:
			entry.erase("reply_time")
		else:
			entry.reply_time = since
	if not grounded:
		_swim_turn(entry, entry.rate, dt)
		if stepping or entry.has("drift"):
			var travel := rig.basis.orthonormalized().transposed() * (rig.position - start)
			_swim_aside(entry, travel / maxf(.0001, dt), dt)
		return
	if stepping:
		_step_aside_feet(entry)
		return
	var arriving := not entry.has("stance") and not entry.has("turn_angle")
	if elevation.is_valid() and (arriving or entry.has("pivot")):
		rig.position.y = elevation.call(rig.position)
		var contact: Contact = entry.contact
		contact.slope(rig, elevation)
		contact.check_lanes(rig, body, elevation)
		if arriving and (contact.curved or contact.gradient.length_squared() > .0001):
			entry.turn_angle = 0.
	if entry.has("turn_angle"):
		_release_stance(entry)
		_pivot_feet(entry)
		return
	_plant_stance(entry, body)


func _plant_stance(entry: Dictionary, body: Node3D) -> void:
	if not entry.has("stance"):
		entry.stance = {}
		for side in ["L", "R"]:
			var thigh: Node3D = body.get_node("Thigh" + side)
			entry.stance[thigh] = thigh.transform
	var upright := body.transform.affine_inverse()
	for thigh in entry.stance:
		thigh.transform = upright * entry.stance[thigh]


func _pivot(entry: Dictionary, offset: float, dt: float, threshold := .72, duration := .72) -> void:
	var rig: Node3D = entry.rig
	if not entry.has("pivot") and absf(offset) > threshold:
		entry.pivot = 0.
		entry.start_yaw = rig.rotation.y
		entry.turn_angle = clampf(offset, -PI * .5, PI * .5)
	if entry.has("pivot"):
		entry.pivot = minf(1., entry.pivot + dt / duration)
		rig.rotation.y = entry.start_yaw + entry.turn_angle * smoothstep(0., 1., entry.pivot)


func _pivot_feet(entry: Dictionary) -> void:
	var pivot: float = entry.get("pivot", 1.)
	_place_steps(entry, 0., 0., pivot, smoothstep(0., 1., pivot), signf(entry.turn_angle), entry.turn_angle)
	if pivot >= 1.:
		entry.erase("pivot")


func _swim_aside(entry: Dictionary, velocity: Vector3, dt: float) -> void:
	var body: Node3D = entry.body
	var tail: Node3D = body.get_node("Tail")
	var fin: Node3D = tail.get_node("Fluke")
	var head: Node3D = body.get_node("Cowl")
	var target := Vector2(velocity.x, velocity.z).limit_length(1.)
	var drift: Vector2 = entry.get("drift", Vector2.ZERO)
	drift = drift.lerp(target, 1. - exp(-11. * dt))
	var drag := lerpf(entry.get("drag", 0.), drift.x, 1. - exp(-9. * dt))
	var wake := lerpf(entry.get("wake", 0.), drag, 1. - exp(-7. * dt))
	if target.is_zero_approx() and drift.length_squared() + drag * drag + wake * wake < .00001:
		entry.erase("drift")
		entry.erase("drag")
		entry.erase("wake")
		return
	entry.drift = drift
	entry.drag = drag
	entry.wake = wake
	body.rotation.z -= .12 * drift.x
	body.rotation.x += .135 * drift.y
	head.rotation.z += .09 * drift.x
	head.rotation.x -= .09 * drift.y
	tail.rotation.y += .31 * drag
	fin.rotation.y += .24 * wake


func _swim_turn(entry: Dictionary, rate: float, dt: float) -> void:
	var tail: Node3D = entry.body.get_node("Tail")
	var fin: Node3D = tail.get_node("Fluke")
	var sweep := lerpf(entry.get("sweep", 0.), -.115 * rate, 1. - exp(-dt * 8.))
	var trail := lerpf(entry.get("trail", 0.), .72 * sweep, 1. - exp(-dt * 6.))
	entry.sweep = sweep
	entry.trail = trail
	tail.rotation.y += sweep
	fin.rotation.y += trail


func _release_stance(entry: Dictionary) -> void:
	if not entry.has("stance"):
		return
	for thigh in entry.stance:
		thigh.transform = entry.stance[thigh]
	entry.erase("stance")


func _courier_fraction(time: float, duration: float, ramp: float) -> float:
	var edge := maxf(0., minf(time, duration - time))
	var u := minf(edge / ramp, 1.)
	var distance := maxf(0., edge - ramp) + ramp * u * u * u * (1. - .5 * u)
	var fraction := distance / (duration - ramp)
	return 1. - fraction if time > duration * .5 else fraction


func _courier_corner(origin: Vector2, refuge: Dictionary, visitors: Array[Rect2], facing: float, dt: float) -> Vector2:
	var goal: Vector2 = refuge.goal
	var stop := origin + goal
	var nearest := INF
	for box in visitors:
		var delta := stop.clamp(box.position, box.end) - stop
		if delta.dot(goal) >= 0.:
			nearest = minf(nearest, delta.length())
	var prior: float = refuge.get("approach", nearest)
	refuge.approach = nearest
	var closing := (prior - nearest) / maxf(dt, .0001) if is_finite(prior) and is_finite(nearest) else 0.
	if nearest >= .48 and (nearest >= 2.1 or closing < .45):
		return Vector2.ZERO
	var gap := Circle._clearance(stop, visitors)
	for side in [Vector2(-facing, 0.)] if goal.y else [Vector2.UP, Vector2.DOWN]:
		var offset: Vector2 = side * .84
		if _lane_width(stop, side) < .84 or _lane_width(origin, side) < .84:
			continue
		if _lane_width(origin + offset, goal.normalized()) < .84:
			continue
		if Circle._clearance(stop + offset * .5, visitors) < gap:
			continue
		if Circle._clearance(stop + offset, visitors) > maxf(.48, gap):
			return offset
	return Vector2.ZERO


func _courier_clearance(entry: Dictionary, visitors: Array[Rect2], facing: float, dt: float) -> void:
	var origin := Vector2(entry.home.x + 1.5 * facing, entry.home.z)
	var gap := Circle._clearance(origin, visitors)
	var prior: float = entry.get("endpoint_gap", gap)
	entry.endpoint_gap = gap
	var closing := (prior - gap) / maxf(dt, .0001) if is_finite(prior) and is_finite(gap) else 0.
	if not entry.has("refuge"):
		if gap >= .78 and (gap >= 1.44 or closing < .45):
			return
		var best := gap
		var offset := Vector2.ZERO
		for side in [Vector2.UP, Vector2.DOWN, Vector2(-facing, 0.)]:
			if _lane_width(origin, side) < .84:
				continue
			var goal: Vector2 = side * .84
			var middle := Circle._clearance(origin + goal * .5, visitors)
			var distance := Circle._clearance(origin + goal, visitors)
			if middle >= gap and distance > best:
				best = distance
				offset = goal
		if offset == Vector2.ZERO:
			return
		entry.refuge = {"goal": offset, "offset": Vector2.ZERO, "time": 0., "release": maxf(.96, gap + .14)}
		for leg in entry.get("legs", []):
			leg.planted = Vector3.INF
	var refuge: Dictionary = entry.refuge
	var previous: Vector2 = refuge.offset
	refuge.release = minf(refuge.release, maxf(.96, gap + .14))
	var hold: bool = gap < refuge.release
	if hold and refuge.time >= .92 and not refuge.has("corner") and visitors.size() > 1:
		var corner := _courier_corner(origin, refuge, visitors, facing, dt)
		if corner != Vector2.ZERO:
			refuge.corner = corner
			refuge.turn = 0.
	if refuge.has("corner") and refuge.turn < .92 and refuge.time == .92:
		hold = true
	refuge.time = move_toward(refuge.time, .92 if hold else 0., dt)
	var next: Vector2 = refuge.goal * _courier_fraction(refuge.time, .92, .20)
	if refuge.has("corner"):
		refuge.turn = move_toward(refuge.turn, .92 if refuge.time > 0. else 0., dt)
		next += refuge.corner * _courier_fraction(refuge.turn, .92, .20)
	refuge.offset = next
	entry.velocity = Vector3(next.x - previous.x, 0., next.y - previous.y) / maxf(dt, .0001)
	if next == Vector2.ZERO and entry.get("swing", -1) < 0:
		entry.erase("refuge")
		entry.erase("velocity")


func _courier_pass(entry: Dictionary, visitors: Array[Rect2], facing: float, elapsed: float, dt: float) -> float:
	var origin := Vector2(entry.rig.position.x, entry.home.z)
	var nearest := INF
	var across := 0.
	for box in visitors:
		if box.size != VISITOR_SIZE:
			continue
		var delta := box.get_center() - origin
		if delta.x * facing <= 0. or absf(delta.y) > box.size.y * .5 + .35:
			continue
		var front := box.get_center().x * facing - box.size.x * .5
		if front < nearest:
			nearest = front
			across = delta.y
	var prior: float = entry.get("oncoming", nearest)
	entry.oncoming = nearest
	var speed := (prior - nearest) / maxf(dt, .0001) if is_finite(prior) and is_finite(nearest) else 0.
	var closing := speed >= .6 and speed <= 10. and nearest - origin.x * facing <= .8 + speed * .52
	if not entry.has("refuge"):
		if not closing:
			return INF
		var stop := minf(maxf(2.999, elapsed), elapsed + .5 * COURIER_BRAKE * pow(entry.get("pace", 1.), 2))
		var end := Vector2(entry.home.x + facing * (_courier_fraction(stop, 3., COURIER_RAMP) - .5) * 3., origin.y)
		var side := Vector2.UP if across >= 0. else Vector2.DOWN
		for lane in [side, -side]:
			if _lane_width(origin, lane) < .84 or _lane_width(end, lane) < .84:
				continue
			var offset: Vector2 = lane * .84
			if Circle._clearance(end + offset, visitors) < .42:
				continue
			entry.refuge = {"goal": offset, "offset": Vector2.ZERO, "time": 0., "stop": stop}
			for leg in entry.get("legs", []):
				leg.planted = Vector3.INF
			break
		if not entry.has("refuge"):
			return INF
	var refuge: Dictionary = entry.refuge
	var previous: Vector2 = refuge.offset
	var hold := closing or Circle._clearance(origin, visitors) < .96
	refuge.time = move_toward(refuge.time, .62 if hold else 0., dt if hold else .60 * dt)
	refuge.offset = refuge.goal * _courier_fraction(refuge.time, .62, .14)
	entry.velocity = Vector3(0., 0., refuge.offset.y - previous.y) / maxf(dt, .0001)
	if refuge.time == 0. and entry.get("swing", -1) < 0:
		entry.erase("refuge")
		entry.erase("velocity")
	return refuge.stop


func _courier_route(entry: Dictionary, visitors: Array[Rect2], dt: float) -> float:
	var delta: float = dt * entry.cadence
	var route: float = entry.get("route", entry.phase)
	var elapsed := fmod(route, 5.5)
	var facing := 1. if route < 5.5 else -1.
	var stop := INF
	var nearest := INF
	var bearing := 0.
	if elapsed >= 3.:
		entry.erase("oncoming")
		_courier_clearance(entry, visitors, facing, dt)
		if entry.has("refuge"):
			stop = 5.499
	else:
		entry.erase("endpoint_gap")
		stop = _courier_pass(entry, visitors, facing, elapsed, dt)
		var traveled: float = (entry.rig.position.x - entry.home.x) * facing + 1.5
		for visitor in visitors:
			if absf(visitor.get_center().y - entry.home.z) >= .55 + visitor.size.y * .5:
				continue
			var center: float = (visitor.get_center().x - entry.home.x) * facing + 1.5
			var along := center - visitor.size.x * .5
			if center <= 0. or along >= 3.5 or (entry.has("route") and center <= traveled):
				continue
			var planted_step := floorf((along - .5) / .5 - .5) + .5
			var at := COURIER_RAMP * .5 + planted_step * (3. - COURIER_RAMP) / 6. if planted_step > 0. else 0.
			if entry.has("route") and elapsed > at + .00001:
				var remaining := maxf(0., along - traveled - .31)
				at = elapsed + remaining * (3. - COURIER_RAMP) / 3.
			if at < stop or (at == stop and along < nearest):
				stop = at
				nearest = along
				var across: float = (entry.home.z - visitor.get_center().y) * facing
				bearing = atan2(across, maxf(.45, center - traveled))
	if not entry.has("route") and elapsed > stop:
		route -= elapsed - stop
		elapsed = stop
	var limit := maxf(0., stop - elapsed)
	var pace := minf(1., sqrt(2. * limit / COURIER_BRAKE))
	pace = minf(pace, float(entry.get("pace", 1.)) + delta / COURIER_BRAKE)
	entry.pace = pace
	entry.yielding = limit < .25
	entry.look_target = 0.
	if entry.yielding:
		entry.look_target = clampf(bearing, -.84, .84) * (1. - smoothstep(0., .25, limit))
	return fmod(route + minf(limit, delta * pace), 11.)


func _courier(entry: Dictionary, t: float, dt: float, watch: int, visitors: Array[Rect2] = []) -> void:
	_release_stance(entry)
	var rig: Node3D = entry.rig
	# Fast mail collection at dawn, slower lamp inspections before the evening patrol.
	var cadence: float = [1.28, 1., .71, .83][watch]
	if report.get("weather") in ["Rain", "Ash", "Snow"]:
		cadence *= 1.18
	var elapsed := minf(.1, dt)
	cadence = move_toward(entry.get("cadence", cadence), cadence, 1.5 * elapsed)
	entry.cadence = cadence
	entry.route = _courier_route(entry, visitors, elapsed)
	var cycle: float = entry.route
	var returning := cycle >= 5.5
	var local_time := fmod(cycle, 5.5)
	var edge := maxf(0., minf(local_time, 3. - local_time))
	var support := smoothstep(0., COURIER_RAMP, edge)
	var weight := support * float(entry.pace)
	var stride := _courier_fraction(local_time, 3., COURIER_RAMP)
	var facing: float = -1.0 if returning else 1.0
	# The walk phase is tied to horizontal displacement. At either end,
	# face the shop and briefly check the dispatch bag before setting off.
	var last_x := rig.position.x
	rig.position.x = entry.home.x + facing * (stride - .5) * 3.0
	rig.position.z = entry.home.z
	if entry.has("refuge"):
		rig.position.x += entry.refuge.offset.x
		rig.position.z += entry.refuge.offset.y
		entry.velocity.x = (rig.position.x - last_x) / maxf(elapsed, .0001)
	var pivot := clampf(local_time - 3., 0., 1.) + clampf(local_time - 4.5, 0., 1.)
	var sweep := smoothstep(0., 1., pivot) + smoothstep(1., 2., pivot)
	rig.rotation.y = facing * PI * .5 * (1. + sweep)
	var swimmer: bool = entry.body.has_node("Tail")
	var phase := stride * 2. * TAU if swimmer else stride * 3. * TAU + PI
	Pose.traveler_pose(rig, t, phase, weight)
	if swimmer:
		var arc := fmod(pivot, 1.)
		_swim_turn(entry, facing * PI * 3. * arc * (1. - arc) * cadence, dt)
	elif entry.has("refuge"):
		_shift_feet(entry, elapsed)
	else:
		_place_steps(entry, stride * 6., support, pivot, sweep, facing)
	var check := smoothstep(3.72, 4.16, local_time) * (1.0 - smoothstep(4.34, 4.78, local_time))
	var head: Node3D = entry.body.get_node("Cowl")
	head.rotation.y = 0.
	_shift(entry, t, watch, check, dt)
	var lead := sin(PI * pivot)
	entry.look_yaw = lerpf(entry.get("look_yaw", 0.), entry.look_target * .72, 1. - exp(-5. * elapsed))
	head.rotation.y += facing * .42 * lead * lead + entry.look_yaw


func _prepare_legs(entry: Dictionary) -> Basis:
	var body: Node3D = entry.body
	if not entry.has("legs"):
		entry.legs = [CourierLeg.new(), CourierLeg.new()]
		for i in 2:
			entry.legs[i].fit(body, "L" if i == 0 else "R")
	var rig: Node3D = entry.rig
	var contact: Contact = entry.contact
	if elevation.is_valid():
		rig.position.y = elevation.call(rig.position)
	var bank := contact.slope(rig, elevation)
	contact.check_lanes(rig, body, elevation)
	for leg: CourierLeg in entry.legs:
		leg.ground = elevation if contact.curved else Callable()
	return bank


func _place_steps(entry: Dictionary, steps: float, weight: float, pivot: float, sweep: float, facing: float, turn_angle := 0., extension := 1., swing_span := .5, step_length := .5) -> void:
	var body: Node3D = entry.body
	var rig: Node3D = entry.rig
	var bank := _prepare_legs(entry)
	var unit: float = step_length / rig.scale.z
	var spread := sin(PI * steps) * extension
	if step_length > .5:
		spread *= .90
	var bend := sin(PI * pivot)
	if turn_angle == 0. and facing != 0.:
		body.rotation = Vector3(0., -body.rotation.y + facing * .09 * bend * bend, 0.)
	else:
		body.rotation.z = 0.
	var courier := entry.has("pace")
	if courier or step_length > .5:
		var hip: Vector3 = entry.legs[1].thigh.position
		var shift := .29 if courier else (.14 if step_length > 1. else .23)
		var transfer := hip.x * shift * cos(PI * steps) * weight
		var lean := transfer * .88
		var head: Node3D = body.get_node("Cowl")
		body.position.x = transfer + hip.y * sin(lean)
		if entry.has("departure"):
			body.rotation.z += lean
			head.rotation.z -= lean
		else:
			body.rotation.z = lean
			head.rotation.z = -lean
	var clearance := absf(bank.x.y) * .18 + absf(bank.z.y) * unit * .5 * spread * spread
	var crouch := .062 if step_length > 1. else .029
	var drop := .15
	if courier:
		var leg: CourierLeg = entry.legs[0]
		clearance += leg.thigh.position.y + leg.shin.position.y - leg.reach - CourierLeg.SOLE_HEIGHT
		crouch = .036
		drop = .185
	if entry.has("round_offset"):
		crouch += .034 * smoothstep(0., .3, entry.round_offset.length())
	if entry.has("settle"):
		var support := 1. - smoothstep(.12, .24, entry.settle)
		weight = maxf(weight, support)
		spread = maxf(absf(spread), .90 * absf(sin(PI * steps)) * support)
	body.position.y = -(crouch * weight + entry.contact.compression + drop * unit * unit * spread * spread + clearance + .022 * bend * bend)
	if entry.has("brake"):
		var hold := 1. - smoothstep(0., 1., pivot)
		body.position = body.position.lerp(entry.brake.hips, hold)
		body.rotation = body.rotation.lerp(entry.brake.rotation, hold)
	for i in 2:
		var leg: CourierLeg = entry.legs[i]
		if turn_angle != 0. or (pivot > 0. and pivot < 2.):
			var inside := 1 if facing > 0. else 0
			var delay := 0. if i == inside else .5
			var swing := clampf((fmod(pivot, 1.) - delay) * 2., 0., 1.)
			var angle := floorf(pivot) + smoothstep(0., 1., swing)
			var lift := sin(PI * swing)
			var arc_angle := turn_angle if turn_angle != 0. else facing * PI * .5
			var support := smoothstep(.01, .10, Vector2(bank.x.y, bank.z.y).length()) if entry.has("turn_angle") else 0.
			if courier or leg.ground.is_valid():
				support = 1.
			var stride := Vector3(0., .032 * lift * lift, 0.)
			var turn := Vector2((angle - sweep) * arc_angle, 0.)
			if entry.has("brake") and pivot < 1.:
				var hold := 1. - smoothstep(0., 1., swing)
				var foot: Vector3 = entry.brake.feet[i]
				foot.y *= 1. - smoothstep(0., .25, pivot)
				stride += foot * hold
				turn += entry.brake.turns[i] * hold
			leg.place(stride.x, stride.y, stride.z, bank, turn.x, turn.y, support * (1. - lift * lift))
			continue
		var center := 2. * floorf((steps - i + 1.) * .5) + i
		var start := maxf(0., center - swing_span)
		var finish := minf(6., center + swing_span)
		var swing := clampf((steps - start) / (finish - start), 0., 1.)
		var target := lerpf(maxf(0., center - 1.), minf(6., center + 1.), smoothstep(0., 1., swing))
		var arc := sin(PI * swing)
		var amplitude := .32 if center == 0. or center == 6. else extension
		var offset := (target - steps) * unit * extension
		amplitude *= float(entry.get("pace", 1.))
		var lift := .047 * arc * arc * amplitude
		var pitch := .12 * sin(TAU * swing) * arc * amplitude
		if step_length > .5 and (weight > .001 or entry.has("settle")):
			leg.run_step(rig, 1. - absf(steps - center), offset, lift, pitch, bank, entry.get("settle", -1.), entry.get("destination", rig.position), swing_span)
		else:
			var contact := 1. - arc * arc if courier else 0.
			leg.place(offset, lift, pitch, bank, 0., 0., contact)


func reset_escort(entry: Dictionary) -> void:
	_release_stance(entry)
	for key in [
		"turn_angle", "pivot", "start_yaw", "reversal", "brake", "launch", "last_report", "report_age",
		"velocity", "rate", "stride", "settle", "destination", "departure", "sidestep",
		"round_center", "round_direction", "round_offset", "round_idle", "lane_origin", "lane_width"
	]:
		entry.erase(key)
	for leg in entry.get("legs", []):
		leg.thigh.rotation = Vector3.ZERO
		leg.planted = Vector3.INF
		leg.reset_bone_poses()
		leg.correction = Transform3D.IDENTITY
	entry.body.position.x = 0.


func _depart(entry: Dictionary) -> void:
	var arm: Node3D = entry.body.get_node("GloveR")
	var wrist: Node3D = arm.get_node("WristR")
	entry.departure = {
		"elapsed": 0., "arm": arm.quaternion, "wrist": wrist.quaternion,
		"palm": entry.hand.quaternion, "open": entry.hand.get_blend_shape_value(0),
		"curl": entry.hand.get_blend_shape_value(1), "gaze": entry.eyes.get_blend_shape_value(1),
		"lean": entry.body.rotation.z, "tilt": entry.body.get_node("Cowl").rotation.z,
		"pitch": entry.body.get_node("Cowl").rotation.x,
	}
	_end_greeting(entry)
	entry.erase("attention")
	entry.erase("inclination")
	entry.stride = 0.


func _rescue(entry: Dictionary, player: Vector3, t: float, dt: float, visitors: Array[Rect2] = []) -> void:
	var rig: Node3D = entry.rig
	var at: Vector3 = entry.rescue_target
	if not at.is_finite() or at.distance_squared_to(player) >= 450.:
		rig.hide()
		return
	at.y = rig.position.y
	var nearby := rig.position.distance_squared_to(at) < 100.
	var appearing := not rig.visible or (not entry.has("stride") and not nearby)
	if appearing or not entry.has("stride"):
		reset_escort(entry)
		_depart(entry)
		rig.show()
	var report_at := Vector2(at.x, at.z)
	if not appearing and nearby:
		entry.last_report = report_at
	if visitors or entry.has("round_offset"):
		if not appearing and nearby:
			var previous: Vector2 = entry.get("round_center", Vector2(rig.position.x, rig.position.z))
			var center := previous if entry.has("reversal") else previous.move_toward(report_at, GUIDE_CATCHUP_SPEED * dt)
			at = Vector3(center.x, at.y, center.y)
		at += _passing_offset(entry, at, visitors, dt, appearing)
	if appearing:
		rig.position = at
	_pursue(entry, {"x": report_at.x, "z": report_at.y}, at, player, t, dt, true)


func _escort(entry: Dictionary, player: Vector3, t: float, dt: float, visitors: Array[Rect2] = []) -> bool:
	var guide: Dictionary = fellow.escort(entry.guide)
	if fellow.waiting(entry.guide):
		entry.talk_site = entry.guide
		if Vector2(guide.x - entry.home.x, guide.z - entry.home.z).length_squared() < .000001:
			guide = {}
	else:
		entry.erase("talk_site")
	var rig: Node3D = entry.rig
	if not guide and not entry.has("stride"):
		return false
	if not guide and rig.visible and fellow.completed(entry.guide):
		var home := Vector3(entry.home.x, rig.position.y, entry.home.z)
		var speed: float = entry.get("velocity", Vector3.ZERO).length()
		if rig.position.distance_squared_to(home) > .000001 or speed > .009 or entry.has("pivot"):
			_pursue(entry, {}, home, player, t, dt, true)
			return true
	if entry.has("talk_site") and guide and entry.has("stride") and not entry.has("reversal"):
		var stop := Vector3(guide.x, rig.position.y, guide.z)
		var speed: float = entry.get("velocity", Vector3.ZERO).length()
		var anchor := to_local(entry.sidestep.origin) if entry.has("sidestep") else rig.position
		if Vector2(anchor.x - stop.x, anchor.z - stop.z).length_squared() < .000001 and speed < .009:
			rig.visible = stop.distance_squared_to(player) < 450.
			if rig.visible:
				_receive(entry, player, t + entry.phase, dt, visitors)
			entry.velocity = Vector3.ZERO
			entry.resting_guide = true
			return true
	var departing := entry.erase("resting_guide")
	if not guide or not entry.has("stride") or departing:
		reset_escort(entry)
		if not guide:
			rig.position = entry.home
			return false
		_depart(entry)
	var at := Vector3(guide.x, rig.position.y, guide.z)
	rig.visible = at.distance_squared_to(player) < 450.
	if rig.visible:
		if not entry.has("talk_site") and not fellow.completed(entry.guide) and (visitors or entry.has("round_offset")):
			at += _passing_offset(entry, at, visitors, dt).limit_length(1.1)
		_pursue(entry, guide, at, player, t, dt, true)
	return true


func _lane_width(center: Vector2, side: Vector2) -> float:
	if _paths.is_empty():
		return PASSING_LIMIT
	var width := 0.
	for i in 19:
		var point := center + side * (.15 * (i + 1))
		var supported := false
		for path in _paths:
			if path.has_point(point):
				supported = true
				break
		if not supported:
			break
		for block in _blocks:
			if block.has_point(point):
				return width
		width = .15 * (i + 1)
	return width


func _passing_width(center: Vector2, side: Vector2, forward: Vector2) -> float:
	var width := _lane_width(center, side)
	for step in 3:
		var ahead := center + forward * (1.25 * (step + 1))
		width = minf(width, _lane_width(ahead, side))
	return width


func _passing_offset(entry: Dictionary, at: Vector3, visitors: Array[Rect2], dt: float, appearing := false) -> Vector3:
	var center := Vector2(at.x, at.z)
	var travel: Vector2 = center - entry.get("round_center", center)
	entry.round_center = center
	if travel.length_squared() >= 9.:
		entry.erase("round_offset")
		entry.erase("round_direction")
	elif travel.length_squared() > .00001:
		entry.round_direction = travel.normalized()
		entry.round_idle = 0.
	else:
		entry.round_idle = entry.get("round_idle", 0.) + dt
	var rescue := entry.has("rescue_target")
	var clearance := .72 if rescue else .55
	if not entry.has("round_direction"):
		if not rescue or Circle._clearance(center, visitors) >= clearance:
			return Vector3.ZERO
		entry.round_direction = Vector2.RIGHT
		entry.round_idle = 1.
	var forward: Vector2 = entry.round_direction
	var right := forward.orthogonal()
	var current: Vector2 = entry.get("round_offset", Vector2.ZERO)
	if entry.round_idle > .3 and current.length_squared() < .00001 and not rescue:
		entry.erase("round_direction")
		entry.erase("round_offset")
		return Vector3.ZERO
	var left_gap := 0.
	var right_gap := 0.
	var left_cost := 0.
	var right_cost := 0.
	var blocked := false
	var hold_distance := 1.4 if entry.has("guide") else clearance
	for box in visitors:
		var relative := box.get_center() - center
		var distance := absf(relative.dot(forward)) - .5 * box.size.dot(forward.abs())
		if distance >= 5.8:
			continue
		var side := relative.dot(right)
		var width := .5 * box.size.dot(right.abs()) + clearance
		if absf(side) < width and (entry.round_idle <= .3 or distance < hold_distance):
			blocked = true
		var ahead := relative.dot(forward) > 0.
		var weight := 1. - smoothstep(1.4 if rescue else .85, 5.6 if rescue and ahead else 4.4 if ahead else 3.65, distance)
		if side + width > 0. and side - width < PASSING_LIMIT:
			right_cost = maxf(right_cost, side + width)
			right_gap = maxf(right_gap, (side + width) * weight)
		if side - width < 0. and side + width > -PASSING_LIMIT:
			left_cost = maxf(left_cost, width - side)
			left_gap = maxf(left_gap, (width - side) * weight)
	if blocked and not _paths.is_empty() and entry.get("lane_origin") != center:
		entry.lane_origin = center
		entry.lane_width = Vector2(_passing_width(center, -right, forward), _passing_width(center, right, forward))
	var lane: Vector2 = entry.get("lane_width", Vector2.ONE * PASSING_LIMIT)
	var target := Vector2.ZERO
	if blocked and entry.round_idle > .3 and not rescue:
		target = current
	elif blocked:
		var lateral := current.dot(right)
		var pass_right := lateral > 0. if absf(lateral) > .1 else right_cost < left_cost
		if absf(lateral) <= .1 and (right_cost > lane.y or left_cost > lane.x):
			pass_right = lane.y - right_cost > lane.x - left_cost
		target = right * clampf(right_gap if pass_right else -left_gap, -lane.x, lane.y)
	if appearing:
		current = target
	else:
		current += ((target - current) * (1. - exp(-dt * 8.))).limit_length(dt * 2.75)
	if not _paths.is_empty() and current.length_squared() > .00001:
		current = current.limit_length(_lane_width(center, current.normalized()))
	entry.round_offset = current
	return Vector3(current.x, 0., current.y)


func _round(entry: Dictionary, player: Vector3, t: float, dt: float, visitors: Array[Rect2] = []) -> void:
	var rig: Node3D = entry.rig
	if entry.duty != report.get("place", "") or not report.has("instructor"):
		rig.hide()
		return
	var guide: Dictionary = report.instructor
	var at := Vector3(guide.x, rig.position.y, guide.z)
	var distance := at.distance_squared_to(player)
	if distance >= 450.:
		rig.hide()
		return
	if not rig.visible or not entry.has("round_center"):
		if guide.has("travel"):
			rig.rotation.y = atan2(guide.travel.x, guide.travel.z)
		entry.erase("round_center")
		entry.erase("round_offset")
		entry.erase("round_direction")
	var tag: Label3D = entry.nameplate
	tag.visible = guide.active or (distance < (32. if guide.can else 14.) and guide.result == 0)
	if tag.visible:
		tag.text = str(guide.name).get_slice(" ", 0) + "  ·  Train" if guide.can else guide.name
		captions.append(tag)
	_pursue(entry, guide, at + _passing_offset(entry, at, visitors, dt), player, t, dt, false)
	rig.show()


func _pursue(entry: Dictionary, guide: Dictionary, at: Vector3, player: Vector3, t: float, dt: float, escorting: bool) -> void:
	var rig: Node3D = entry.rig
	var change := at - rig.position
	var velocity: Vector3 = entry.get("velocity", Vector3.ZERO)
	var relocated := (not escorting and not rig.visible) or change.length_squared() >= 9.
	if escorting:
		var reported_position := Vector2(guide.x, guide.z) if guide else Vector2(at.x, at.z)
		var age := minf(1., float(entry.get("report_age", 0.)) + dt)
		if entry.has("last_report"):
			var displacement := reported_position.distance_to(entry.last_report)
			relocated = relocated and displacement >= maxf(3., GUIDE_CATCHUP_SPEED * age)
			if displacement > 0.:
				age = 0.
		entry.report_age = age
		entry.last_report = reported_position
	if relocated:
		for leg in entry.get("legs", []):
			leg.planted = Vector3.INF
		entry.erase("settle")
		entry.erase("reversal")
		entry.erase("brake")
		entry.erase("launch")
		entry.erase("pivot")
		entry.erase("turn_angle")
		rig.position = at
		change = Vector3.ZERO
		velocity = Vector3.ZERO
	var previous_speed := velocity.length()
	var response := 12. if escorting else 17.
	var decay := exp(-response * dt)
	var pursuit := change.limit_length(1.06) if escorting else change
	var drive := velocity - pursuit * response
	var step := pursuit * (1. - decay) + drive * dt * decay
	velocity = (velocity - drive * (response * dt)) * decay
	var facing := rig.rotation.y
	var swimmer: bool = entry.body.has_node("Tail")
	if not escorting:
		step = step.limit_length(3. * dt)
		velocity = velocity.limit_length(3.)
	elif swimmer:
		var max_glide := 5.8
		step = step.limit_length(max_glide * dt)
		velocity = velocity.limit_length(max_glide)
	var backing := step.dot(rig.basis.z) < 0. or velocity.dot(rig.basis.z) < 0.
	if escorting and not entry.has("reversal") and backing and change.length_squared() > .01:
		var angle := angle_difference(facing, atan2(change.x, change.z))
		if absf(angle) > PI * .5:
			if entry.has("legs"):
				entry.brake = {
					"hips": entry.body.position, "rotation": entry.body.rotation,
					"feet": [entry.legs[0].stride_pose, entry.legs[1].stride_pose],
					"turns": [entry.legs[0].stride_turn, entry.legs[1].stride_turn],
				}
			entry.start_yaw = facing
			entry.reversal = clampf(angle, -PI * .8, PI * .8)
			entry.pivot = 0.
			entry.erase("settle")
	if entry.has("reversal"):
		velocity = Vector3.ZERO
		step = Vector3.ZERO
	rig.position += step
	entry.velocity = velocity
	var speed := velocity.length()
	var weight := smoothstep(.03, 1.65, speed)
	if entry.has("launch"):
		entry.launch += dt
		weight *= smoothstep(0., GUIDE_LAUNCH, entry.launch)
		if entry.launch >= GUIDE_LAUNCH:
			entry.erase("launch")
	var step_length := 1.14 if escorting else (.5 if swimmer else .8)
	var passing := smoothstep(0., .35, entry.get("round_offset", Vector2.ZERO).length())
	if not swimmer and not escorting:
		step_length -= .055 * passing
	entry.stride = fmod(entry.stride + step.length() / step_length, 2.)
	if not swimmer:
		var threshold := 1.65 if escorting else 1.2
		if speed >= threshold or speed > previous_speed + .02:
			if entry.erase("settle"):
				for leg in entry.get("legs", []):
					leg.planted = Vector3.INF
		elif previous_speed >= threshold and change.length_squared() < .09 and not entry.has("reversal"):
			entry.settle = 0.
			if not escorting and entry.has("legs"):
				var trailing := roundi(entry.stride) % 2
				if entry.legs[1 - trailing].planted.is_finite():
					entry.legs[trailing].planted = Vector3.INF
		if entry.has("settle"):
			entry.destination = at
			entry.settle = minf(.25, entry.settle + dt)
	var moving := speed > (.009 if escorting else .1)
	var yaw := rig.rotation.y
	if moving:
		yaw = atan2(velocity.x, velocity.z)
		if passing > 0.:
			yaw = lerp_angle(rig.rotation.y, yaw, 1. - passing * exp(-dt * 10.))
	elif guide.has("heading"):
		yaw = atan2(guide.heading.x, guide.heading.z)
	elif not guide.has("travel") and change.length_squared() < .0001:
		var turn := player - at
		yaw = atan2(turn.x, turn.z) if at.distance_squared_to(player) < 20. else PI
	var offset := angle_difference(rig.rotation.y, yaw)
	if entry.has("reversal"):
		entry.pivot = minf(1., entry.pivot + dt / .36)
		yaw = entry.start_yaw + entry.reversal
		rig.rotation.y = entry.start_yaw + entry.reversal * entry.pivot
	elif swimmer or moving:
		rig.rotation.y += clampf(offset, -3.8 * dt, 3.8 * dt)
		entry.erase("pivot")
		entry.erase("turn_angle")
	else:
		_pivot(entry, offset, dt, .01 if guide.has("heading") else .72)
	entry.body.position.x = 0.
	entry.body.get_node("Cowl").rotation.z = 0.
	Pose.traveler_pose(rig, t, entry.stride * PI + PI, weight)
	if entry.has("departure"):
		_lower_arm(entry, dt)
	if swimmer:
		_swim_turn(entry, angle_difference(facing, rig.rotation.y) / dt, dt)
	elif entry.has("pivot"):
		for leg in entry.get("legs", []):
			leg.planted = Vector3.INF
		if entry.has("reversal"):
			var sweep: float = 2. * entry.pivot
			_place_steps(entry, 0., 0., sweep, sweep, signf(entry.reversal), entry.reversal * .5)
		else:
			_pivot_feet(entry)
	else:
		_place_steps(entry, entry.stride + 2., weight, 0., 0., 1., 0., weight, .64 if escorting else .41, step_length)
	if entry.has("reversal") and entry.pivot >= 1.:
		if not swimmer:
			entry.stride = 0. if entry.reversal > 0. else 1.
			entry.launch = 0.
			entry.erase("brake")
		entry.erase("reversal")
		entry.erase("pivot")
	var check := (1. - weight) * smoothstep(-.6, .9, sin(t * 1.5))
	var head: Node3D = entry.body.get_node("Cowl")
	head.rotation.y = 0.
	if not escorting:
		_shift(entry, t, int(report.watch), check, dt)
	var look := clampf(angle_difference(rig.rotation.y, yaw), -.45, .45)
	entry.look = lerpf(entry.get("look", 0.), look, 1. - exp(-dt * 10.))
	head.rotation.y += entry.look


func _lower_arm(entry: Dictionary, dt: float) -> void:
	var pose: Dictionary = entry.departure
	pose.elapsed += dt
	var amount := smoothstep(0., .32, pose.elapsed)
	var arm: Node3D = entry.body.get_node("GloveR")
	var wrist: Node3D = arm.get_node("WristR")
	arm.quaternion = pose.arm.slerp(Quaternion(Vector3.RIGHT, arm.rotation.x), amount)
	wrist.quaternion = pose.wrist.slerp(Quaternion(Vector3.RIGHT, wrist.rotation.x), amount)
	entry.hand.quaternion = pose.palm.slerp(Quaternion.IDENTITY, amount)
	entry.hand.set_blend_shape_value(0, pose.open * (1. - amount))
	entry.hand.set_blend_shape_value(1, pose.curl * (1. - amount))
	entry.eyes.set_blend_shape_value(1, pose.gaze * (1. - amount))
	entry.body.rotation.z = pose.lean * (1. - amount)
	var head: Node3D = entry.body.get_node("Cowl")
	head.rotation.z = pose.tilt * (1. - amount)
	head.rotation.x = lerp_angle(pose.pitch, head.rotation.x, amount)
	if amount >= 1.:
		entry.erase("departure")


func _shift(entry: Dictionary, t: float, watch: int, check: float, dt: float) -> void:
	var body: Node3D = entry.body
	var carried: MeshInstance3D = entry.prop
	var light: OmniLight3D = carried.get_child(0)
	var elapsed := minf(.1, dt)
	var target := float(watch >= 2)
	var phase := move_toward(entry.get("lantern", target), target, elapsed / .96)
	entry.lantern = phase
	var dawn := float(watch == 0)
	var dusk := float(watch == 2)
	entry.mail = move_toward(entry.get("mail", dawn), dawn, elapsed * 2.)
	entry.patrol = move_toward(entry.get("patrol", dusk), dusk, elapsed * 2.)
	var reading := smoothstep(0., 1., entry.mail)
	var patrol := smoothstep(0., 1., entry.patrol)
	var lamp := smoothstep(.5, 1., phase)
	var scroll := 1. - smoothstep(0., .5, phase)
	var stow := 1. - lamp - scroll
	var night := phase >= .5
	if light.visible != night:
		carried.mesh = _mesh_cache.WardenWork if night else entry.get("day_tool", _mesh_cache.CourierWork)
		light.visible = night
	light.light_energy = lamp * (1.54 + sin(t * 8.) * .14 + check * .81)
	var arm: Node3D = body.get_node("GloveL")
	var wrist: Node3D = arm.get_node("WristL")
	var head: Node3D = body.get_node("Cowl")
	var letter := reading * scroll * check
	var ledger := (1. - reading) * scroll * check
	body.get_node("GloveR").rotation.x -= 1.52 * letter
	body.get_node("GloveR/WristR").rotation.x -= .62 * letter
	var raise_arm := .386 + (.33 + .41 * patrol) * check
	var bend_wrist := .584 + .56 * check
	arm.rotation.x = arm.rotation.x * scroll + .14 * stow - raise_arm * lamp
	arm.rotation.z = .16 * ledger - .21 * lamp - .09 * stow
	wrist.rotation.x = wrist.rotation.x * scroll - .79 * letter - .83 * ledger - .48 * stow - bend_wrist * lamp
	carried.rotation.x = .34 * letter + .34 * stow + (raise_arm + bend_wrist + .143 * sin(t * 4.)) * lamp
	head.rotation.y = .61 * sin(t) * check * lamp - .35 * ledger
	head.rotation.x += .48 * ledger - .26 * check * lamp + .18 * stow


func _gesture(entry: Dictionary, t: float, listen := 0., dt := 0.) -> void:
	var body: Node3D = entry.body
	var head: Node3D = body.get_node(^"Cowl")
	var arm: Node3D = body.get_node(^"GloveR")
	var wrist: MeshInstance3D = arm.get_node(^"WristR")
	var elapsed: float = t - entry.greeted
	var wave := smoothstep(.12, .62, elapsed) * (1.0 - smoothstep(1.56, 2.25, elapsed))
	wave *= 1. - listen
	if entry.has("withdraw"):
		wave *= 1. - smoothstep(0., .46, t - entry.withdraw)
	head.rotation.y = .14 * sin(1.3 * t)
	var task := t - float(entry.get("pause", 0.))
	var work := smoothstep(-.65, .65, sin(task * .76)) * (1. - wave) * (1. - listen)
	var captive: bool = entry.get("captive", false)
	if captive:
		work = 0.
	if entry.role != "Warden":
		var target := 1. if report.get("watch") == 3 else 0.
		var duration := .76 + .1 * sin(entry.phase)
		entry.rest = move_toward(entry.get("rest", target), target, dt / duration)
		var rest := smoothstep(0., 1., entry.rest)
		work *= lerpf(1., .19, rest)
		head.rotation.x += .24 * rest * (1. - wave) * (1. - listen)
	var left: Node3D = body.get_node(^"GloveL")
	var fore: Node3D = left.get_node(^"WristL")
	var item: Node3D = entry.prop
	var turn := sin(3.7 * task)
	var settle := sin(1.67 * t + entry.phase) * (1. - wave)
	body.rotation.y = settle * .058 - .092 * work
	body.rotation.z = .022 * settle
	head.rotation.z = .037 * turn * work - body.rotation.z
	head.rotation.y += .12 * turn * work
	left.rotation = Vector3(-.11 - .27 * work, 0., -.11)
	fore.rotation = Vector3(-.5 - .62 * work, .46 * work, .1)
	arm.rotation.y = -.61 * work
	head.rotation.x += .27 * work
	head.rotation.y -= .31 * work
	entry.eyes.set_blend_shape_value(1, .56 * work)
	item.rotation.x = -(fore.rotation.x + left.rotation.x)
	match entry.role:
		"Miner":
			# Roll a loose crystal and inspect its facets against the light.
			fore.rotation.x -= .20 * work
			item.rotation.y = turn * .64 * work
			arm.rotation.x = -.36 * work
			wrist.rotation.x -= work * (1.05 + .29 * turn)
		"Weaver":
			# Turn a spool while measuring out the next length.
			item.rotation.y = wrapf(item.rotation.y + work * 2.4 * minf(dt, .1), -PI, PI)
			arm.rotation.x = -.34 * work
			arm.rotation.y -= turn * .42 * work
			wrist.rotation.x -= work * (.97 + .23 * turn)
		"Trader":
			# Balance the ledger on the open palm.
			fore.set_blend_shape_value(0, .74)
			item.position = Vector3(.039, -.351, .177)
			if item.mesh == _mesh_cache.ProduceWork:
				item.position += Vector3(-.062, .083, .032)
				item.rotation.x -= .035 * turn
			else:
				item.rotation.x -= .36
			arm.rotation.x = -.26 * work
			wrist.rotation.x -= work * (1.08 + .14 * turn)
		"Hermit":
			fore.rotation.x -= .21 * work
			item.rotation.z = .24 * turn
			arm.rotation.x = -.25 * work
			wrist.rotation.x -= work * 1.26
		"Courier":
			# Look up the road while steadying the pack strap.
			head.rotation.y += .84 * work
			head.rotation.x -= .47 * work
			arm.rotation.x = -.18 * work
			arm.rotation.y = -1.14 * work
			wrist.rotation.x -= 1.43 * work
			item.rotation.z = .09 * turn
		"Warden":
			# Lantern raised just above the belt. Free arm balances
			# the weight instead of pointing at the approaching player.
			left.rotation.x -= .22 * work
			fore.rotation.y = -.09
			head.rotation.y += .86 * work + .33 * settle
			head.rotation.x -= .35 * work
			arm.rotation.x = .14 * work
			wrist.rotation.x -= .28 * work
			item.rotation.x += .22 * work
			item.rotation.z = .078 * turn
	if captive:
		var reach := wave * (.91 + .09 * sin(elapsed * 7.))
		body.rotation.z += .085 * (1. - reach)
		head.rotation.x += .17 * (1. - wave)
		arm.rotation = Vector3(-.36 - 1.15 * reach, -.12, .14)
		wrist.rotation = Vector3(-1.24 + .72 * reach, 0., -.13)
		entry.hand.basis = Basis(FOREARM.normalized(), .92 * reach)
		entry.hand.set_blend_shape_value(0, .94 * reach)
		entry.hand.set_blend_shape_value(1, .78 * (1. - reach))
		return
	# Uncurl the fingers and bring the palm outside the cheek rather
	# than through the plane of the hat brim. Wave from the elbow.
	entry.hand.basis = Basis(FOREARM.normalized(), 1.32 * wave)
	entry.hand.set_blend_shape_value(0, .96 * wave)
	entry.hand.set_blend_shape_value(1, (.62 - .38 * work) * (1. - wave))
	arm.rotation.z = .56 * wave
	arm.rotation.x -= wave * 1.37
	wrist.rotation.x -= wave * 1.32
	wrist.rotation.z = wave * .29 * sin(elapsed * 9.6)
	head.rotation.x += wave * .11 * sin(elapsed * 6.2)


func unload(id: String) -> void:
	_wildlife.unload(id)
	_critters.unload(id)
	for i in range(locals.size() - 1, -1, -1):
		if locals[i].origin == id:
			locals[i].rig.queue_free()
			locals.remove_at(i)
