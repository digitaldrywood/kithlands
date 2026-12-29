extends RefCounted
## Preserve authored glTF colors, metallic response and emissive details.
const NATIVE_FAUNA := ["reef_mantis", "kiln_newt"]
const RIVER_GUARDIANS := ["sun_lockjaw", "relay_keeper"]
const SENTINELS := [
	"vault_dawn",
	"vault_dusk",
	"vault_choir",
	"vault_elm",
	"vault_yew",
	"vault_ash",
	"vault_nave",
	"vault_loom",
	"vault_toll",
	"lock_captain",
	"drowned"
]
# Water-fed gels reflect the colour of the shell or colony above them.
const PIGMENT := {
	"cf_left": "283481",
	"cf_right": "3585b0",
	"cf_pat05": "f77851",
	"cf_pat09": "288caf",
	"cf_pat11": "8f2447",
	"cf_pat14": "735136"
}
const COATS := "res://assets/menagerie.glb"
const WING := preload("res://field_wing.gdshader")
const DETAIL := preload("res://field_hide.gdshader")
const GRAIN := preload("res://surfaces/hide.png")
static var _flow: ShaderMaterial
static var cache := {}
static var focused := {}
static var spoils := {}
static var variants := {}
static var _coats_loaded := false
static var _coats_pending := false
static var _ember: ArrayMesh


static func needs_coats(enemy: Dictionary) -> bool:
	if _coats_loaded or enemy.get("model", enemy.kind) in NATIVE_FAUNA:
		return false
	if homeland(enemy.id):
		return true
	var livery: String = enemy.get("livery", "")
	return not livery.is_empty() and regalia(coat_identity(enemy.id, enemy.kind, false), livery).is_empty()


static func scout_coats(approaching: bool) -> void:
	if not _coats_pending:
		if approaching and not _coats_loaded:
			_coats_pending = ResourceLoader.load_threaded_request(COATS, "PackedScene") == OK
		return
	if approaching and not _coats_loaded:
		return
	var status := ResourceLoader.load_threaded_get_status(COATS)
	if status == ResourceLoader.THREAD_LOAD_IN_PROGRESS:
		return
	if status != ResourceLoader.THREAD_LOAD_INVALID_RESOURCE:
		ResourceLoader.load_threaded_get(COATS)
	_coats_pending = false


static func homeland(identity: String) -> bool:
	return identity.begins_with("origin_") or identity.begins_with("rare_")


static func coat_identity(id: String, identity: String, local: bool) -> String:
	return id if local or id.begins_with("cf_") or id in SENTINELS else identity


static func regalia(identity: String, livery: String) -> String:
	if identity in RIVER_GUARDIANS:
		return "river_crowns"
	if identity in SENTINELS:
		return "sentinels"
	if identity in ["boss", "archivist"]:
		return "sovereigns"
	if livery.is_empty() or identity in ["", "wolf", "bat", "slime", "goblin"]:
		return ""
	if homeland(identity) or identity.begins_with("cf_"):
		return ""
	return "sovereigns"


static func hatchling(rig: Node3D, kind: String) -> void:
	if kind == "reef_mantis":
		rig.find_child("HammerR", true, false).set_meta("fever_dye", true)
	elif kind == "kiln_newt":
		if not _ember:
			_ember = _stolen_coal()
		var coal := MeshInstance3D.new()
		coal.name = "StolenCoal"
		coal.mesh = _ember
		coal.position = Vector3(.056, -.061, .47)
		coal.rotation.z = .18
		rig.find_child("Chin", true, false).add_child(coal)


static func _stolen_coal() -> ArrayMesh:
	var ember := preload("res://wild_carving.gd").new("stolen_coal")
	var crust := ["321f24", "691f15", "271d26", "4e2321", "bd3820", "241e28", "702014", "3c1d19"]
	var last := PackedVector3Array()
	for j in 6:
		var ring := PackedVector3Array()
		var radius: float = [0., .83, 1., .93, .78, 0.][j]
		for i in 8:
			var angle := float(i) * TAU / 8.
			var ridge := radius * (1. + .1 * sin(angle * 3.))
			var height: float = [-.124, -.081, -.022, .019, .07, .092][j]
			height += .021 * sin(angle * 3. + j * .4) * radius
			ring.append(Vector3(.183 * ridge * cos(angle), height, .148 * ridge * sin(angle)))
		if j:
			for i in 8:
				var hue: String = crust[(i + j) % 8]
				if j == 3 or (j == 2 and i in [1, 6]) or (j == 4 and i == 4):
					hue = ["ff4512", "ff9b23", "e82709"][i % 3]
				if j == 1:
					ember.quad(last[i], ring[i], ring[i - 1], last[i], hue)
				elif j == 5:
					ember.quad(last[i - 1], last[i], ring[i], last[i - 1], hue)
				else:
					ember.quad(last[i - 1], last[i], ring[i], ring[i - 1], hue)
		last = ring
	var mesh := ember.finish()
	var mat := StandardMaterial3D.new()
	mat.vertex_color_use_as_albedo = true
	mat.cull_mode = BaseMaterial3D.CULL_DISABLED
	mat.emission_enabled = true
	mat.emission_operator = BaseMaterial3D.EMISSION_OP_MULTIPLY
	mat.emission = Color.WHITE
	mat.emission_energy_multiplier = 2.4
	mesh.surface_set_material(0, mat)
	return mesh


