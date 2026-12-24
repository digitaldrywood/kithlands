extends Node3D
## Cosmetic props only. Named library meshes share geometry between party members.
const FINISH := preload("res://field_finish.gd")
const KIT := preload("res://assets/relics.glb")
const IN_HAND := {"Tank": "Stonecut", "DPS": "Starfall", "Healer": "Linden"}
const KEEPSAKE_MESH := preload("res://keepsake_mesh.gd")
const KEEPSAKES := {
	"keepsake_alden": preload("res://items/keepsake_alden.svg"),
	"keepsake_rook": preload("res://items/keepsake_rook.svg"),
	"keepsake_mira": preload("res://items/keepsake_mira.svg"),
	"keepsake_brin": preload("res://items/keepsake_brin.svg"),
	"keepsake_kest": preload("res://items/keepsake_kest.svg"),
	"keepsake_fenn": preload("res://items/keepsake_fenn.svg"),
	"keepsake_vara": preload("res://items/keepsake_vara.svg"),
	"keepsake_oren": preload("res://items/keepsake_oren.svg"),
	"keepsake_sol": preload("res://items/keepsake_sol.svg"),
}
const SUPPLIES := preload("res://items/ingredients.svg")
const SUPPLY_ORDER := [
	"mint", "sage", "fern", "blossom", "reed", "moss",
	"flax", "sunroot", "apple", "pumpkin", "redcap", "honey",
	"trout", "brook", "pike", "pumpkin_seed", "blossom_seed", "sunroot_seed",
	"filings", "silver", "iron", "amber", "crystal", "potion",
]
static var _supplies := {}
static var fitted: ImageTexture:
	get:
		if not fitted:
			fitted = preload("res://field_panels.gd").artwork("res://portraits/regalia.webp")
		return fitted
const REGALIA := [
	"Stonecut", "Starfall", "Linden", "Craghammer", "Longbow", "Tideflask",
	"Icebrand", "Briarhook", "Nightfall", "oath", "song", "anchor"
]
const STARTERS := ["RookTalon", "ReefGlass", "RimeQuill", "Dawnsteel", "Songbow", "Wardpick"]
const SIGNATURES := {"Oathkeeper": "oath", "Skald": "song", "Ironbound": "anchor"}
static var _fittings := {}
const MEDALS := {"Tank": "Sunrise", "DPS": "Smolder", "Healer": "Springtide"}

const WORN := {
	"Longbow": preload("res://portraits/Longbow.png"),
	"Icebrand": preload("res://portraits/Icebrand.png"),
	"Tideflask": preload("res://portraits/Tideflask.png"),
	"Briarhook": preload("res://portraits/Briarhook.png"),
	"Nightfall": preload("res://portraits/Nightfall.png"),
	"Craghammer": preload("res://portraits/Craghammer.png"),
	"Cloth": preload("res://portraits/Cloth.png"),
	"Leather": preload("res://portraits/Leather.png"),
	"Linden": preload("res://portraits/Linden.png"),
	"Mail": preload("res://portraits/Mail.png"),
	"Plate": preload("res://portraits/Plate.png"),
	"Smolder": preload("res://portraits/Smolder.png"),
	"Springtide": preload("res://portraits/Springtide.png"),
	"Starfall": preload("res://portraits/Starfall.png"),
	"Stonecut": preload("res://portraits/Stonecut.png"),
	"Sunrise": preload("res://portraits/Sunrise.png"),
}

static var library := {}
var harness := preload("res://field_harness.gd").new()
var hand := MeshInstance3D.new()
var volley := preload("res://field_volley.gd").new()
var charm := MeshInstance3D.new()
var caster := false
var inspect_hands := false
var _palm: MeshInstance3D
var _relax_shape := -1
var _release_shape := -1
var _relax_time := 0.
var _swing := 0.0
var _weight := 0.
var _wrist := Vector3.ZERO
var _lag := Vector3.ZERO
var _previous := Basis.IDENTITY
var _settled := false
var _prop := ""
var _origin := ""
var _staff_roll := 0.


