extends Node3D
## Local ambience only. Named residents use the exact authoritative site coordinates.
## Scene instances share the same ancestry geometry as party models.
const Circle := preload("res://street_circle.gd")
const Pose = preload("res://pose.gd")
const SHADOW = preload("res://contact.gdshader")
const SIZE := {
	"brin": Vector3(1.16, 0.81, 1.14),
	"sol": Vector3(1.41, 1.19, 1.33),
	"fenn": Vector3(0.96, 0.99, 1.01),
	"oren": Vector3(1.07, 1.06, 1.07)
}
const FIT := preload("res://headwear.gd").FIT
const CIVIC := preload("res://assets/civic.glb")
const CUTS := {
	"Trader": "021012",
	"Courier": "110210",
	"Weaver": "012332",
	"Hermit": "032040",
	"Miner": "222010",
	"Warden": "010233"
}
var elevation: Callable
var fellow := preload("res://field_fellow.gd").new()
var locals: Array[Dictionary] = []
var report: Dictionary = {}
var circles: Dictionary = {}
var habitats: Dictionary = {}
var _critters := preload("res://hedgerow.gd").new()
var _wildlife := preload("res://plaza_fauna.gd").new()
var _paint := StandardMaterial3D.new()
var _mesh_cache: Dictionary = {}
var _shadow := ShaderMaterial.new()


func _ready() -> void:
	_shadow.shader = SHADOW
	_paint.vertex_color_use_as_albedo = true
	_paint.roughness = .88
	_paint.cull_mode = BaseMaterial3D.CULL_DISABLED
	_paint.albedo_texture = preload("res://assets/hero_Handworked cloth.png")
	var wardrobe := CIVIC.instantiate()
	for part: MeshInstance3D in wardrobe.get_children():
		_mesh_cache[str(part.name)] = part.mesh
	wardrobe.free()
	add_child(fellow)
	add_child(_wildlife)
	add_child(_critters)


func configure(world: Dictionary) -> void:
	circles = world.almanac.circles
	habitats = world.almanac.places
	for site in world.sites:
		if site.id == "camp":
			var square := Vector2(site.x, site.z)
			_critters.populate("", square, habitats.vale.model)
			_circle("vale", square)
			_person("alden", Vector3(site.x - 2., .022, site.z + 1.08), 2, "Courier", true)
			_instructor("vale")
			break


func roadside(book: Dictionary, site: Dictionary) -> void:
	circles = book.circles
	var id: String = site.id.trim_suffix("_camp")
	if id == "sun":
		id = "delta"
	if not circles.has(id):
		return
	var center := Vector2(site.x, site.z)
	_circle(id, center)
	if id != "delta":
		_critters.populate(id, center, book.places[id].model)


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


func populate(id: String, sites: Array, rooms: Array) -> Array[Vector2]:
	var lanes: Array[Vector2] = []
	for site in sites:
		var variant := 0 if site.id.ends_with("_-2") else 1
		_person(id, Vector3(site.x, 0, site.z), variant, site.get("model", "Warden"))
		if site.get("kind", "") == "aid":
			locals.back().guide = site.id
	for room in rooms:
		if room.key not in ["refuge", "summit"]:
			continue
		var rect: Rect2 = room.rect
		var plaza := rect.get_center()
		if room.key == "refuge":
			_circle(id, plaza)
			_person(id, Vector3(plaza.x, .022, plaza.y), 2, "Courier")
			_instructor(id)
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
		_wildlife.populate(
			id,
			plaza,
			Color(
				(
					"f8c977"
					if id in ["alden", "sol", "rook"]
					else "8bdceb" if id in ["fenn", "brin", "vara"] else "ff97ad"
				)
			)
		)

	return lanes


func townsfolk(role: String, at: Vector3) -> void:
	_person("alden", at, 0, role, true)
	if role in ["Weaver", "Hermit", "Miner"]:
		_critters.populate("", Vector2(at.x, at.z), "Newt" if role == "Miner" else "Hare")


