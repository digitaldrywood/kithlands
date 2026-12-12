extends Node3D
## The council occupies an authoritative floor connected by a single portal.
## Requests and conversation range remain entirely server-driven.
const BENCHES := {
	"alden": ["FamilyWheel", "Bushel", "Hay"],
	"rook": ["Coal", "Anvil", "Ember"],
	"mira": ["Botanist", "Moon", "Spring"],
	"brin": ["Ore", "Anvil", "Azurite"],
	"kest": ["Roost", "Banner", "Kettle"],
	"fenn": ["Coral", "Scallop", "Elixirs"],
	"vara": ["Frost", "Elixirs", "Rune"],
	"oren": ["Reeds", "Skiff", "Spirit"],
	"sol": ["Candles", "Bell", "Ember"],
}
const CUT := {
	"Door": Vector3.BACK, "Rear": Vector3.FORWARD, "Left": Vector3.LEFT, "Right": Vector3.RIGHT
}
var walls := {}
var roof: MeshInstance3D
var inside := false


func furnish(id: String, rooms: Array, library: Dictionary, materials: Dictionary) -> void:
	var center := Vector2.ZERO
	var sill := Vector2.ZERO
	for room in rooms:
		if room.key == "hall":
			center = room.rect.get_center()
		elif room.key == "door":
			sill = room.rect.get_center()
	if center == Vector2.ZERO or sill == Vector2.ZERO:
		return
	position = Vector3(center.x, 0, center.y)
	rotation.y = atan2(sill.x - center.x, sill.y - center.y)
	var file := "res://homelands/" + id + "_hall.scn"
	var kit: Node = (
		load(file if FileAccess.file_exists(file) else "res://assets/council_halls.glb")
		. instantiate()
	)
	var surface: Material = (
		materials.Rock if id in ["rook", "brin", "fenn", "vara", "sol"] else materials.Wood
	)
	for section: String in ["Floor", "Shelves", "Carpet", "Door", "Rear", "Left", "Right", "Roof"]:
		var key := section if section in ["Floor", "Shelves"] else id + section
		var mesh := kit.get_node(key) as MeshInstance3D
		mesh.owner = null
		mesh.reparent(self, false)
		mesh.material_override = surface
		if section in CUT:
			walls[section] = mesh
		elif section == "Roof":
			roof = mesh
	kit.free()
	for i in 3:
		var prop := MeshInstance3D.new()
		add_child(prop)
		prop.mesh = library[BENCHES[id][i]]
		prop.material_override = surface
		var bounds := prop.mesh.get_aabb()
		var size := minf(.86, 1.08 / maxf(bounds.size.x, bounds.size.z))
		prop.scale = Vector3.ONE * size
		var shelf := Vector3(-3.76 if i == 0 else 3.76, .864, 0 if i == 0 else (i - 1.5) * 1.12)
		prop.position = (
			shelf - size * Vector3(bounds.get_center().x, bounds.position.y, bounds.get_center().z)
		)
		if bounds.size.x > bounds.size.z:
			prop.rotation.y = PI * .5 if i == 0 else -PI * .5
	var hearth := OmniLight3D.new()
	add_child(hearth)
	hearth.position = Vector3(0, 2.7, -.87)
	hearth.light_color = Color("ffce97")
	hearth.light_energy = 3.7
	hearth.omni_range = 6.4


func follow(point: Vector3) -> void:
	if not roof:
		return
	var local := to_local(point)
	# Start opening a pace before the threshold. Hysteresis prevents
	# wall chatter when a player pauses at the edge of a room.
	var inset := .4 if inside else 0.
	var open := absf(local.x) <= 4.1 + inset and local.z <= 5.8 + inset and local.z >= -3.7
	if open == inside:
		return
	inside = open
	roof.visible = not inside
	var eye := (
		to_local(get_viewport().get_camera_3d().global_position)
		if get_viewport().get_camera_3d()
		else Vector3.BACK
	)
	for section in walls:
		walls[section].visible = not inside or eye.dot(CUT[section]) <= 0