static func supply_icon(id: String, fallback: Texture2D) -> Texture2D:
	if _supplies.is_empty():
		var size := SUPPLIES.get_width() / 6.
		for i in SUPPLY_ORDER.size():
			var icon := AtlasTexture.new()
			icon.atlas = SUPPLIES
			icon.region = Rect2(i % 6 * size, floori(i / 6.) * size, size, size)
			icon.filter_clip = true
			_supplies[SUPPLY_ORDER[i]] = icon
	return _supplies.get(id, fallback)


static func weapon_model(prop: String, career: String, origin: String, starter: bool) -> String:
	var model := prop
	match career:
		"Frostblade":
			if prop == "Icebrand" and starter:
				model = {"kest": "RookTalon", "fenn": "ReefGlass", "vara": "RimeQuill"}.get(origin, prop)
		"Oathkeeper":
			if prop == "Stonecut":
				model = "Dawnsteel"
		"Skald":
			if prop == "Longbow":
				model = "Songbow"
		"Ironbound":
			if prop == "Craghammer" and starter:
				model = "Wardpick"
	return model


static func starter_icon(model: String, fallback: Texture2D) -> Texture2D:
	var index := STARTERS.find(model)
	if index < 0:
		return WORN.get(model, fallback)
	return _portrait(REGALIA.size() * 2 + index)


static func fitted_icon(slot: String, form: String, signature: String, fallback: Texture2D) -> Texture2D:
	var key := signature if signature and signature in REGALIA else form
	var index := REGALIA.find(key)
	if index < 0:
		return fallback
	if slot == "off_hand":
		index += REGALIA.size()
	return _portrait(index)


static func _portrait(index: int) -> Texture2D:
	if not _fittings.has(index):
		var size := fitted.get_width() / 6.
		var icon := AtlasTexture.new()
		icon.atlas = fitted
		icon.region = Rect2(index % 6 * size, floori(index / 6.) * size, size, size)
		icon.filter_clip = true
		_fittings[index] = icon
	return _fittings[index]


static func gear_icon(item: Dictionary, fallback: Texture2D) -> Texture2D:
	if not item.get("slot"):
		return supply_icon(item.get("id", ""), fallback)
	var key := ""
	match item.get("slot", ""):
		"body":
			key = item.get("armor_type", "")
		"main_hand", "off_hand":
			key = item.get("form", "")
			if key or item.get("regalia"):
				return fitted_icon(item.slot, key, item.get("regalia", ""), fallback)
			if item.slot == "main_hand":
				key = IN_HAND.get(item.get("role", ""), "")
		"charm":
			if KEEPSAKES.has(item.get("icon", "")):
				return KEEPSAKES[item.icon]
			key = MEDALS.get(item.get("role", ""), "")
	return WORN.get(key, fallback)


func setup(body: Node3D) -> void:
	_origin = body.get_parent().scene_file_path.get_file().get_basename()
	_staff_roll = .14 if body.has_node("Tail") else .55
	if library.is_empty():
		var source := KIT.instantiate()
		for prop in source.find_children("*", "MeshInstance3D", true, false):
			# Some glTF surface-zero materials arrive without the vertex-color flag.
			for i in prop.mesh.get_surface_count():
				var surface := prop.mesh.surface_get_material(i) as StandardMaterial3D
				if surface and not surface.vertex_color_use_as_albedo:
					var painted := surface.duplicate() as StandardMaterial3D
					painted.vertex_color_use_as_albedo = true
					painted.resource_name = surface.resource_name
					surface = painted
				prop.mesh.surface_set_material(i, FINISH.shared(surface))
			library[str(prop.name)] = prop.mesh
		source.free()
	_palm = body.get_node("GloveR/WristR")
	_relax_shape = _palm.find_blend_shape_by_name("Relax")
	_release_shape = _palm.find_blend_shape_by_name("Release")
	_palm.add_child(hand)
	hand.name = "Gripped"
	hand.position = Vector3(.024, -.323, .132)
	body.add_child(charm)
	charm.name = "BeltCharm"
	charm.position = Vector3(-.105, 1.019, .157)
	charm.rotation.y = -.29
	hand.hide()
	charm.hide()


