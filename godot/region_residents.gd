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
var wildlife: Array[Dictionary] = []
var _dyes: Dictionary = {}
var _mesh_cache: Dictionary = {}
var _shadow := ShaderMaterial.new()


func _ready() -> void:
	_shadow.shader = SHADOW


func populate(id: String, sites: Array, rooms: Array) -> Array[Vector2]:
	var lanes: Array[Vector2] = []
	for site in sites:
		var variant := 0 if site.id.ends_with("_-2") else 1
		_person(id, Vector3(site.x, 0, site.z - 0.41), variant, site.get("model", "Warden"))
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
		for j in 4:
			_fauna(id, Vector3(plaza.x - 3.64, 1.23, plaza.y - 3.15), j)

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
			"rig": rig,
			"home": at,
			"phase": fmod(absf(at.x * 0.31 + at.z), TAU),
			"walking": variant == 2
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
			_jewel(art, mid + d, Vector3(0.084, 0.069, 0.073), tint if i % 2 else cord)
		_jewel(art, mid + Vector3(0, -0.113, 0.226), Vector3(0.091, 0.13, 0.051), tint)
		if role in ["Courier", "Trader", "Miner"]:
			for j in 9:
				var t := j / 8.0
				_jewel(
					art,
					Vector3(0.23 - 0.5 * t, 1.45 - 0.55 * t, 0.194),
					Vector3(0.064, 0.088, 0.066),
					dark
				)
			_jewel(art, Vector3(-0.241, 0.91, 0.151), Vector3(0.18, 0.189, 0.153), Color("ae6438"))
			_jewel(art, Vector3(-0.241, 0.92, 0.298), Vector3(0.053, 0.062, 0.029), tint)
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


func _face(art: SurfaceTool, c: Color, a: Vector3, b: Vector3, d: Vector3) -> void:
	art.set_color(c)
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
	paint.shading_mode = BaseMaterial3D.SHADING_MODE_UNSHADED
	paint.cull_mode = BaseMaterial3D.CULL_DISABLED
	art.set_material(paint)
	return art.commit()


func _fauna(id: String, home: Vector3, index: int) -> void:
	var fish := id == "fenn"
	var bird := id in ["alden", "kest", "sol"]
	var key := "reef" if fish else "swift" if bird else id
	if not _mesh_cache.has(key):
		var art := SurfaceTool.new()
		art.begin(Mesh.PRIMITIVE_TRIANGLES)
		var shade := Color(DYES[id][2])
		if fish:
			_jewel(art, Vector3.ZERO, Vector3(0.079, 0.13, 0.264), Color("ef9160"))
			_jewel(art, Vector3(0, 0, 0.064), Vector3(0.081, 0.129, 0.048), Color("fff1be"))
			_face(
				art, shade, Vector3(0, 0, -0.17), Vector3(0, 0.13, -0.35), Vector3(0, -0.13, -0.35)
			)
		else:
			_jewel(art, Vector3.ZERO, Vector3(0.043, 0.056, 0.153), Color("4a3432"))
			for side in [-1, 1]:
				var tip := Vector3(side * 0.27, 0.19, 0.086)
				if bird:
					var joint := Vector3(0.154 * side, 0.086, 0.053)
					_face(art, Color("f6eed4"), Vector3(0, 0, -0.061), joint, Vector3(0, 0, 0.11))
					for feather in 4:
						_face(
							art,
							Color("ccbeab") if feather % 2 else Color("8c7361"),
							joint,
							Vector3(
								side * (0.32 - feather * 0.03),
								0.18 - feather * 0.029,
								-0.086 - feather * 0.044
							),
							Vector3(side * 0.042, 0.027, -0.092)
						)
					_face(
						art,
						Color("776052"),
						Vector3(0, 0, -0.041),
						Vector3(0.087 * side, 0.02, -0.206),
						Vector3(0, 0, -0.137)
					)
					continue
				_face(art, shade, Vector3.FORWARD * 0.123, tip, Vector3.BACK * 0.09)
				_face(
					art,
					shade.darkened(0.3),
					tip,
					Vector3(side * 0.13, 0.112, -0.153),
					Vector3.FORWARD * 0.123
				)
		_mesh_cache[key] = _bake(art)
	var creature := MeshInstance3D.new()
	creature.mesh = _mesh_cache[key]
	creature.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
	add_child(creature)
	if bird:
		home.y = 2.91
	wildlife.append(
		{
			"body": creature,
			"home": home,
			"fish": fish,
			"phase": index * 0.76,
			"size": 1.25 if bird else 0.93 if fish else 0.49
		}
	)


func follow(point: Vector3) -> void:
	var clock := Time.get_ticks_msec() * 0.001
	var blend := 1.0 - exp(-get_process_delta_time() * 5)
	for entry in locals:
		var rig: Node3D = entry.rig
		var p: Vector3 = entry.home
		rig.visible = p.distance_squared_to(point) < 450
		if not rig.visible:
			continue
		var t: float = clock + entry.phase
		var diff := point - p
		var angle := atan2(diff.x, diff.z)
		var moving := false
		if entry.walking:
			var progress := t * 0.68
			rig.position.x = p.x + sin(progress) * 1.51
			moving = absf(cos(progress)) > 0.25
			angle = signf(cos(progress)) * PI / 2 if moving else 0.0
		elif diff.length_squared() > 66:
			angle = sin(t * 0.75) * 0.36
		rig.rotation.y = lerp_angle(rig.rotation.y, angle, blend)
		Pose.pose(rig, t, moving, 0.0, false)
		if not moving:
			var body := rig.find_child("Traveler", true, false) as Node3D
			body.get_node("Cowl").rotation.y = sin(t * 1.76) * 0.139
			body.get_node("GloveL/WristL").rotation.x = -0.32 + 0.1 * sin(2.27 * t)
			body.get_node("GloveR").rotation.x = sin(t * 2.27) * 0.071
	for entry in wildlife:
		var creature: MeshInstance3D = entry.body
		var p: Vector3 = entry.home
		creature.visible = p.distance_squared_to(point) < 310
		if not creature.visible:
			continue
		var t: float = clock * 0.74 + entry.phase
		creature.position = p + Vector3(sin(t) * 2.7, 0.37 * sin(2.1 * t), cos(t) * 1.79)
		var flap := sin(t * 21)
		creature.rotation.y = (
			atan2(2.7 * cos(t), -1.79 * sin(t)) + (flap * 0.15 if entry.fish else 0.0)
		)
		creature.scale = Vector3.ONE * entry.size
		if not entry.fish:
			creature.scale.y *= 0.73 + 0.66 * flap
