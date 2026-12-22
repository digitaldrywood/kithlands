extends RefCounted
## The scene never grants rewards. It mirrors the watch on the server, including
## when the player chooses a fixed sky in the lighting settings.
const POSE := preload("res://pose.gd")


static func join(actor: Dictionary, id: String, circle: Dictionary, side: float) -> void:
	actor.square = id
	actor.watchlist = circle
	actor.side = side
	var pin := MeshInstance3D.new()
	var seal := CylinderMesh.new()
	seal.top_radius = .062
	seal.bottom_radius = .065
	seal.height = .032
	seal.radial_segments = 8
	pin.mesh = seal
	pin.rotation.x = PI * .5
	pin.position = Vector3(.108, actor.body.get_node("GloveL").position.y - .126, .205)
	var enamel := StandardMaterial3D.new()
	enamel.metallic = .4
	enamel.roughness = .26
	enamel.emission_enabled = true
	enamel.emission_energy_multiplier = .7
	pin.material_override = enamel
	actor.body.add_child(pin)
	actor.pin = pin
	if side < 0:
		var cue := Label3D.new()
		cue.layers = preload("res://field_sign.gd").HUD_MASK
		cue.font_size = 39
		cue.outline_size = 10
		cue.modulate = Color("ffe3a6")
		cue.outline_modulate = Color("160e14e0")
		cue.billboard = BaseMaterial3D.BILLBOARD_ENABLED
		cue.pixel_size = .007
		cue.position.y = 2.34
		actor.rig.add_child(cue)
		actor.cue = cue


static func _clearance(at: Vector2, visitors: Array[Rect2]) -> float:
	var gap := INF
	for box in visitors:
		gap = minf(gap, at.distance_to(at.clamp(box.position, box.end)))
	return gap


static func _make_room(a: Dictionary, goal: Vector2, visitors: Array[Rect2]) -> Vector2:
	var clearance := .66 * maxf(1., a.rig.scale.x)
	var margin := .16 if a.has("aside") else 0.
	if visitors.is_empty() or _clearance(goal, visitors) >= clearance + margin:
		a.erase("aside")
		return goal
	var home := Vector2(a.home.x, a.home.z)
	var best: Vector2 = a.get("aside", home)
	var score := _clearance(best, visitors)
	if score < clearance:
		var start := Vector2(a.rig.position.x, a.rig.position.z)
		for offset in [Vector2(.32, -.96), Vector2(.32, .96), Vector2(1., 0.), Vector2(.85, -.75), Vector2(.85, .75)]:
			var candidate := home + Vector2(offset.x * a.side, offset.y)
			var gap := minf(_clearance(candidate, visitors), _clearance(start.lerp(candidate, .5), visitors))
			if gap > score:
				score = gap
				best = candidate
	a.aside = best
	return best