func _person(id: String, at: Vector3, variant: int, role: String, valley := false) -> void:
	var file := "hero" if id == "alden" else id
	var rig: Node3D = load("res://assets/%s.glb" % file).instantiate()
	add_child(rig)
	rig.position = at
	rig.scale = SIZE.get(id, Vector3.ONE) * (0.91 if variant == 2 else 1.0)
	var body := rig.find_child("Traveler", true, false) as MeshInstance3D
	var style := role if CUTS.has(role) else "Warden"
	preload("res://lineage_style.gd").new().sculpt(rig, file, CUTS[style])
	var carried := _clothe(body, style, file)
	var contact := MeshInstance3D.new()
	contact.mesh = PlaneMesh.new()
	contact.mesh.size = Vector2(1.14, 1.28)
	contact.position.y = 0.047
	contact.material_override = _shadow
	contact.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
	rig.add_child(contact)
	locals.append(
		{
			"origin": "" if valley else id,
			"prop": carried,
			"eyes": body.get_node("Cowl/Expression"),
			"rig": rig,
			"home": at,
			"phase": fmod(absf(at.x * 0.31 + at.z), TAU),
			"walking": variant == 2,
			"body": body,
			"role": style,
			"close": false,
			"greeted": -100.0
		}
	)


func _piece(parent: Node3D, key: String) -> MeshInstance3D:
	var piece := MeshInstance3D.new()
	piece.mesh = _mesh_cache[key]
	piece.material_override = _paint
	parent.add_child(piece)
	return piece


# Preserve the imported joints for the pose driver while replacing military
# clothing with a work garment. Leave room for fins, horns and living crowns.
func _clothe(body: MeshInstance3D, role: String, file: String) -> MeshInstance3D:
	body.mesh = null
	body.get_node("Mantle").hide()
	var shoulder: Vector3 = body.get_node("GloveR").position
	var width := clampf(shoulder.x / .26, .81, 1.32)
	var height := shoulder.y / 1.483
	var jacket := _piece(body, role + "Jacket")
	jacket.scale = Vector3(width, height, sqrt(width))
	if file == "fenn":
		jacket.scale.y *= .74
		jacket.position.y = height * .39
	var head: MeshInstance3D = body.get_node("Cowl")
	if file not in ["rook", "kest", "oren", "sol"]:
		var hat := _piece(head, role + "Hat")
		var fit: Vector3 = FIT[file]
		hat.position.y = fit.x
		hat.scale = Vector3(fit.y / .12, 1., fit.z / .12)
	for side in ["L", "R"]:
		var arm: MeshInstance3D = body.get_node("Glove" + side)
		arm.mesh = null
		var sleeve := _piece(arm, role + "Sleeve")
		sleeve.scale = Vector3((-1. if side == "L" else 1.) * sqrt(width), height, sqrt(width))
	var wrist: MeshInstance3D = body.get_node("GloveL/WristL")
	var carried := _piece(wrist, role + "Work")
	carried.position = Vector3(-.021, -.324, .139)
	if role in ["Warden", "Courier"]:
		if role == "Warden":
			carried.position.y -= .12
		var light := OmniLight3D.new()
		carried.add_child(light)
		light.visible = role == "Warden"
		light.position.y = -.12
		light.light_color = Color("ffba59")
		light.omni_range = 1.85
		light.light_energy = .76
	return carried


func _instructor(place: String) -> void:
	var entry: Dictionary = locals.back()
	entry.duty = place
	entry.stride = 0.
	var tag := Label3D.new()
	tag.billboard = BaseMaterial3D.BILLBOARD_ENABLED
	tag.font_size = 32
	tag.outline_size = 8
	tag.pixel_size = .007
	tag.modulate = Color("ffdc92")
	tag.position.y = 2.36
	entry.rig.add_child(tag)
	entry.nameplate = tag


func _ground(rig: Node3D) -> void:
	if elevation.is_valid() and rig.visible:
		rig.position.y = elevation.call(rig.position)


