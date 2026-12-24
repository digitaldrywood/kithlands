extends SceneTree

class TestSky extends Node3D:
	var noise := NoiseTexture2D.new()
	var surfaces: Array[ShaderMaterial] = []
	var current := 0


var land := preload("res://frontier.gd").new()
var failed := false


func _initialize() -> void:
	_run.call_deferred()


func check(ok: bool, message: String) -> void:
	if not ok:
		push_error(message)
		failed = true


func _run() -> void:
	var sky := TestSky.new()
	root.add_child(sky)
	root.add_child(land)
	var world: Dictionary = JSON.parse_string(FileAccess.get_file_as_string("res://../shared/field_frontier.json"))
	land.setup(world, sky)
	land._initialize_land()
	for hz in [30, 60, 120]:
		land.refresh({})
		_call_for_help(hz)
		var rescued := []
		for pair in [["cf03", "cf04", "Warden"], ["cf07", "cf08", "Miner"], ["cf11", "cf14", "Courier"]]:
			rescued.append(pair[0])
			_leg(pair[0], pair[1], pair[2], rescued, hz)
		_return(rescued, hz)
		_crossing(hz)
	land.free()
	sky.free()
	quit(1 if failed else 0)


func _call_for_help(hz: int) -> void:
	for uid in land.LANDINGS:
		var host: Dictionary = land._markers[uid].actor
		var rig: Node3D = host.rig
		var hand: MeshInstance3D = host.hand
		var player: Vector3 = host.home + Vector3.BACK * 2.
		land.residents.visitor_face = player + Vector3.UP * 1.65
		land.residents._end_greeting(host)
		rig.show()
		rig.rotation.y = 0.
		var reach := 0.
		var radius := 0.
		var center := hand.get_aabb().get_center()
		for frame in hz + 1:
			var t := float(frame) / hz
			land.residents._greet(host, player, t, 1. / hz)
			var point := hand.to_global(center) - rig.global_position
			reach = maxf(reach, point.z)
			radius = maxf(radius, Vector2(point.x, point.z).length())
		print("%s %d Hz reach %.3f radius %.3f" % [uid, hz, reach, radius])
		check(reach > .34 and radius < .75, uid + " hand must reach toward visitor inside bars")
		var opened := hand.get_blend_shape_value(0)
		check(opened > .68, uid + " closed palm during appeal")
		var target := {"x": player.x, "z": player.z}
		land.refresh({"frontier": {"rescued": [uid], "crew": target}})
		check(not host.captive and not land._markers[uid].cage.visible, uid + " still captive")
		for frame in hz:
			land.residents._rescue(host, player, 1. + float(frame) / hz, 1. / hz)
			if frame == 0:
				check(absf(hand.get_blend_shape_value(0) - opened) < .05, uid + " palm snapped on release")
		check(not host.has("departure") and hand.get_blend_shape_value(0) < .01, uid + " still signalling")
		land.refresh({})
		check(host.captive and land._markers[uid].cage.visible, uid + " failed to reset")
		land.residents.visitor_face = Vector3.INF
		rig.hide()


func _leg(uid: String, landing: String, role: String, rescued: Array, hz: int) -> void:
	var actor: Dictionary = land._markers[uid].actor
	var rig: Node3D = actor.rig
	var target: Vector3 = land._markers[landing].position
	var heading := (target - Vector3(land._markers[uid].position)).normalized()
	var stage := landing.trim_prefix("cf").to_int()
	var dt := 1. / hz
	var label := "%s %d Hz" % [uid, hz]
	check(actor.role == role, label + " wearing the wrong uniform")
	if uid == "cf11":
		for waiting in [12, 13]:
			land.refresh({"frontier": {"stage": waiting, "rescued": rescued}})
			check(not actor.has("rescue_target") and rig.position == land._markers[uid].home, "Scouts left before bridge repair")
	var peak := 0.
	var slid := 0.
	var feet := {}
	var visitor := target + Vector3.UP * 1.8
	for frame in hz * 6:
		var t := frame * dt
		var before := rig.position
		if frame < hz:
			var at := target - heading * (4.8 + 5.2 * (1. - t))
			land.refresh({"frontier": {"stage": stage, "rescued": rescued, "crew": {"x": at.x, "z": at.z}}})
		elif frame == hz:
			land.refresh({"frontier": {"stage": stage + 1, "rescued": rescued}})
		land.residents._rescue(actor, visitor, t, dt)
		land.residents._ground(actor, visitor)
		if frame == hz / 2 or frame == hz * 5:
			check(actor.prop.visible and actor.prop.mesh == land.residents._mesh_cache[role + "Work"], label + " missing crew equipment")
		if frame > 0:
			peak = maxf(peak, before.distance_to(rig.position) * hz)
		if t >= 5.:
			check(not actor.has("pivot"), label + " still turning")
			for leg in actor.get("legs", []):
				var sole: Vector3 = leg.shoe.global_transform * leg.correction * (Vector3.UP * leg.shoe.get_aabb().position.y)
				if not feet.has(leg):
					feet[leg] = sole
				slid = maxf(slid, sole.distance_to(feet[leg]))
	print("%s peak %.3f m/s, settled slip %.5f m" % [label, peak, slid])
	check(peak > 4. and peak < 7., label + " skipped a step")
	check(actor.contact.swim != null or feet.size() == 2, label + " missing foot placement")
	check(slid < .01, label + " feet sliding after arrival")
	check(actor.home.distance_to(target) < 4. and rig.position.distance_to(actor.home) < .002, label + " failed to settle")
	check(rig.visible and absf(rig.position.y) < .001, label + " jumped with player or vanished")