static func advance(
	a: Dictionary, point: Vector3, t: float, dt: float, report: Dictionary, visitors: Array[Rect2] = []
) -> void:
	var blend := 1. - exp(-dt * 5.)
	var side: float = a.side
	var c: Dictionary = a.watchlist
	var watch := int(report.get("watch", 1))
	var mark := int(report.get("mementos", {}).get(a.square, 0))
	var met: bool = report.get("gather", false) and report.place == a.square
	if side < 0:
		a.cue.visible = met and mark >= 0 and watch == int(c.begin if mark == 0 else c.end)
		if a.cue.visible:
			a.cue.text = c.hosts[0] + ("  ·  Talk" if mark == 0 else "  ·  Collect")
	a.pin.visible = mark < 0
	if mark < 0:
		var tint := Color(c.choices[-mark - 1].tint)
		a.pin.material_override.albedo_color = tint
		a.pin.material_override.emission = tint
	a.exchange = false
	var presenting := preload("res://guest_watch.gd").tend(a, report, t, watch)
	var weather: String = report.get("weather", "")
	var haste := 1.12 if weather in ["Rain", "Ash", "Snow"] else 1.
	var scheduled: String = "present" if presenting else c.hours[watch].act
	var pause := float(a.get("work_pause", 0.))
	if not a.has("work_act") or pause >= 1.:
		a.work_act = scheduled
	var festival: bool = a.work_act == "present"
	var act: String = "pass" if festival else a.work_act
	a.weather_lead = float(a.get("weather_lead", 0.)) + dt * (haste - 1.)
	var period := (t + float(a.weather_lead)) * 1.54 + absf(a.home.z) * .17
	var rhythm := sin(period)
	var work := .5 + rhythm * .5
	var both := act == "haul"
	var trade := act == "pass"
	var speaking := act == "tell"
	var gesture := smoothstep(-.4, .45, side * rhythm)
	var reach := work if both or trade else gesture
	var rig: Node3D = a.rig
	var h: Vector3 = a.home
	var offset: float = side * (.26 - .32 * reach) if trade or both else side * .16
	offset += side * float(a.get("work_span", 0.))
	var last: float = rig.position.x
	var previous_z := rig.position.z
	var orbit := maxf(0., rhythm * side) if festival else 0.
	var goal := _make_room(a, Vector2(h.x + offset, h.z + .68 * orbit), visitors)
	var start := Vector2(last, previous_z)
	var next := start.move_toward(goal, minf(start.distance_to(goal) * blend, 1.65 * dt))
	rig.position.x = next.x
	rig.position.z = next.y
	var displaced := a.has("aside") or (pause > 0. and next.distance_to(goal) > .24)
	var changing: bool = a.work_act != scheduled
	a.work_pause = move_toward(pause, 1. if displaced or changing else 0., dt * 2.25)
	var activity := 1. - smoothstep(0., 1., a.work_pause)
	reach *= activity
	gesture *= activity
	var shift := Vector3(rig.position.x - last, 0., rig.position.z - previous_z)
	a.velocity = shift / maxf(dt, .0001)
	a.path = a.get("path", 0.) + shift.length()
	a.weight = lerpf(a.get("weight", 0.), smoothstep(.025, .79, a.velocity.length()), 1. - exp(-dt * 12.))
	var near := point.distance_squared_to(h) < 3.4
	var yaw := (
		atan2(point.x - rig.position.x, point.z - rig.position.z) if near else -side * (1.4 if trade or speaking else .82)
	)
	if festival and not near:
		yaw = lerp_angle(-side * 1.48, -side * 2.36, orbit)
	rig.rotation.y = rotate_toward(rig.rotation.y, lerp_angle(rig.rotation.y, yaw, blend), 3. * dt)
	var body: Node3D = a.body
	var breath := t
	if body.has_node("Tail"):
		breath += side * .21 + absf(h.z) * .07
	POSE.traveler_pose(rig, breath, a.path * PI / .31, a.weight)
	var head: Node3D = body.get_node("Cowl")
	var l: Node3D = body.get_node("GloveL")
	var r: Node3D = body.get_node("GloveR")
	var wrist: Node3D = l.get_node("WristL")
	var other: Node3D = r.get_node("WristR")
	var item: Node3D = a.prop
	head.rotation.y = .21 * sin(period * .65) * activity
	head.rotation.x += .1 * rhythm * activity if speaking else .35 * activity - .2 * reach
	body.rotation.z = (.13 if both else .035) * rhythm * side * activity
	var depth := .3 if speaking else 1. if both else .64 if trade else .58
	l.rotation.x = -.27 - depth * reach
	wrist.rotation.x = -.52 - reach * .43
	item.rotation.x = -l.rotation.x - wrist.rotation.x
	r.rotation.x = -.2 - .95 * reach
	r.rotation.z = -.65 * gesture if speaking else -.08 * reach
	other.rotation.x = -.5 - reach * (.79 if speaking else .42)
	if festival:
		# Take turns presenting the new pattern to the neighbours.
		var present := smoothstep(.07, .9, orbit) * activity
		head.rotation.x = lerpf(head.rotation.x, -.48, present)
		head.rotation.y += side * present * .26
		r.rotation.x -= present * 1.31
		r.rotation.z = -.32 * side * present
		other.rotation.x += present * .42
		l.rotation.x -= present * .52
		item.rotation.x += present * .52
	if act == "measure":
		other.rotation.x -= (.33 + .28 * sin(period * 4.)) * activity
		r.rotation.y = -.6 * activity
		item.rotation.y = .38 * rhythm * activity
	else:
		r.rotation.y = 0.
		item.rotation.y = 0.
	if item.get_child_count():
		item.get_child(0).visible = watch >= 2
