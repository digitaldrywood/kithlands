extends Node3D
## The council occupies an authoritative floor connected by a single portal.
## Requests and conversation range remain entirely server-driven.
const ACTIVITY := preload("res://interior_activity.gd")
const CUT := {
	"Door": Vector3.BACK, "Rear": Vector3.FORWARD, "Left": Vector3.LEFT, "Right": Vector3.RIGHT
}
var walls := {}
var roof: MeshInstance3D
var inside := false
var activity := ACTIVITY.new()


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
	var finish := "Rock" if id in ["rook", "brin", "fenn", "vara", "sol"] else "Wood"
	var surface: Material = materials["Indoor" + finish]
	for section: String in ["Floor", "Carpet", "Door", "Rear", "Left", "Right", "Roof"]:
		var key := section if section == "Floor" else id + section
		var mesh := kit.get_node(key) as MeshInstance3D
		mesh.owner = null
		mesh.reparent(self, false)
		match section:
			"Floor":
				mesh.material_override = surface
			"Carpet":
				mesh.material_override = materials["Carpet" + finish]
			_:
				mesh.material_override = materials[finish]
		if section in CUT:
			walls[section] = mesh
		elif section == "Roof":
			roof = mesh
	kit.free()
	ACTIVITY.mount(self, library[id + "Assembly"], surface)
	activity.display(self, id, library, surface)
	var hearth := OmniLight3D.new()
	add_child(hearth)
	hearth.position = Vector3(0, 2.7, -.87)
	hearth.light_color = Color("ffce97").lerp(ACTIVITY.TINT[id], .45)
	hearth.light_energy = 3.7
	hearth.omni_range = 6.4


func follow(point: Vector3) -> void:
	if not roof:
		return
	var local := to_local(point)
	# Start opening a pace before the threshold. Hysteresis prevents
	# wall chatter when a player pauses at the edge of a room.
	var inset := .4 if inside else 0.
	var entry := absf(local.x) < 1.45 + inset and local.z < 5.84 + inset
	var floor_space := absf(local.x) < 3.68 + inset and local.z < 3.22 + inset
	var open := (entry or floor_space) and local.z >= -3.7
	activity.follow(open)
	inside = open
	# Recheck when the camera moves or zooms inside a room. A wall behind
	# the lens cannot obscure the player, so it stays in the frame.
	var camera := get_viewport().get_camera_3d()
	var eye := to_local(camera.global_position) if camera else Vector3.BACK * 8.
	var through := not inside and camera_in_room(eye, local, Vector2(4.13, 3.73), roof.visible)
	roof.visible = not inside and not through
	for section in walls:
		var wall_distance := 4.13 if section in ["Left", "Right"] else 3.73
		var margin := -.24 if not walls[section].visible else 0.
		var facing := eye.dot(CUT[section])
		if through:
			facing = maxf(facing, local.dot(CUT[section]))
		walls[section].visible = roof.visible or facing < wall_distance + margin


static func camera_in_room(eye: Vector3, subject: Vector3, extent: Vector2, closed: bool) -> bool:
	var pad := .18 if closed else .55
	var gap := Vector2(absf(eye.x), absf(eye.z)) - extent
	var distance := maxf(gap.x, gap.y)
	if eye.y >= 4.68:
		var chest := subject + Vector3.UP * .8
		var roof_height := 4.2
		if chest.y >= roof_height:
			return false
		var crossing := eye.lerp(chest, (eye.y - roof_height) / (eye.y - chest.y))
		var edge := Vector2(absf(crossing.x), absf(crossing.z)) - extent
		var across := -Vector2(eye.x, eye.z) * Vector2(crossing.x, crossing.z).sign()
		var clearance := across.clampf(0., 1.) * 1.2
		edge -= clearance
		return maxf(edge.x, edge.y) < (.12 if closed else .36)
	if distance >= 1.18 + pad:
		return false
	if distance < pad:
		return true
	if gap.x > 0. and signf(eye.x) * subject.x >= extent.x:
		return false
	if gap.y > 0. and signf(eye.z) * subject.z >= extent.y:
		return false
	var half := Vector3(extent.x + pad, 4.5 + pad, extent.y + pad)
	return AABB(-half, 2. * half).intersects_segment(eye, subject) != null
