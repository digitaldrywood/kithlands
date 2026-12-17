extends MeshInstance3D
## The fixed stand and moving part share one parent. A socket transform
## (metres in origin_yards.py) animates from the actual survey/errand mask.
## No progress is inferred from motion or proximity.
var site_id := ""
var engaged := false
var still := false
const Shutters := preload("res://oven_shutters.gd")
const Buoy := preload("res://buoy_signal.gd")
const Vent := preload("res://vent_signal.gd")
const Lamp := preload("res://tide_lamp.gd")
const Ribbon := preload("res://courier_ribbon.gd")
var lamp: Lamp
var ribbon: Ribbon
const Moths := preload("res://garden_moths.gd")
var moths: Moths
var pollen: MeshInstance3D
const Spring := preload("res://root_spring.gd")
var spring: Spring
var shutters: Shutters
var buoy: Buoy
var vent: Vent
const Mirror := preload("res://court_mirror.gd")
const Mine := preload("res://mine_signal.gd")
var mirror: Mirror
var mine: Mine
var _region := ""
var _station := 0
var _phase := 0.
var _amount := 0.
var _ready_for_motion := false


func install(r: Node3D, id: String, n: int, site: Vector2, rooms: Array) -> void:
	_region = id
	_station = n
	_phase = float(n) * 1.91
	var body := "Yard"
	var moving := "Signal"
	if id == "brin" and n < 3:
		body = "Hoist" if n == 1 else "Brake"
		moving = "Cage" if n == 1 else "Lever"
	if id == "mira" and n > 1:
		body = "Midnight" if n == 2 else "Dawn"
	var reach := 2.45 if id in ["brin", "sol", "alden"] else 1.95
	var shift := _backdrop(site, rooms) * reach
	var stand: MeshInstance3D = r.prop(id + body, site.x + shift.x, site.y + shift.y)
	stand.rotation.y = atan2(-shift.x, -shift.y)
	stand.scale = Vector3.ONE * (.94 + .064 * float(n - 1))
	if id == "kest":
		stand.rotation.y = -.42 + .31 * (n - 2)
	if id == "fenn":
		stand.scale *= 1.0 + .16 * (2 - n)
	stand.material_override = r.materials.Craft
	if id == "alden":
		shutters = Shutters.new()
		stand.add_child(shutters)
		shutters.build(n)
	if id == "oren":
		spring = Spring.new()
		stand.add_child(spring)
		spring.build(n)
		preload("res://moonfen_mothers.gd").new("mother-" + str(n)).mount(
			stand, n, r.materials.Thicket
		)
	mesh = r.library[id + moving]
	material_override = r.materials.Craft
	visibility_range_end = stand.visibility_range_end
	stand.add_child(self)
	if id == "mira":
		moths = Moths.new()
		stand.add_child(moths)
		moths.build(n, self)
		pollen = preload("res://garden_lily.gd").new("lily" + str(n)).grow(stand, n)
	if id == "sol":
		lamp = Lamp.new()
		add_child(lamp)
		lamp.build(n, r.footing.grade(stand.position))
	if id == "kest":
		ribbon = Ribbon.new()
		add_child(ribbon)
		ribbon.build(n)
	if id == "fenn":
		buoy = Buoy.new()
		add_child(buoy)
		buoy.build(n)
	if id == "rook":
		vent = Vent.new()
		stand.add_child(vent)
		vent.build(n)
	if id == "brin":
		mine = Mine.new()
		stand.add_child(mine)
		mine.build(n)
	if id == "vara":
		mirror = Mirror.new()
		add_child(mirror)
		mirror.build(n)
	_pose(0.)
	if mirror or lamp or ribbon:
		return
	if moths:
		r.lamp(site.x + shift.x, site.y + shift.y, Color(Moths.HUES[n - 1][0]), .82, 3.12)
		return
	r.lamp(site.x + shift.x, site.y + shift.y, Color(r.BIOMES[id][2]), 2.2, 2.14)


# Prefer a clear shoulder behind the interaction point. The three routes
# approach the terrace from different sides. Keep their centres readable.
func _backdrop(site: Vector2, rooms: Array) -> Vector2:
	var desired: float = [-.54, .26, .68][_station - 1]
	var best := Vector2.UP.rotated(desired)
	var quality := -INF
	for angle: float in [-1.13, -.77, -.42, -.13, .2, .53, .93, 1.17]:
		var d := Vector2.UP.rotated(angle)
		var clearance := 3.6
		for room in rooms:
			if not room.key.begins_with("trail_"):
				continue
			var offset: Vector2 = room.rect.get_center() - site
			if offset.length_squared() > 1.:
				clearance = minf(clearance, (d * 2.4 - offset).length())
		var score := clearance - absf(angle - desired) * .74
		if score > quality:
			best = d
			quality = score
	return best


func _process(delta: float) -> void:
	var previous := _amount if _ready_for_motion else -1.
	if still or not _ready_for_motion:
		_amount = float(engaged)
		_ready_for_motion = true
	_amount = move_toward(_amount, float(engaged), delta * 1.24)
	var camera := get_viewport().get_camera_3d()
	if not camera or camera.global_position.distance_squared_to(global_position) > 38. * 38.:
		if previous != _amount and (ribbon or lamp or moths or spring or shutters):
			_pose(smoothstep(0., 1., _amount))
		return
	if not still:
		_phase += delta
	_pose(smoothstep(0., 1., _amount))


func _pose(t: float) -> void:
	var wave := sin(_phase * 1.72)
	match _region:
		"alden":
			position = Vector3(0, 1., .7 + .41 * t)
			shutters.pose(t)
		"rook":
			position.y = .806 + .59 * t
			rotation.y = t * PI
			vent.pose(t, _phase, still)
		"mira":
			moths.pose(t, _phase, still)
			pollen.visible = t < .96
			pollen.position.y = .36 * t
			var clock := 0. if still else _phase
			var a := clock * 1.31 + .28 * sin(clock * 2.1)
			var radius := .61 - .33 * t
			position = Vector3(cos(a) * radius, 2.61 + .17 * sin(clock * 2.62) - .22 * t, sin(a) * radius)
			rotation = Vector3(-.16 * cos(clock * 2.62), -a, -.19)
		"brin":
			mine.set_state(t, still)
			match _station:
				1:
					position.y = 1.28 - 1.17 * t
				2:
					position.y = .77
					rotation.z = -.65 + 1.33 * t
				3:
					position.x = -.63 + 1.26 * t
		"kest":
			position.y = 1.97
			rotation.z = .14 + .08 * float(_station - 1) + .21 * t
			rotation.y = -.29 + .13 * _station + .78 * t
			ribbon.pose(t, _phase, still)
		"fenn":
			position.y = 1.41 + .14 * (3 - _station) + .11 * wave + .18 * t
			rotation.z = (.066 + t * .11) * cos(_phase * (1.63 + .24 * _station))
			buoy.pose(t, _phase, still)
		"vara":
			position.y = 1.68
			rotation.x = lerpf(-2.81, -.14, t)
			mirror.pose(t)
		"oren":
			spring.pose(t, _phase, still)
			scale = Vector3.ONE * maxf(.001, t)
			visible = t > .01
		"sol":
			position.y = 2.19
			rotation.y = t * PI * .5
			rotation.z = 0. if still else .044 * wave
			lamp.pose(t, _phase, still)
