extends Node3D
## Local ambience only. Named residents use the exact authoritative site coordinates.
## Scene instances share the same ancestry geometry as party models.
const Pose = preload("res://pose.gd")
const SHADOW = preload("res://contact.gdshader")
const SIZE := {
	"brin": Vector3(1.16, 0.81, 1.14),
	"sol": Vector3(1.41, 1.19, 1.33),
	"fenn": Vector3(0.96, 0.99, 1.01),
	"oren": Vector3(1.07, 1.06, 1.07)
}
const DYES := {
	"alden": ["743d21", "c47736", "f5c97e"],
	"rook": ["412544", "923749", "ffba3a"],
	"mira": ["694480", "c0556f", "fbc38e"],
	"brin": ["4f2830", "994c36", "dfac54"],
	"kest": ["30386a", "447c77", "de9c4b"],
	"fenn": ["542874", "b053aa", "ffad55"],
	"vara": ["203765", "317f91", "9feef2"],
	"oren": ["7a472a", "be6527", "ffe04f"],
	"sol": ["445173", "3e8194", "dbb871"]
}
const FABRICS := {
	"Stormblue": 0,
	"Kingfisher": 1,
	"Gold thread": 2,
	"Obsidian": 0,
	"Scoria": 1,
	"Molten seam": 2,
	"Deep current": 0,
	"Lagoon": 1,
	"Fan coral": 2,
	"Shadow leaf": 0,
	"May leaf": 1,
	"Yellow bud": 2
}
var locals: Array[Dictionary] = []
var _wildlife := preload("res://plaza_fauna.gd").new()
var _dyes: Dictionary = {}
var _mesh_cache: Dictionary = {}
var _shadow := ShaderMaterial.new()


func _ready() -> void:
	_shadow.shader = SHADOW
	add_child(_wildlife)


func populate(id: String, sites: Array, rooms: Array) -> Array[Vector2]:
	var lanes: Array[Vector2] = []
	for site in sites:
		var variant := 0 if site.id.ends_with("_-2") else 1
		_person(id, Vector3(site.x, 0, site.z), variant, site.get("model", "Warden"))
	for room in rooms:
		if room.key not in ["refuge", "summit"]:
			continue
		var rect: Rect2 = room.rect
		var plaza := rect.get_center()
		# Follow a short east-west path in front of the houses, outside navigation.
		for edge in [-1, 1]:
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
		_wildlife.populate(id, plaza, Color(DYES[id][2]))

	return lanes