func follow(point: Vector3, night := false) -> void:
	var clock := Time.get_ticks_msec() * 0.001
	var blend := 1.0 - exp(-get_process_delta_time() * 5)
	_wildlife.follow(point, clock, report)
	_critters.follow(point, clock, report)
	for entry in locals:
		var rig: Node3D = entry.rig
		if entry.has("duty"):
			_round(entry, point, clock, blend)
			_ground(rig)
			continue
		if entry.has("guide") and fellow.advance(entry, point, clock):
			_ground(rig)
			continue
		var p: Vector3 = entry.home
		var distance := p.distance_squared_to(point)
		rig.visible = distance < 450.0
		if distance > 36.0:
			entry.close = false
		if not rig.visible:
			continue
		var t: float = clock + entry.phase
		var blink := fmod(t, 4. + entry.phase * .16)
		entry.eyes.set_blend_shape_value(
			0, smoothstep(.0, .075, blink) * (1. - smoothstep(.086, .214, blink))
		)
		if entry.has("square"):
			Circle.advance(entry, point, clock, blend, report)
			_ground(rig)
			continue
		if entry.walking:
			_courier(entry, t, blend, int(report.get("watch", 3 if night else 1)))
			_ground(rig)
			continue
		# One greeting on approach. Leave a dead band to avoid repeated waves.
		if distance < 17.0 and not entry.close:
			entry.greeted = t
			entry.close = true
		var diff := point - p
		var yaw := atan2(diff.x, diff.z) if distance < 66.0 else .46 * sin(.57 * t)
		if distance > .06:
			rig.rotation.y = lerp_angle(rig.rotation.y, yaw, blend)
		Pose.pose(rig, t, false, 0.0, false)
		_gesture(entry, t)
		_ground(rig)


func _courier(entry: Dictionary, t: float, blend: float, watch: int) -> void:
	var rig: Node3D = entry.rig
	# Fast mail collection at dawn, slower lamp inspections before the evening patrol.
	var cadence: float = [1.28, 1., .71, .83][watch]
	if report.get("weather") in ["Rain", "Ash", "Snow"]:
		cadence *= 1.18
	entry.route = fmod(
		entry.get("route", entry.phase) + minf(.1, get_process_delta_time()) * cadence, 11.
	)
	var cycle: float = entry.route
	var returning := cycle >= 5.5
	var local_time := fmod(cycle, 5.5)
	var stride := clampf(local_time / 3.0, 0.0, 1.0)
	var facing: float = -1.0 if returning else 1.0
	# The walk phase is tied to horizontal displacement. At either end,
	# face the shop and briefly check the dispatch bag before setting off.
	rig.position.x = entry.home.x + facing * (stride - .5) * 3.0
	var yaw := facing * PI * .5 if local_time < 3.0 else PI
	rig.rotation.y = lerp_angle(rig.rotation.y, yaw, blend)
	Pose.pose(
		rig, stride * 2.0 * TAU / 10.5 if local_time < 3.0 else t, local_time < 3.0, 0.0, false
	)
	var check := smoothstep(3.31, 3.92, local_time) * (1.0 - smoothstep(4.6, 5.28, local_time))
	_shift(entry, t, watch, check)


func _round(entry: Dictionary, player: Vector3, t: float, blend: float) -> void:
	var rig: Node3D = entry.rig
	if entry.duty != report.get("place", "") or not report.has("instructor"):
		rig.hide()
		return
	var guide: Dictionary = report.instructor
	var at := Vector3(guide.x, rig.position.y, guide.z)
	var distance := at.distance_squared_to(player)
	rig.visible = distance < 450.
	if not rig.visible:
		return
	var tag: Label3D = entry.nameplate
	tag.visible = guide.active or (distance < 14. and guide.result == 0)
	if tag.visible:
		tag.text = guide.name + ("  ·  L" if guide.can else "")
	var change := at - rig.position
	var moving := change.length() > .025 and change.length() < 3.
	if moving:
		var step := change * (1. - exp(-get_process_delta_time() * 16.))
		rig.position += step
		entry.stride += step.length() * .4
		rig.rotation.y = lerp_angle(rig.rotation.y, atan2(change.x, change.z), blend * 1.2)
	else:
		rig.position = at
		var turn := player - at
		var yaw := atan2(turn.x, turn.z) if distance < 20. else PI
		rig.rotation.y = lerp_angle(rig.rotation.y, yaw, blend)
	Pose.pose(rig, entry.stride if moving else t, moving, 0., false)
	var check := 0. if moving else smoothstep(-.6, .9, sin(t * 1.5))
	_shift(entry, t, int(report.watch), check)