static func apply(rig: Node3D, kind: String, livery: String, identity := "") -> void:
	var tint: String = PIGMENT.get(identity, livery)
	for mesh: MeshInstance3D in rig.find_children("*", "MeshInstance3D", true, false):
		if mesh.has_meta("regalia"):
			mesh.free()
			continue
		_surface(mesh, kind, tint, kind == "bat" and str(mesh.name).begins_with("Wing"), kind in ["archivist", "boss"] and rig.scale.y > 1.3)
	_dress(rig, kind, livery, identity)


# Selection belongs to one opponent. Never mutate a finish shared by its
# neighbours, or add another render pass over every articulated part.
static func mark(rig: Node3D, selected: bool, loot := false) -> void:
	var finishes := spoils if loot else focused
	for part: MeshInstance3D in rig.find_children("*", "MeshInstance3D", true, false):
		for i in part.get_surface_override_material_count():
			var skin := part.get_surface_override_material(i) as ShaderMaterial
			if not skin or skin.shader not in [DETAIL, WING]:
				continue
			if skin.has_meta("plain_hide") == selected:
				continue
			if not selected:
				part.set_surface_override_material(i, skin.get_meta("plain_hide"))
				continue
			if not finishes.has(skin):
				var lit := skin.duplicate() as ShaderMaterial
				lit.set_meta("plain_hide", skin)
				lit.set_shader_parameter("lootable" if loot else "focused", true)
				finishes[skin] = lit
			part.set_surface_override_material(i, finishes[skin])


# The Blender library stores offsets in the target bone's rest frame. Mount
# only the requested meshes, even when an actor is already mid-stride.
static func _dress(rig: Node3D, kind: String, livery: String, identity: String) -> void:
	var rescue := identity.begins_with("cf_")
	var local_foe := homeland(identity)
	var library := regalia(identity, livery)
	if not rescue and not local_foe and livery.is_empty() and library.is_empty():
		return
	# These libraries enter memory independently. A visit to the vault or
	# Crownwater can precede the first painted creature in the Vale.
	if rescue:
		if not variants.has("cf_left"):
			var path := "res://homelands/crownwater.scn"
			_index(load(path if FileAccess.file_exists(path) else "res://assets/crownwater.glb"), "__")
	elif local_foe:
		identity = identity.replace("_", "-")
	elif not library.is_empty() and not variants.has("boss" if library == "sovereigns" else identity):
		_index(load("res://assets/%s.glb" % library), "__")
	if not _coats_loaded and (local_foe or (not variants.has(identity) and not livery.is_empty())):
		_index(load(COATS), "_")
		_coats_loaded = true
	var appendages := {}
	# Vesper and the Pale Runner share a coat, but only one wears the thorn collar.
	var key := identity if variants.has(identity) else "E" + livery
	for outfit in variants.get(key, []):
		var joint := rig.find_child(outfit.bone, true, false)
		if not joint:
			continue
		var part := MeshInstance3D.new()
		part.name = outfit.name
		part.mesh = outfit.mesh
		part.transform = outfit.transform
		part.set_meta("regalia", true)
		if outfit.style.begins_with("Phase"):
			part.set_meta("stage", int(outfit.style.trim_prefix("Phase")))
			part.hide()
		joint.add_child(part)
		var wing := kind == "bat" and str(outfit.bone).begins_with("Wing")
		if kind == "lockjaw" and identity == "sun_lockjaw":
			if not _flow:
				_flow = ShaderMaterial.new()
				_flow.shader = preload("res://river_crest.gdshader")
			part.material_override = _flow
			part.extra_cull_margin = .1
		elif rescue or wing:
			_surface(part, "regalia", "", wing, rescue and rig.scale.y > 1.3)
		if rescue:
			if outfit.style != "Still":
				appendages[outfit.style] = part
		else:
			_flutter(part, outfit.style)
	if rescue:
		rig.set_meta("crownwater", appendages)


