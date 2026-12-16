extends Node3D
## Mechanical feedback follows the authoritative intake and dial state.
const PACKED := "res://homelands/sunwash.scn"
const SOURCE := "res://assets/sunwash.glb"
const WHEELS := ["sun_sun", "sun_moon", "sun_wave"]
const FEEDS := ["sun_spring", "sun_garden", "sun_loom"]
const INLAYS := ["Sun", "Moon", "Tide"]
var _wildlife := preload("res://hedgerow.gd").new()
var _flock := preload("res://plaza_fauna.gd").new()
var _machines: Array[Dictionary] = []
var _fountains: Array[Dictionary] = []
var _state: Dictionary
var _grate := preload("res://bronze_grate.gd").new()


func setup(land, world: Dictionary) -> void:
	add_child(_wildlife)
	add_child(_flock)
	var source: PackedScene = load(PACKED if FileAccess.file_exists(PACKED) else SOURCE)
	var kit := source.instantiate()
	for item: MeshInstance3D in kit.get_children():
		land.library[str(item.name)] = item.mesh
	kit.free()
	for item in world.sunwash.decor:
		land.place(item[0], item[1], item[2], item[3], item[4], item[5])
		land.scatter.append(Rect2(item[1] - .82, item[2] - .82, 1.64, 1.64))
	for block in world.blocks:
		if not block.get("delta"):
			continue
		if block.house == "Sluice":
			add_child(_grate)
			_grate.position = Vector3(block.x, 0., block.z)
			_grate.setup()
			land.scatter.append(land._rectangle(block).grow(.9))
			continue
		land.place(block.house, block.x, block.z, .85, block.yaw)
		land.lamp(block.x, block.z + 2.6, Color("ffb65c"), 3.2)
		land.scatter.append(Rect2(block.x - 3.5, block.z - 3.5, 7, 7))
	for resident in world.sunwash.residents:
		land.residents.populate(resident.race, [resident], [])
		land.scatter.append(Rect2(resident.x - .64, resident.z - .64, 1.28, 1.28))
	for site in world.sites:
		if not site.get("delta"):
			continue
		var p := Vector2(site.x, site.z)
		if site.id == "sun_camp":
			_wildlife.populate("delta", p, world.almanac.places.delta.model)
		if site.id in FEEDS:
			_flock.populate("delta", p, Color("faac6f"))
			_wildlife.populate("delta", p, "Crab")
		if site.prop == "Sluice":
			continue
		if site.prop not in ["Gauge", "Wheel"]:
			land._station(site)
			continue
		land.scatter.append(Rect2(p - Vector2(2.8, 2.8), Vector2(5.6, 5.6)))
		var i := WHEELS.find(site.id)
		var branch := FEEDS.find(site.id)
		if i >= 0:
			land.place(INLAYS[i], p.x, p.y, .9, 0, .02)
			_wheel(land, p, i, -1)
		else:
			_font(land, p, branch)
			if branch >= 0:
				_wheel(land, p + Vector2(-2.3, 0), -1, branch)
	land.flush()


func _wheel(land, p: Vector2, dial: int, branch: int) -> void:
	land.place("Gauge", p.x, p.y - 1.61, .71, 0)
	var wheel: MeshInstance3D = land.prop("Wheel", p.x, p.y - 1.63)
	wheel.position.y = 1.78
	var light := OmniLight3D.new()
	light.omni_range = 3.6
	light.light_color = Color("ffe19e")
	add_child(light)
	light.position = wheel.position + Vector3(0, .63, .87)
	var plate := Label3D.new()
	plate.layers = preload("res://field_sign.gd").HUD_MASK
	plate.font_size = 38
	plate.outline_size = 11
	plate.pixel_size = .0072
	plate.billboard = BaseMaterial3D.BILLBOARD_ENABLED
	plate.position = wheel.position + Vector3(0, 1.33, 0)
	add_child(plate)
	_machines.append(
		{
			"light": light,
			"wheel": wheel,
			"dial": dial,
			"branch": branch,
			"label": plate,
			"turn": 0.,
			"spin": false
		}
	)


func _font(land, p: Vector2, branch: int) -> void:
	var font: MeshInstance3D = land.prop("Gauge", p.x, p.y - 1.48)
	var spray := CPUParticles3D.new()
	add_child(spray)
	spray.position = font.position + Vector3.UP * 1.37
	spray.emitting = false
	spray.amount = 83
	spray.lifetime = .82
	spray.direction = Vector3.UP
	spray.spread = 16.
	spray.initial_velocity_min = 2.1
	spray.initial_velocity_max = 3.8
	spray.gravity = Vector3.DOWN * 10.
	spray.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
	var mesh := QuadMesh.new()
	mesh.size = Vector2(.043, .117)
	var water := StandardMaterial3D.new()
	water.shading_mode = BaseMaterial3D.SHADING_MODE_UNSHADED
	water.albedo_color = Color("8bf3f7c5")
	water.transparency = BaseMaterial3D.TRANSPARENCY_ALPHA
	water.billboard_mode = BaseMaterial3D.BILLBOARD_ENABLED
	mesh.material = water
	spray.mesh = mesh
	_fountains.append({"spray": spray, "branch": branch, "flow": false})


func grate_hit(camera: Camera3D, mouse: Vector2) -> bool:
	var bounds := AABB(_grate.global_position - Vector3(2.1, 0., 1.), Vector3(4.2, 3.6, 2.2))
	return bounds.intersects_ray(camera.project_ray_origin(mouse), camera.project_ray_normal(mouse)) != null


func _set_state(d: Dictionary) -> void:
	if not d or _state == d:
		return
	if _state.is_empty() or d.get("opened", false) != _state.get("opened", false):
		_grate.set_open(d.get("opened", false), _state.is_empty())
	_state = d
	for font in _fountains:
		font.flow = d.fixed[font.branch] if font.branch >= 0 else d.flowing
	for m in _machines:
		m.spin = d.fixed[m.branch] if m.branch >= 0 else d.flowing
		if m.dial < 0:
			continue
		var i: int = m.dial
		m.turn = -TAU * d.settings[i] / 3.
		var good: bool = d.fixed[i] and d.settings[i] == d.goal[i]
		var color := Color("88fff3") if good else Color("ffe792")
		m.label.modulate = color
		m.light.light_color = color
		m.label.text = "%d / %d" % [d.settings[i], d.goal[i]] if d.fixed[i] else ""


func follow(point: Vector3, data: Dictionary) -> void:
	var t := Time.get_ticks_msec() * .001
	var dt := get_process_delta_time()
	_set_state(data.get("delta", {}))
	_wildlife.follow(point, t, data.get("sky", {}))
	_flock.follow(point, t, data.get("sky", {}))
	for font in _fountains:
		var on: bool = font.flow and font.spray.position.distance_squared_to(point) < 318.
		if on != font.spray.emitting:
			font.spray.emitting = on
	for m in _machines:
		var wheel: MeshInstance3D = m.wheel
		var dist := wheel.position.distance_squared_to(point)
		m.light.visible = dist < 298.
		m.label.visible = dist < 101. and not data.get("combat")
		if dist > 410.:
			continue
		if m.spin:
			wheel.rotate_z(-dt * .82)
		else:
			wheel.rotation.z = lerp_angle(wheel.rotation.z, m.turn, 1. - exp(-dt * 5.))