func striking_edge() -> Vector3:
	var mesh := hand.mesh
	if not mesh:
		return Vector3.ZERO
	if not mesh.has_meta(&"_striking_edge"):
		var edge := Vector3(0., -INF, 0.)
		for i in mesh.get_surface_count():
			var vertices: PackedVector3Array = mesh.surface_get_arrays(i)[Mesh.ARRAY_VERTEX]
			for point in vertices:
				if point.y > edge.y or (point.y == edge.y and point.length_squared() < edge.length_squared()):
					edge = point
		mesh.set_meta(&"_striking_edge", edge if edge.is_finite() else Vector3.ZERO)
	return mesh.get_meta(&"_striking_edge")


func contact_point(model: Transform3D, center: Vector3) -> Vector3:
	var mesh := hand.mesh
	if not mesh.has_meta(&"_contact_edges"):
		var edges := PackedVector3Array()
		var faces := mesh.get_faces()
		var guard := hand.get_aabb().end.y * .25
		for i in range(0, faces.size(), 3):
			for j in 3:
				var a := faces[i + j]
				var b := faces[i + (j + 1) % 3]
				if b.y - a.y > .04 and b.y > guard:
					edges.append(a.lerp(b, maxf(0., (guard - a.y) / (b.y - a.y))))
					edges.append(b)
		mesh.set_meta(&"_contact_edges", edges)
	var segments: PackedVector3Array = mesh.get_meta(&"_contact_edges")
	var nearest := model * striking_edge()
	var gap := nearest.distance_squared_to(center)
	for i in range(0, segments.size(), 2):
		var p := Geometry3D.get_closest_point_to_segment(center, model * segments[i], model * segments[i + 1])
		var distance := p.distance_squared_to(center)
		if distance < gap:
			nearest = p
			gap = distance
	return nearest


func fit(equipped: Dictionary, role: String) -> void:
	var prop: String = equipped.get("prop", "")
	if equipped.has("main_hand"):
		var item: Dictionary = equipped.get("details", {}).get("main_hand", {})
		prop = item.get("form", prop if prop else IN_HAND.get(role, ""))
	if _prop != prop:
		_settled = false
		_weight = (
			.9
			if prop in ["Craghammer", "Nightfall"]
			else .31 if prop in ["Tideflask", "Longbow", "Icebrand"] else .61
		)
	_prop = prop
	volley.fit(hand, charm.get_parent(), prop == "Longbow")
	var model := weapon_model(prop, equipped.get("career", ""), _origin, not equipped.has("main_hand"))
	hand.mesh = library.get(model)
	caster = prop in ["Linden", "Starfall", "Tideflask", "Briarhook", "Longbow"]
	hand.visible = hand.mesh != null and not inspect_hands
	var token: String = equipped.get("details", {}).get("charm", {}).get("icon", "")
	var keepsake := KEEPSAKE_MESH.for_icon(token)
	charm.mesh = keepsake
	if equipped.has("charm") and not keepsake:
		charm.mesh = library.get(MEDALS.get(role, ""))
	charm.position.z = .202 if keepsake else .157
	charm.visible = charm.mesh != null