# The finishing pass also bends the attached leading edge with the wing.
# Enamel and brass retain their own colour and roughness.
static func _surface(mesh: MeshInstance3D, kind: String, livery: String, wing: bool, towering: bool) -> void:
	if wing:
		preload("res://field_pick.gd").bind_wing(mesh)
	for i in mesh.mesh.get_surface_count():
		var source := mesh.mesh.surface_get_material(i) as StandardMaterial3D
		if not source or source.emission_enabled:
			continue
		if not source.vertex_color_use_as_albedo:
			if source.resource_name != "Polished horn" or (mesh.mesh.surface_get_format(i) & Mesh.ARRAY_FORMAT_COLOR) == 0:
				continue

		var bell := kind == "slime" and mesh.name == &"Beast"
		# The smooth stalk eyes share a base material with the hard shell.
		var shell := kind == "reef_mantis" and not str(mesh.name).begins_with("Lens")
		var stained := shell and mesh.has_meta("fever_dye")
		var ember := kind == "kiln_newt" and mesh.name == &"Chin" and mesh.has_node("StolenCoal")
		var kiln_back := kind == "kiln_newt" and mesh.name == &"Beast"
		var center: Vector3 = mesh.get_node("StolenCoal").position if ember else Vector3.ZERO
		var key := [
			kind, source.resource_name, source.roughness, source.metallic,
			livery, wing, bell, shell, towering, stained, ember, center, kiln_back
		]
		if not cache.has(key):
			var finish := ShaderMaterial.new()
			finish.shader = WING if wing else DETAIL
			finish.set_shader_parameter("towering", towering)
			finish.set_shader_parameter("wing", wing)
			finish.set_shader_parameter("bell", bell)
			finish.set_shader_parameter("silk", source.resource_name == "Wine silk")
			if livery:
				finish.set_shader_parameter("marking", Color(livery))
				finish.set_shader_parameter("elite", true)
			var fur := (
				kind in ["wolf", "bat", "boss", "hare", "fox", "snowfox"]
				and source.resource_name == "Storm pelt"
			)
			finish.set_shader_parameter("pelt", fur)
			finish.set_shader_parameter("winter", kind == "snowfox" and fur)
			finish.set_shader_parameter(
				"gel", kind == "slime" and source.resource_name == "Acid glaze"
			)
			var hide := kind == "kiln_newt" and source.resource_name == "Storm pelt"
			finish.set_shader_parameter("newt", hide)
			finish.set_shader_parameter("kiln_horn", kind == "kiln_newt" and source.resource_name == "Polished horn")
			finish.set_shader_parameter("shell", shell)
			finish.set_shader_parameter("kiln_back", kiln_back)
			if shell:
				finish.set_shader_parameter("geology", preload("res://surfaces/geology.png"))
				finish.set_shader_parameter("swell", load("res://surfaces/swell.png"))
			finish.set_shader_parameter("stained", stained)
			if ember:
				finish.set_shader_parameter("coal_center", center)
			var field := load("res://surfaces/pelt.png" if fur else "res://surfaces/moraine.png")
			finish.set_shader_parameter("texture_field", GRAIN if hide else field)
			finish.set_shader_parameter("rough", source.roughness)
			finish.set_shader_parameter("metal", source.metallic)
			cache[key] = finish
		mesh.set_surface_override_material(i, cache[key])


# Keep mesh resources shared and avoid instantiating the full catalogue on
# each spawn. Delimiters distinguish original contract IDs from Go kinds.
static func _index(scene: PackedScene, delimiter: String) -> void:
	var library := scene.instantiate()
	for part: MeshInstance3D in library.get_children():
		var fields := part.name.split(delimiter)
		var key := fields[0]
		if not variants.has(key):
			variants[key] = []
		for index in part.mesh.get_surface_count():
			var mat := part.mesh.surface_get_material(index) as StandardMaterial3D
			if mat and not mat.emission_enabled:
				mat.vertex_color_use_as_albedo = true
				mat.cull_mode = BaseMaterial3D.CULL_DISABLED
		variants[key].append(
			{
				"name": part.name,
				"bone": fields[1],
				"style": fields[2],
				"mesh": part.mesh,
				"transform": part.transform
			}
		)
	library.free()


static func _flutter(part: Node3D, style: String) -> void:
	var side := -1.0 if style.ends_with("0") else 1.0
	match style:
		"Fist0", "Fist2":
			_sway(part, "rotation:x", .25 * side, .65)
		"Helmspin":
			_sway(part, "rotation:z", .21, 3.1)
		"Twitch0", "Twitch2":
			_sway(part, "rotation:z", .14 * side, .51)
		"Plume":
			_sway(part, "rotation:x", .16, .83)
		"Flower0", "Flower1":
			_sway(part, "rotation:y", .21 * side, 1.7)
		"Liquid0", "Liquid2":
			_sway(part, "scale:y", .18 * side, .62)
		"Pearl":
			_sway(part, "position:y", .046, 1.1)
		"Vane0", "Vane2":
			_sway(part, "rotation:z", .11 * side, .75)


static func _sway(target: Node3D, axis: NodePath, extent: float, duration: float) -> void:
	var rest: float = target.get_indexed(axis)
	var loop := target.create_tween().set_loops().set_trans(Tween.TRANS_SINE)
	loop.tween_property(target, axis, rest + extent, duration).from(rest - extent)
	loop.tween_property(target, axis, rest - extent, duration)