func _return(rescued: Array, hz: int) -> void:
	land.refresh({})
	land.refresh({"frontier": {"stage": 1, "done": true, "rescued": rescued, "repaired": ["cf15"]}})
	for uid in land.LANDINGS:
		var actor: Dictionary = land._markers[uid].actor
		var target: Vector3 = land._markers[land.LANDINGS[uid]].position
		land.residents.follow(target)
		check(actor.rig.visible and actor.rig.position.distance_to(target) < 4., uid + " missing after postgame reload")
	var data := {"stage": 15, "next_site": "cf02", "rescued": rescued, "repaired": ["cf15"], "pilot": {"x": 561.75, "z": -119.72}}
	land.refresh({"frontier": data})
	var pilot: Dictionary = land._pilot
	land.residents.follow(pilot.rig.position)
	check(pilot.talk_site == "cf02", "Missing pilot interaction")
	data.bell = true
	data.next_site = "cf01"
	data.stage = 16
	data.pilot.x -= 5.
	land.refresh({"frontier": data})
	var start: Vector3 = pilot.rig.position
	var parked := land.residents.visitor_bounds(start.lerp(pilot.rescue_target, .5))
	var gap := INF
	for frame in 3 * hz:
		land.residents._rescue(pilot, start, float(frame) / hz, 1. / hz, [parked])
		var pos := Vector2(pilot.rig.position.x, pilot.rig.position.z)
		gap = minf(gap, pos.distance_to(pos.clamp(parked.position, parked.end)))
		if frame == 0:
			check(start.distance_to(pilot.rig.position) < .25, "Pilot snapped on departure")
	print("pilot %d Hz passing gap %.3f" % [hz, gap])
	check(gap > .3, "Pilot crossed the party")
	check(not pilot.has("talk_site") and pilot.rig.position.distance_to(pilot.rescue_target) < .002, "Pilot missed the bell route")
	data.erase("pilot")
	land.refresh({"frontier": data})
	land.residents.follow(start)
	check(not pilot.rig.visible, "Pilot remained visible after the voyage")


func _crossing(hz: int) -> void:
	var mount := preload("res://field_mount.gd").new()
	root.add_child(mount)
	check(mount.setup("bay"), "missing crossing mount")
	mount.rotation.y = .4
	var dt := 1. / hz
	for uid in land.LANDINGS:
		var actor: Dictionary = land._markers[uid].actor
		var rig: Node3D = actor.rig
		var home: Vector3 = actor.home
		var direction := Vector3.RIGHT if uid == "cf03" else Vector3.LEFT
		var start := home - direction * 12.
		mount.position = start + direction * 6.
		rig.hide()
		var gap := INF
		var peak := 0.
		for frame in 7 * hz:
			var before := rig.position
			actor.rescue_target = start + direction * minf(12., floorf(10. * frame * dt) * .52)
			var visitors: Array[Rect2] = [land.residents.visitor_bounds(mount.position)]
			mount.advance(dt, Vector3.ZERO)
			mount.append_footprint(visitors)
			if frame < 4 * hz:
				visitors.append(land.residents.visitor_bounds(home))
			land.residents._rescue(actor, home, frame * dt, dt, visitors)
			land.residents._ground(actor, home)
			if frame > 0:
				peak = maxf(peak, before.distance_to(rig.position) * hz)
			for box in visitors:
				var at := Vector2(rig.position.x, rig.position.z)
				gap = minf(gap, at.distance_to(at.clamp(box.position, box.end)))
		var label := "%s %d Hz passing gap %.3f speed %.3f" % [uid, hz, gap, peak]
		print(label)
		check(gap > .3 and peak < 8., label)
		check(rig.position.distance_to(home) < .002, label + " missed landing")
		rig.hide()
		land.residents.follow(home, false, [land.residents.visitor_bounds(home)])
		check(rig.visible and rig.position.distance_to(home) > .66, label + " reloaded inside the party")
	mount.free()