func _shift(entry: Dictionary, t: float, watch: int, check: float) -> void:
	var body: Node3D = entry.body
	var night := watch >= 2
	# After dark the runner lights the verge and checks the eaves.
	var carried: MeshInstance3D = entry.prop
	var light: OmniLight3D = carried.get_child(0)
	light.light_energy = 1.54 + sin(t * 8.) * .14 + check * .81
	if light.visible != night:
		carried.mesh = _mesh_cache.WardenWork if night else _mesh_cache.CourierWork
		carried.position.y = -.444 if night else -.324
		light.visible = night
	var arm: Node3D = body.get_node("GloveL")
	var wrist: Node3D = body.get_node("GloveL/WristL")
	if night:
		arm.rotation.x = -.386 - (.74 if watch == 2 else .33) * check
		arm.rotation.z = -.21
		wrist.rotation.x = -.584 - .56 * check
		carried.rotation.x = -arm.rotation.x - wrist.rotation.x + .143 * sin(t * 4.)
		body.get_node("Cowl").rotation.y = .61 * sin(t) * check
		body.get_node("Cowl").rotation.x -= .26 * check
		return
	if watch == 0:
		carried.rotation.x = .34 * check
		body.get_node("GloveR").rotation.x -= 1.52 * check
		body.get_node("GloveR/WristR").rotation.x -= .62 * check
		wrist.rotation.x -= .79 * check
		return
	carried.rotation.x = 0.
	body.get_node("Cowl").rotation.y = -.35 * check
	body.get_node("Cowl").rotation.x += .48 * check
	wrist.rotation.x -= check * .83
	arm.rotation.z = .16 * check


func _gesture(entry: Dictionary, t: float) -> void:
	var body: Node3D = entry.body
	var head: Node3D = body.get_node("Cowl")
	var arm: Node3D = body.get_node("GloveR")
	var wrist: Node3D = arm.get_node("WristR")
	var elapsed: float = t - entry.greeted
	var wave := smoothstep(.12, .62, elapsed) * (1.0 - smoothstep(1.56, 2.25, elapsed))
	head.rotation.y = .14 * sin(1.3 * t)
	var work := smoothstep(-.65, .65, sin(t * .76)) * (1. - wave)
	if report.get("watch") == 3 and entry.role != "Warden":
		work *= .19
		head.rotation.x += .24 * (1. - wave)
	var left: Node3D = body.get_node("GloveL")
	var fore: Node3D = left.get_node("WristL")
	var item: Node3D = entry.prop
	var turn := sin(3.7 * t)
	left.rotation = Vector3(-.12 - .35 * work, 0., -.11)
	fore.rotation = Vector3(-.54 - .86 * work, .36 * work, .1)
	arm.rotation.y = -.61 * work
	head.rotation.x += .37 * work
	head.rotation.y -= .31 * work
	entry.eyes.set_blend_shape_value(1, .56 * work)
	item.rotation.x = -(fore.rotation.x + left.rotation.x)
	match entry.role:
		"Miner":
			# Roll a loose crystal and inspect its facets against the light.
			fore.rotation.x -= .37 * work
			item.rotation.y = turn * .64
			arm.rotation.x = -.53 * work
			wrist.rotation.x -= work * (1.05 + .29 * turn)
		"Weaver":
			# Turn a spool while measuring out the next length.
			item.rotation.y = t * 2.4
			arm.rotation.x = -.58 * work
			arm.rotation.y -= turn * .42 * work
			wrist.rotation.x -= work * (.97 + .23 * turn)
		"Trader":
			# Balance the ledger on the open palm.
			fore.set_blend_shape_value(0, .74)
			item.position = Vector3(.039, -.372, .202)
			item.rotation.x -= .36
			arm.rotation.x = -.42 * work
			wrist.rotation.x -= work * (1.19 + .18 * turn)
		"Hermit":
			fore.rotation.x -= .33 * work
			item.rotation.z = .24 * turn
			arm.rotation.x = -.25 * work
			wrist.rotation.x -= work * 1.26
		_:
			head.rotation.y += .77 * work
			item.rotation.z = sin(t * 3.7) * .078
			arm.rotation.x = -1.1 * work
			wrist.rotation.x -= 1.13 * work
	arm.rotation.z = -.43 * wave
	arm.rotation.x -= wave * 1.42
	wrist.rotation.x -= wave * 1.06
	wrist.rotation.z = wave * .45 * sin(elapsed * 11.0)
	head.rotation.x += wave * .11 * sin(elapsed * 6.2)


func unload(id: String) -> void:
	_wildlife.unload(id)
	_critters.unload(id)
	for i in range(locals.size() - 1, -1, -1):
		if locals[i].origin == id:
			locals[i].rig.queue_free()
			locals.remove_at(i)