func animate(
	dt: float, phase: float, moving: float, hit: float, working: bool, flourish := 0., free_palm := false, waving := false
) -> void:
	harness.animate(working or inspect_hands)
	var relax := free_palm if working else inspect_hands
	if _relax_shape >= 0 and (relax or _relax_time > 0.):
		var reach := .36 if waving else (.29 if inspect_hands and not working else .18)
		_relax_time = move_toward(_relax_time, reach, dt) if relax else 0.
		var spread := smoothstep(.18, .36, _relax_time) if _release_shape >= 0 else 0.
		_palm.set_blend_shape_value(_relax_shape, smoothstep(0., .18, _relax_time) - spread)
		if _release_shape >= 0:
			_palm.set_blend_shape_value(_release_shape, spread)
	if hand.mesh:
		# Stow at work. The prop inherits the full arm and elbow animation.
		hand.visible = not working and not inspect_hands
		var angle := (0.31 if caster else 0.82) + 0.18 * moving
		var tilt := 0.42 if caster else 0.93
		var rest := Vector3(angle, .16, -.31 if caster else -.49)
		var peak := rest + Vector3(tilt, 0, 0)
		match _prop:
			"Stonecut":
				peak = Vector3(2.98, 0., -.32)
			"Longbow":
				rest = Vector3(.62, .06, -.53)
				peak = Vector3(1.48, .46, -.08)
			"Tideflask":
				rest = Vector3(1.08, .1, -.11)
				peak = Vector3(1.72, .18, -.16)
			"Icebrand":
				rest = Vector3(.83, .15, -.71)
				peak = Vector3(2.92, 0., -.47)
			"Nightfall":
				peak = Vector3(2.84, 0., -.34)
			"Craghammer":
				rest = Vector3(.96, .33, -.56)
				peak = Vector3(3.08, 0., -.06)
			"Linden":
				# Keep the crest above the silhouette through the casting arc.
				rest.x += .56
				rest.z += _staff_roll
				peak += Vector3(1.47, -.27, -.07)
			"Starfall", "Briarhook":
				rest.x += .32
				peak.x += .93
		# Allow the carried shape to trail on the way up and overrun the
		# wrist on recovery. Light items settle sooner than the heavy forms.
		var trail := Vector3(.22, -.055, .12)
		match _prop:
			"Craghammer", "Nightfall":
				trail = Vector3(.27, -.08, .26)
			"Longbow":
				trail = Vector3(.047, -.083, -.04)
			"Linden", "Starfall":
				trail = Vector3(.12, .06, -.16)
			"Briarhook":
				# Clear the crest during the initial sweep, then settle into the cast.
				trail = Vector3(.12, .06, .18)
			"Tideflask":
				trail = Vector3(.28, -.03, .05)
		# Preserve the grip point. The long end trails angular acceleration
		# of the forearm and rebounds less on lighter implements.
		var basis_now := hand.get_parent_node_3d().global_basis.orthonormalized()
		if working or not _settled or dt > .17:
			_previous = basis_now
			_settled = not working
			_lag = Vector3.ZERO
			_wrist = Vector3.ZERO
		var torque := (_previous.inverse() * basis_now).get_euler() / maxf(dt, .001)
		_previous = basis_now
		var target := -torque.limit_length(5.) * (.013 + .018 * _weight)
		var steps := clampi(ceili(dt * 90.), 1, 12)
		var step := minf(dt / steps, 1. / 90.)
		for i in steps:
			_wrist += ((target - _lag) * (233. - 108. * _weight) - _wrist * 17.) * step
			_lag += _wrist * step
		hand.rotation = rest.lerp(peak, hit) + flourish * trail + _lag * (1. - hit)
		if volley.active:
			volley.present(hand)
	if charm.visible:
		_swing = lerpf(_swing, moving, 1.0 - exp(-dt * 9.0))
		charm.rotation.z = sin(phase * 9.0) * _swing * .19 + _lag.y * 1.65 - _lag.z * .57
		var rest_angle := -.25 if KEEPSAKES.has(charm.mesh.resource_name) else -.13
		charm.rotation.x = rest_angle - _swing * .19 * absf(cos(phase * 9.0)) - hit * .29