func _person(id: String, at: Vector3, variant: int, role: String) -> void:
	var file := "hero" if id == "alden" else id
	var rig: Node3D = load("res://assets/%s.glb" % file).instantiate()
	add_child(rig)
	rig.position = at
	rig.scale = SIZE.get(id, Vector3.ONE) * (0.91 if variant == 2 else 1.0)
	var shades: Array = DYES[id]
	for part: MeshInstance3D in rig.find_children("*", "MeshInstance3D", true, false):
		for i in part.mesh.get_surface_count():
			var material := part.get_active_material(i) as StandardMaterial3D
			if material == null:
				continue
			var fabric := material.resource_name
			var slot: int = FABRICS.get(fabric, -1)
			if fabric in [id + "0", id + "1", id + "2", id + "3"]:
				slot = int(fabric.right(1)) % 3
			if slot < 0:
				continue
			var key := [id, variant, fabric]
			if not _dyes.has(key):
				var dyed := material.duplicate() as StandardMaterial3D
				var tint := Color(shades[slot])
				if variant > 0:
					tint = Color.from_hsv(
						fmod(tint.h + (0.12 if variant == 1 else 0.24), 1.0),
						tint.s * 0.84,
						tint.v * 0.83
					)
				dyed.albedo_color = tint
				if dyed.emission_enabled:
					dyed.emission = tint
				_dyes[key] = dyed
			part.set_surface_override_material(i, _dyes[key])
	var body := rig.find_child("Traveler", true, false) as Node3D
	var style := role if role in ["Miner", "Weaver", "Hermit", "Trader", "Courier"] else "Warden"
	var color := Color(shades[2])
	_decoration(body, style, color)
	var contact := MeshInstance3D.new()
	contact.mesh = PlaneMesh.new()
	contact.mesh.size = Vector2(1.14, 1.28)
	contact.position.y = 0.047
	contact.material_override = _shadow
	contact.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
	rig.add_child(contact)
	locals.append(
		{
			"origin": id,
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


func _decoration(body: Node3D, role: String, tint: Color) -> void:
	# A scarf, brooch or pack is drawn as one small mesh per profession.
	var key := [role, tint]
	if not _mesh_cache.has(key):
		var art := SurfaceTool.new()
		art.begin(Mesh.PRIMITIVE_TRIANGLES)
		var mid := Vector3(0, 1.453, 0)
		var dark := Color("492f2c")
		var cord := Color("cb9c54")
		for i in 12:
			var angle := i * TAU / 12
			var d := Vector3(cos(angle) * 0.244, 0, sin(angle) * 0.214)
			_jewel(art, mid + d, Vector3(0.064, 0.033, 0.048), tint if i % 2 else cord)
		_jewel(art, mid + Vector3(0, -0.113, 0.226), Vector3(0.052, 0.076, 0.037), tint)
		if role in ["Courier", "Trader", "Miner"]:
			for j in 12:
				var t := j / 12.0
				var offset := Vector3(0.22 - 0.46 * t, 1.46 - .53 * t, .18 + .054 * sin(PI * t))
				_block(art, offset, Vector3(.038, .036, .013), dark)
				if j % 4 == 1:
					_jewel(art, offset + Vector3.BACK * .018, Vector3.ONE * .012, cord)
			var bag := Vector3(-.225, .93, .172)
			_block(art, bag, Vector3(.135, .105, .071), dark)
			_block(art, bag + Vector3(0, .061, .048), Vector3(.141, .058, .034), Color("985632"))
			_block(art, bag + Vector3(0, 0, .089), Vector3(.025, .052, .011), dark)
			_block(art, bag + Vector3(0, 0, .103), Vector3(.031, .016, .005), cord)
		elif role in ["Weaver", "Hermit"]:
			for j in 7:
				var a := TAU * j / 7
				_jewel(
					art,
					Vector3(-0.217 + 0.103 * cos(a), 1.505 + 0.103 * sin(a), 0.19),
					Vector3.ONE * 0.072,
					Color("f59fc4") if role == "Weaver" else tint
				)
			_jewel(art, Vector3(-0.217, 1.505, 0.229), Vector3.ONE * 0.078, cord)
		_mesh_cache[key] = _bake(art)
	var pin := MeshInstance3D.new()
	pin.mesh = _mesh_cache[key]
	body.add_child(pin)


func _block(art: SurfaceTool, p: Vector3, half: Vector3, c: Color) -> void:
	for n in [Vector3.RIGHT, Vector3.UP, Vector3.BACK]:
		var u := Vector3(n.z, n.x, n.y)
		var v := Vector3(n.y, n.z, n.x)
		for side in [-1, 1]:
			var pivot: Vector3 = p + half * n * side
			var a: Vector3 = half * u * side
			var b := half * v
			_face(art, c, pivot - a - b, pivot + a + b, pivot + a - b)
			_face(art, c, pivot - a - b, pivot - a + b, pivot + a + b)


func _face(art: SurfaceTool, c: Color, a: Vector3, b: Vector3, d: Vector3) -> void:
	art.set_color(c.srgb_to_linear())
	art.add_vertex(a)
	art.add_vertex(b)
	art.add_vertex(d)


func _jewel(art: SurfaceTool, p: Vector3, s: Vector3, c: Color) -> void:
	var corners := [
		p + Vector3.RIGHT * s, p + Vector3.FORWARD * s, p + Vector3.LEFT * s, p + Vector3.BACK * s
	]
	for i in 4:
		_face(art, c, p + Vector3.UP * s, corners[i], corners[i - 1])
		_face(art, c.darkened(0.19), p + Vector3.DOWN * s, corners[i - 1], corners[i])


func _bake(art: SurfaceTool) -> ArrayMesh:
	var paint := StandardMaterial3D.new()
	paint.vertex_color_use_as_albedo = true
	paint.roughness = .76
	art.generate_normals()
	paint.cull_mode = BaseMaterial3D.CULL_DISABLED
	art.set_material(paint)
	return art.commit()


func follow(point: Vector3) -> void:
	var clock := Time.get_ticks_msec() * 0.001
	var blend := 1.0 - exp(-get_process_delta_time() * 5)
	_wildlife.follow(point, clock)
	for entry in locals:
		var rig: Node3D = entry.rig
		var p: Vector3 = entry.home
		var distance := p.distance_squared_to(point)
		rig.visible = distance < 450.0
		if distance > 36.0:
			entry.close = false
		if not rig.visible:
			continue
		var t: float = clock + entry.phase
		if entry.walking:
			_courier(entry, t, blend)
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


func _courier(entry: Dictionary, t: float, blend: float) -> void:
	var rig: Node3D = entry.rig
	var cycle := fmod(t, 11.0)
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
	var body: Node3D = entry.body
	var check := smoothstep(3.31, 3.92, local_time) * (1.0 - smoothstep(4.6, 5.28, local_time))
	body.get_node("Cowl").rotation.y = -.35 * check
	body.get_node("Cowl").rotation.x += .48 * check
	body.get_node("GloveL/WristL").rotation.x -= check * .83
	body.get_node("GloveL").rotation.z = .16 * check


func _gesture(entry: Dictionary, t: float) -> void:
	var body: Node3D = entry.body
	var head: Node3D = body.get_node("Cowl")
	var arm: Node3D = body.get_node("GloveR")
	var wrist: Node3D = arm.get_node("WristR")
	var elapsed: float = t - entry.greeted
	var wave := smoothstep(.12, .62, elapsed) * (1.0 - smoothstep(1.56, 2.25, elapsed))
	head.rotation.y = .14 * sin(1.3 * t)
	var work := smoothstep(.12, .81, sin(t * .76)) * (1.0 - wave)
	match entry.role:
		"Trader", "Weaver", "Hermit":
			# Bring both hands up to the brooch, inspect it, lower them again.
			head.rotation.x += work * .38
			arm.rotation.x = -.35 * work
			wrist.rotation.x -= work * (1.39 + .19 * sin(6.0 * t))
			body.get_node("GloveL").rotation.x = -.34 * work
			body.get_node("GloveL/WristL").rotation.x -= work * 1.26
		"Miner":
			# Brush dust from a sleeve.
			head.rotation.x += work * .31
			body.get_node("GloveL").rotation.x = -.76 * work
			body.get_node("GloveL/WristL").rotation.x -= work * .8
			arm.rotation.x = -.71 * work
			wrist.rotation.x -= work * (.52 + .29 * sin(t * 7))
		_:
			head.rotation.y += .44 * work
			arm.rotation.x = -1.1 * work
			wrist.rotation.x -= 1.13 * work
	arm.rotation.z = -.43 * wave
	arm.rotation.x -= wave * 1.42
	wrist.rotation.x -= wave * 1.06
	wrist.rotation.z = wave * .45 * sin(elapsed * 11.0)
	head.rotation.x += wave * .11 * sin(elapsed * 6.2)


func unload(id: String) -> void:
	_wildlife.unload(id)
	for i in range(locals.size() - 1, -1, -1):
		if locals[i].origin == id:
			locals[i].rig.queue_free()
			locals.remove_at(i)
