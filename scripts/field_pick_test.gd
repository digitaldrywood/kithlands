extends SceneTree
const Pick := preload("res://field_pick.gd")


class Roadside extends Node3D:
	var materials := {"Craft": null}
	var station_meshes := {}
	var ember_cloth: MeshInstance3D
	var footing := self

	func _scenery(mesh: MeshInstance3D) -> void:
		add_child(mesh)

	func height(_at: Vector3) -> float:
		return .4


class Foe extends Node3D:
	var actor_id := "near"
	var anchor_height := 2.4
	var down := false
	var hostile := true
	var badge := Label3D.new()

	func _init() -> void:
		add_child(badge)
		badge.position.y = anchor_height


func _initialize() -> void:
	call_deferred("_test")


func _test_dials(camera: Camera3D) -> void:
	var origin := Vector3(350., 0., -26.)
	var focus := origin + Vector3.UP * 1.4
	for angle: float in [0., 1.57, 3.14]:
		camera.position = focus + Vector3(0, 2., 5.).rotated(Vector3.UP, angle)
		camera.look_at(focus)
		for tree: String in ["elm_key", "ash_key", "yew_key"]:
			for touch in [false, true]:
				for side: float in [-1., 1.]:
					var curve := preload("res://heartwood.gd").trunk(tree, side)
					var joint := curve[0].bezier_interpolate(curve[1], curve[2], curve[3], .71)
					var click := camera.unproject_position(origin + joint)
					assert(Pick.dial(camera, click, origin, tree, false, touch) < 4.)
				var prism := camera.unproject_position(origin + Vector3(0, 1.1, -.36))
				assert(Pick.dial(camera, prism, origin, tree, false, touch) < 1.)
				var flame := camera.unproject_position(origin + Vector3(0, 2.1, -.36))
				assert(Pick.dial(camera, flame, origin, tree, true, touch) < 1.)
				var empty := camera.unproject_position(focus + camera.global_basis.x * 3.)
				assert(Pick.dial(camera, empty, origin, tree, true, touch) == INF)
	camera.look_at(camera.position + Vector3.BACK)
	assert(Pick.dial(camera, Vector2.ZERO, origin, "elm_key", true, true) == INF)


func _test_orchard(camera: Camera3D) -> void:
	var road := Roadside.new()
	root.add_child(road)
	var details := {
		"vane": [Vector3(-.37, 4.66, -.75), Vector3(0., 2., -.75)],
		"tram": [Vector3(0., 2.84, -1.53), Vector3(0., .84, -.76)],
		"bin": [Vector3(0., 1.17, -.74)]
	}
	var index := 0
	for key in details:
		var id := "toll_pier_coal_" + str(key)
		var base := Vector3(index * 20., .4, 1034.)
		index += 1
		preload("res://wild_coal.gd").place(road, {"id": id, "x": base.x, "z": base.z})
		for yaw: float in [0., 1.34, 3.14]:
			camera.position = base + Vector3(0., 5., 10.).rotated(Vector3.UP, yaw)
			camera.look_at(base + Vector3.UP * 2.)
			for offset: Vector3 in details[key]:
				var at := camera.unproject_position(base + offset)
				assert(Pick.station(camera, at, road.station_meshes, [id], base) == id)
				assert(Pick.station(camera, at, road.station_meshes, [], base) == "")
				assert(Pick.station(camera, at, road.station_meshes, [id], Vector3.ZERO) == "")
			var air := camera.unproject_position(base + Vector3(.8, 2.35, -.75))
			if key == "vane":
				assert(Pick.station(camera, air, road.station_meshes, [id], base) == "")
	var pump := "toll_pier_coal_leat_feed"
	var pump_base := Vector3(0., .4, 1100.)
	const Orchard := preload("res://wild_coal.gd")
	Orchard.place(road, {"id": pump, "x": pump_base.x, "z": pump_base.z})
	camera.position = pump_base + Vector3(0., 5., 10.)
	camera.look_at(pump_base + Vector3.UP * 2.)
	var glass := camera.unproject_position(pump_base + Vector3(0., 2., -.34))
	assert(Pick.station(camera, glass, road.station_meshes, [pump], pump_base) == pump)
	for level in [0, 2, 4, 6, 8, 0, 5]:
		Orchard.refresh(road, {"coal_level": level} if level else {})
		var lit := 0
		for row in road.get_meta("leat_effects"):
			if row[0].visible:
				lit += 1
				assert(row[2] == level)
		assert(lit == (1 if level else 0))
	var cloth := {"x": 91., "z": 1097., "radius": 5.2, "wide": true}
	Orchard.refresh(road, {"ember_cloth": cloth})
	var wide := road.ember_cloth
	assert(wide.visible and wide.position.is_equal_approx(Vector3(91., .4, 1097.)))
	assert(absf(wide.get_child(0).mesh.get_aabb().size.x - 10.4) < .15)
	Orchard.refresh(road, {"ember_cloth": cloth.duplicate()})
	assert(road.ember_cloth == wide)
	cloth.limit = 40
	cloth.remaining = 10
	Orchard.refresh(road, {"ember_cloth": cloth})
	assert(road.ember_cloth == wide)
	assert(wide.get_child(0).material_override.get_shader_parameter("remaining") == .25)
	cloth.spent = true
	Orchard.refresh(road, {"ember_cloth": cloth})
	assert(wide.is_queued_for_deletion() and not wide.visible)
	assert(road.ember_cloth.mesh.get_aabb().size.y < wide.mesh.get_aabb().size.y)
	Orchard.refresh(road, {"ember_cloth": {"x": 35., "z": 1162., "radius": 2.6}})
	var tight := road.ember_cloth
	assert(absf(tight.get_child(0).mesh.get_aabb().size.x - 5.2) < .15)
	Orchard.refresh(road, {})
	assert(tight.is_queued_for_deletion() and road.ember_cloth == null)
	road.free()


func _test_story_object(camera: Camera3D) -> void:
	var jar := AABB(Vector3(-.55, 0., -1.2), Vector3(1.1, 1.2, 1.08))
	for angle: float in [0., 1.57, 3.14]:
		for distance: float in [4., 11.]:
			camera.position = Vector3(0., 2.7, distance).rotated(Vector3.UP, angle)
			camera.look_at(Vector3.ZERO)
			for touch in [false, true]:
				for spot: Vector3 in [jar.get_center(), jar.position, jar.end]:
					assert(Pick.story_object(camera, camera.unproject_position(spot), jar, touch))
				var away := camera.unproject_position(jar.get_center() + camera.global_basis.x * 2.)
				assert(not Pick.story_object(camera, away, jar, touch))
	camera.look_at(camera.position + Vector3.BACK)
	assert(not Pick.story_object(camera, Vector2.ZERO, jar, true))


func _test_station(camera: Camera3D) -> void:
	var guide := preload("res://field_fellow.gd").new()
	root.add_child(guide)
	guide.record({"id": "aid_pier", "x": 0., "z": 1.18})
	guide._guide = {"station": "grain", "pickup": "aid_pier"}
	guide._station(false)
	for angle: float in [-.7, 0., 2.9]:
		camera.position = Vector3(0., 3., 8.).rotated(Vector3.UP, angle)
		camera.look_at(Vector3.ZERO)
		var station := guide.station_screen_rect(camera, ["aid_pier"])
		var bounds := guide._bench.global_transform * guide._bench.get_aabb()
		for i in 8:
			assert(station.grow(.01).has_point(camera.unproject_position(bounds.get_endpoint(i))))
		assert(not guide.station_screen_rect(camera, ["aid_gate"]).has_area())
		for touch in [false, true]:
			var hit := camera.unproject_position(Vector3(.42, 1.25, 0.))
			assert(guide.pick_station(camera, hit, ["aid_pier"], touch) == "aid_pier")
			assert(guide.pick_station(camera, hit, ["aid_gate"], touch).is_empty())
			var away := camera.unproject_position(camera.global_basis.x * 2.)
			assert(guide.pick_station(camera, away, ["aid_pier"], touch).is_empty())
	camera.look_at(camera.position + camera.position.normalized())
	assert(not guide.station_screen_rect(camera, ["aid_pier"]).has_area())
	camera.look_at(Vector3.ZERO)
	guide._station(true)
	assert(not guide.station_screen_rect(camera, ["aid_pier"]).has_area())
	assert(guide.pick_station(camera, camera.unproject_position(Vector3.UP), ["aid_pier"], true).is_empty())
	var frame := {
		"fellow": {"active": true, "name": "Guide", "cue": "Wait", "mode": "pulse"},
		"story": {"action": "use:aid_pier"}, "combat": false
	}
	guide.refresh(frame, false)
	var target := guide._ring.global_position
	for touch in [false, true]:
		var edge := camera.unproject_position(target + Vector3.RIGHT * .8)
		assert(guide.pick_station(camera, edge, ["aid_pier"], touch) == "aid_pier")
		assert(guide.pick_station(camera, edge, ["aid_gate"], touch).is_empty())
		assert(guide.pick_station(camera, camera.unproject_position(target + Vector3.RIGHT * 1.2), ["aid_pier"], touch).is_empty())
	frame.combat = true
	guide.refresh(frame, false)
	assert(guide.pick_station(camera, camera.unproject_position(target), ["aid_pier"], false).is_empty())
	guide.free()


func _test_shoal(camera: Camera3D) -> void:
	var pool := MeshInstance3D.new()
	var water := PlaneMesh.new()
	water.size = Vector2(1.58, 1.58)
	pool.mesh = water
	pool.visibility_range_end = 28.
	root.add_child(pool)
	for yaw: float in [0., 1.6, 3.1]:
		for depth: float in [5., 14., 25.1, 27.9]:
			camera.position = Vector3(0., .4, 1.).normalized().rotated(Vector3.UP, yaw) * depth
			camera.look_at(Vector3.ZERO)
			var center := camera.unproject_position(Vector3.ZERO)
			var edge := camera.unproject_position(camera.global_basis.x * .54)
			for touch in [false, true]:
				assert(Pick.shoal(camera, center, pool, touch) == 0.)
				assert(is_finite(Pick.shoal(camera, edge, pool, touch)))
				assert(is_inf(Pick.shoal(camera, center + Vector2.UP * 180., pool, touch)))
			pool.hide()
			assert(is_inf(Pick.shoal(camera, center, pool, true)))
			pool.show()
			camera.look_at(camera.position * 2.)
			assert(is_inf(Pick.shoal(camera, center, pool, false)))
	camera.position = Vector3(0., 1., 28.)
	camera.look_at(Vector3.ZERO)
	assert(is_inf(Pick.shoal(camera, camera.unproject_position(Vector3.ZERO), pool, true)))
	pool.free()


func _test_supplies(camera: Camera3D) -> void:
	const Expedition = preload("res://expedition.gd")
	var bases := {"aid_first": Vector3(-2., .35, 0.), "aid_second": Vector3(2., -.4, 0.)}
	for angle: float in [-.7, 0., 2.9]:
		for distance: float in [4., 12.]:
			camera.position = Vector3(0., 2., distance).rotated(Vector3.UP, angle)
			camera.look_at(Vector3.ZERO)
			for touch in [false, true]:
				for id in bases:
					var hit := camera.unproject_position(bases[id] + Vector3(.2, .12, 0.))
					assert(Expedition.pick_supply(camera, hit, bases, touch) == id)
				var ground := camera.unproject_position(Vector3.ZERO)
				assert(Expedition.pick_supply(camera, ground, bases, touch).is_empty())
	camera.look_at(camera.position + Vector3.BACK)
	assert(Expedition.pick_supply(camera, Vector2.ZERO, bases, true).is_empty())


func _test_host(camera: Camera3D) -> void:
	var town := preload("res://region_residents.gd").new()
	root.add_child(town)
	for race in ["alden", "brin", "sol"]:
		var host := {"id": "host", "kind": "detour", "prop": "npc", "x": 4., "z": 9.}
		town.populate(race, [host], [])
		var person := town.locals.back() as Dictionary
		var rig: Node3D = person.rig
		rig.position.y = 1.4
		var feet := rig.global_position
		var center := feet + Vector3.UP
		for angle: float in [0., 1.57, 3.14]:
			for distance: float in [3., 14.]:
				camera.position = center + Vector3(0, 2., distance).rotated(Vector3.UP, angle)
				camera.look_at(center)
				for touch in [false, true]:
					var reserved := Pick.host_area(camera, town.locals, host.id, touch)
					for height: float in [.1, .55, 1.05, 1.72]:
						var click := camera.unproject_position(feet + rig.global_basis.y * height)
						assert(Pick.host(camera, town.locals, click, touch) == host.id)
						assert(reserved.has_point(click))
					var empty := camera.unproject_position(center + camera.global_basis.x * 2.)
					assert(Pick.host(camera, town.locals, empty, touch) == "")
		rig.hide()
		assert(not Pick.host_area(camera, town.locals, host.id, true).has_area())
		assert(Pick.host(camera, town.locals, camera.unproject_position(center), true) == "")
		town.unload(race)
	town.free()


func _test_dialogue_motion() -> void:
	const Expedition = preload("res://expedition.gd")
	var goal := Vector3(-1.25, -9., .45)
	for hz: int in [30, 60, 120]:
		var motion := Expedition.DialogueMotion.new()
		var dt := 1. / hz
		var peak := 0.
		var initial := 0.
		for frame in hz:
			var previous := motion.yaw
			motion.follow(goal, 1., dt)
			var speed := (motion.yaw - previous) * hz
			assert(speed >= 0. and motion.yaw <= 1.)
			assert(motion.offset.distance_to(goal * motion.yaw) < .001)
			peak = maxf(peak, speed)
			if frame == 0:
				initial = motion.yaw
			if frame == hz / 2:
				assert(motion.yaw > .99)
		print("Dialogue %d Hz first %.4f peak %.2f" % [hz, initial, peak])
		assert(initial < .09 and peak < 5.3)
		motion.follow(Vector3.ZERO, 0., dt)
		assert(motion.yaw > .91)
		motion.reset()
		motion.follow(goal, 1., .4)
		assert(motion.yaw < .2)
		var interrupted := motion.yaw
		for frame in hz:
			motion.follow(Vector3.ZERO, 0., dt)
			assert(motion.yaw >= 0. and motion.yaw <= interrupted)
			interrupted = motion.yaw
		assert(motion.offset.length() < .001)
		motion.reset()
		assert(motion.offset == Vector3.ZERO and motion.yaw == 0.)


func _test_dialogue_view() -> void:
	const Expedition = preload("res://expedition.gd")
	var frame := SubViewport.new()
	root.add_child(frame)
	var camera := Camera3D.new()
	frame.add_child(camera)
	camera.fov = 37.
	var checks := 0
	for size: Vector2i in [Vector2i(1280, 720), Vector2i(1024, 768), Vector2i(1440, 900), Vector2i(720, 1152), Vector2i(820, 1180)]:
		var page := Rect2(22., 12., 460., size.y - 24.) if size.x > size.y else Rect2(32., size.y * .32, size.x - 64., size.y * .65)
		frame.size = size
		for zoom: float in [.37, .66, 1.]:
			var arm := Vector3(-4.4, 2. if zoom < .5 else 8., 11.65) * zoom
			var visitor := Vector3.UP * .6
			for i in 16:
				for distance: float in [1., 2., 3.5]:
					var speaker := Vector3.FORWARD.rotated(Vector3.UP, TAU * i / 16.) * distance + Vector3.UP * 1.1
					var turn := Expedition.dialogue_turn(arm, speaker - visitor)
					var framing := arm.rotated(Vector3.UP, turn)
					var across := Vector3.UP.cross(framing).normalized()
					assert(absf((speaker - visitor).dot(across)) >= minf(.92 * distance, 1.08) - .001)
					var offset := Expedition.dialogue_clearance(framing, visitor, speaker, size, page, camera.fov)
					if size.x > size.y and zoom == 1. and distance <= 2.:
						assert(offset.y < -4.)
					assert(framing.length() + offset.y >= minf(5.4, framing.length()) - .001)
					var focus := across * offset.x
					focus += framing.cross(across).normalized() * offset.z
					camera.position = focus + framing + framing.normalized() * offset.y
					camera.look_at(focus)
					for face: Vector3 in [visitor, speaker]:
						var pixel := camera.unproject_position(face)
						assert(pixel.x > 0. and pixel.x < size.x and pixel.y > 0. and pixel.y < size.y)
						assert(pixel.x > page.end.x if size.x > size.y else pixel.y < page.position.y)
					checks += 1
	assert(Expedition.dialogue_clearance(Vector3.BACK * 5., Vector3.ZERO, Vector3.LEFT, Vector2(720, 1280), Rect2(30, 12, 660, 1256), 37.) == Vector3.ZERO)
	assert(Expedition.dialogue_clearance(Vector3.BACK * 5., Vector3.ZERO, Vector3.LEFT, Vector2(1280, 720), Rect2(30, 12, 900, 696), 37.) == Vector3.ZERO)
	print("Dialogue framing checked ", checks, " camera positions")
	frame.free()


func _test_orbit_tilt() -> void:
	const Expedition = preload("res://expedition.gd")
	for height in [1.95, 3., 4.8, 8.25]:
		var elevation := asin(Vector3(-4.4, height, 11.65).normalized().y)
		var limit := maxf(.12 - elevation, -.4)
		var angle := Expedition.orbit_tilt(0., -.8, elevation)
		assert(is_equal_approx(angle, limit))
		for step in 10:
			angle = Expedition.orbit_tilt(angle, -.04, elevation)
		assert(is_equal_approx(Expedition.orbit_tilt(angle, .004, elevation), limit + .004))
		assert(is_equal_approx(Expedition.orbit_tilt(-.4, .004, elevation), limit + .004))
		assert(is_equal_approx(Expedition.orbit_tilt(-.4, 0., elevation), -.4))
		assert(is_equal_approx(Expedition.orbit_tilt(.62, .08, elevation), .63))


func _test_scout_view() -> void:
	const Expedition = preload("res://expedition.gd")
	var eye := Vector3(-4.4, 0., 11.65).normalized()
	for elevation: float in [.58, 1.08]:
		var arm := eye.rotated(eye.cross(Vector3.UP).normalized(), elevation) * 15.
		var rim := eye * 4.3 - Vector3.UP * .5
		var fit := Expedition.warning_clearance(arm, 1., rim, .82, 37.)
		var axis := arm.normalized()
		var shifted := rim - eye * fit.x
		var depth := arm.length() * (1. + fit.y) - shifted.dot(axis)
		var projected := .5 - shifted.dot(Vector3.UP.slide(axis).normalized()) / (2. * tan(deg_to_rad(18.5)) * depth)
		assert(projected <= .82001)
		assert(Expedition.warning_clearance(arm, 1., eye, .82, 37.) == Vector2.ZERO)
		assert(Expedition.warning_clearance(arm, 1., eye * 20., .82, 37.).is_equal_approx(Vector2(.65, .24)))
	for direction in [eye, -eye]:
		assert(Expedition.melee_clearance(direction * 1.5, eye, .58) > .48)
		assert(Expedition.melee_clearance(direction * 4., eye, .58) == 0.)
		assert(Expedition.melee_clearance(direction * 1.5, eye, 1.12) == 0.)
	assert(Expedition.melee_clearance(eye.cross(Vector3.UP) * 1.5, eye, .58) == 0.)
	assert(Expedition.melee_clearance(Vector3.ZERO, eye, .58) == 0.)
	var blocker := eye * 1.7 - Vector3.UP * .78
	var lift_near := Expedition.companion_clearance(blocker, eye, Vector3.ONE, .35)
	assert(lift_near > .34 and lift_near <= .55)
	assert(Expedition.companion_clearance(blocker, eye, Vector3.ONE, .92) == 0.)
	assert(Expedition.companion_clearance(blocker + eye.cross(Vector3.UP), eye, Vector3.ONE, .35) == 0.)
	assert(Expedition.companion_clearance(-blocker, eye, Vector3.ONE, .35) == 0.)
	assert(Expedition.companion_clearance(eye * 4.1, eye, Vector3.ONE, .35) == 0.)
	assert(Expedition.companion_clearance(blocker, eye, Vector3.ONE * .6, .35) == 0.)
	var frame := SubViewport.new()
	root.add_child(frame)
	var camera := Camera3D.new()
	frame.add_child(camera)
	camera.fov = 37.
	var focus := Vector3(0, .52, -.45)
	for size: Vector2i in [Vector2i(1280, 720), Vector2i(820, 1180), Vector2i(768, 1024)]:
		frame.size = size
		for distance: float in [3., 6., 9., 13.9]:
			for i in 12:
				var enemy := Vector3.FORWARD.rotated(Vector3.UP, i * TAU / 12.) * distance
				var goal := Expedition.scout_view(-enemy, size.aspect())
				var scout_eye := eye.rotated(Vector3.UP, goal.x)
				var approach := enemy.normalized() * 1.5
				var lift := Expedition.melee_clearance(approach, scout_eye, .58, goal, true)
				assert(Expedition.melee_clearance(approach, scout_eye, .58, goal, false) == 0.)
				assert(Expedition.melee_clearance(enemy.normalized() * 12., scout_eye, .58, goal, true) == 0.)
				if distance >= 9.:
					assert(is_equal_approx(.58 + goal.y + lift, 1.08))
				var arm := Vector3(-4.4, 8.25, 11.65).rotated(Vector3.UP, goal.x)
				arm = arm.rotated(arm.cross(Vector3.UP).normalized(), goal.y)
				camera.position = focus + arm * .8
				camera.look_at(focus)
				var aim := camera.unproject_position(enemy + Vector3.UP * .9) / Vector2(size)
				assert(aim.y > .17 and aim.y < .6, str(size, distance, aim))
				if size.x < size.y:
					assert(aim.x > .52 and aim.x < .85 and aim.y > .26, str(size, distance, aim))
				else:
					assert(aim.x < .49 and aim.x > .27, str(size, distance, aim))
		var card := Rect2(468, 14, 344, 144) if size.x > size.y else Rect2(310, 128, 344, 144)
		var sheet := Vector2(size) if size.x > size.y else Vector2(size) * 672. / size.x
		var arm := Vector3(-4.4, 8.25, 11.65) * .8
		var head := Vector3(4.4, 0., -11.65).normalized() * 6. + Vector3.UP * 2.1
		var lift := Expedition.scout_clearance(arm, head - focus, -focus, sheet, card, camera.fov)
		assert(lift.x > 0.)
		var shifted := focus + arm.cross(Vector3.UP.cross(arm)).normalized() * lift.x
		camera.position = shifted + arm + arm.normalized() * lift.y
		camera.look_at(shifted)
		var crown := camera.unproject_position(head) * sheet / Vector2(size)
		var boots := camera.unproject_position(Vector3.ZERO) * sheet / Vector2(size)
		assert(crown.y > card.end.y and boots.y <= sheet.y * .771, str(size, crown, boots))
		assert(Expedition.scout_clearance(arm, arm * 2., -focus, sheet, card, camera.fov) == Vector3.ZERO)
		assert(Expedition.scout_clearance(arm, Vector3.RIGHT * 12., -focus, sheet, card, camera.fov) == Vector3.ZERO)
		if sheet.x < sheet.y:
			var guide := Rect2(0, 0, 306, 390)
			var right := Vector3.UP.cross(arm).normalized()
			var left := head - right * 1.25
			var offset := Expedition.scout_clearance(arm, left - focus, -focus, sheet, card, camera.fov, guide)
			shifted = focus + arm.cross(right).normalized() * offset.x - right * offset.z
			camera.position = shifted + arm + arm.normalized() * offset.y
			camera.look_at(shifted)
			crown = camera.unproject_position(left) * sheet / Vector2(size)
			boots = camera.unproject_position(Vector3.ZERO) * sheet / Vector2(size)
			assert(crown.x > guide.end.x + 48. and crown.y > card.end.y and boots.x <= sheet.x * .776, str(crown, boots))
			var queen := Vector3(-1.2, 2.65, -6.5)
			var full := arm / .8
			var clearance := Expedition.scout_clearance(full, queen - focus, -focus, sheet, card, camera.fov, guide)
			shifted = focus + full.cross(right).normalized() * clearance.x - right * clearance.z
			camera.position = shifted + full + full.normalized() * clearance.y
			camera.look_at(shifted)
			crown = camera.unproject_position(queen) * sheet / Vector2(size)
			boots = camera.unproject_position(Vector3.ZERO) * sheet / Vector2(size)
			assert(not guide.has_point(crown) and not card.has_point(crown), str(size, crown))
			assert(boots.x < sheet.x * .776 and boots.y < sheet.y * .771, str(size, boots))
	frame.queue_free()


func _test_wing_surfaces() -> void:
	var mesh := ArrayMesh.new()
	var data := []
	data.resize(Mesh.ARRAY_MAX)
	data[Mesh.ARRAY_VERTEX] = PackedVector3Array([Vector3.ZERO, Vector3.UP, Vector3.RIGHT])
	mesh.add_surface_from_arrays(Mesh.PRIMITIVE_TRIANGLES, data)
	data[Mesh.ARRAY_INDEX] = PackedInt32Array([1, 2, 0])
	mesh.add_surface_from_arrays(Mesh.PRIMITIVE_TRIANGLES, data)
	data[Mesh.ARRAY_INDEX] = PackedInt32Array([0, 2])
	mesh.add_surface_from_arrays(Mesh.PRIMITIVE_LINES, data)
	var shape := Pick.WingSurface.new(mesh)
	assert(shape.indices == PackedInt32Array([0, 1, 2, 4, 5, 3]))


func _test_wings() -> void:
	_test_wing_surfaces()
	var stage := SubViewport.new()
	stage.size = Vector2i(1280, 720)
	root.add_child(stage)
	var camera := Camera3D.new()
	stage.add_child(camera)
	for kind in ["bat", "boss"]:
		var actor := preload("res://field_actor.gd").new()
		stage.add_child(actor)
		actor.spawn({"id": "flyer", "kind": kind, "x": 0., "z": 0.}, true)
		actor.rotation = Vector3.ZERO
		actor.rig.rotation = Vector3.ZERO
		actor.badge.hide()
		var focus := Vector3.UP * actor.anchor_height * .5
		camera.position = focus + Vector3(0., .4, 2.5)
		camera.look_at(focus)
		for side in ["WingL", "WingR"]:
			var wing := actor.body.get_node(side) as MeshInstance3D
			var ray := Vector3(-.65 if side == "WingL" else .65, .04, 2.)
			var hit := wing.mesh.generate_triangle_mesh().intersect_ray(ray, Vector3.FORWARD)
			assert(not hit.is_empty(), kind + side)
			for beat: float in [-.45, .44]:
				wing.rotation.z = beat
				var mouse := camera.unproject_position(wing.to_global(hit.position))
				for touch in [false, true]:
					assert(Pick.enemy(camera, [actor], mouse, 1., touch) == "flyer", kind + side)
					wing.hide()
					assert(Pick.enemy(camera, [actor], mouse, 1., touch) == "")
					wing.show()
			if kind == "bat":
				var shape: Pick.WingSurface = wing.get_meta("flexible_wing")
				var faces := wing.mesh.get_faces()
				assert(shape.indices.size() == faces.size())
				for i in faces.size():
					assert(shape.points[shape.indices[i]].distance_to(faces[i]) < .0001)
				var sign_x := -1. if side == "WingL" else 1.
				var tip := Vector3(.93 * sign_x, .18, -.17)
				var wrist := Vector3(.39 * sign_x, .35, tip.z)
				for beat: float in [-.68, .68]:
					wing.rotation.z = beat
					var folded := wrist + (tip - wrist).rotated(Vector3.BACK, -sin(beat) * .54 * 1.37)
					var visible := camera.unproject_position(wing.to_global(folded))
					var empty := camera.unproject_position(wing.to_global(tip))
					for touch in [false, true]:
						assert(Pick.enemy(camera, [actor], visible, 1., touch) == "flyer", side + " missed bent tip")
						assert(Pick.enemy(camera, [actor], empty, 1., touch) == "", side + " hit empty air")
		actor.free()
	stage.free()


func _test_hover_placement() -> void:
	const Reticle := preload("res://field_reticle.gd")
	var area := Rect2(8, 8, 1264, 704)
	var size := Vector2(310, 63)
	var center := area.get_center()
	var right := Reticle.preview_rect(area, center, center, size, [])
	assert(right.position.x > center.x and area.encloses(right))
	var left := Reticle.preview_rect(area, center, center, size, [right])
	assert(left.end.x < center.x and area.encloses(left))
	var below := Reticle.preview_rect(area, center, left.get_center(), size, [right])
	assert(below.position.y > center.y and area.encloses(below))
	assert(not Reticle.preview_rect(area, center, center, size, [area]).has_area())
	assert(not Reticle.preview_rect(area, center, center, area.size * 2., []).has_area())
	for corner in [area.position, area.end, Vector2(area.end.x, 8), Vector2(8, area.end.y)]:
		var rect := Reticle.preview_rect(area, corner, corner, size, [])
		assert(rect.has_area() and area.encloses(rect) and not rect.has_point(corner))


func _test() -> void:
	_test_hover_placement()
	_test_dialogue_motion()
	_test_dialogue_view()
	_test_scout_view()
	_test_orbit_tilt()
	var camera := Camera3D.new()
	root.add_child(camera)
	var close := Foe.new()
	var far := Foe.new()
	far.actor_id = "far"
	root.add_child(close)
	root.add_child(far)
	await process_frame
	_test_wings()
	for yaw in [0., 1.57, 3.14]:
		var center := Vector3.UP * 1.2
		camera.position = center + Vector3(0, 3, 7).rotated(Vector3.UP, yaw)
		camera.look_at(center)
		far.position = -camera.global_basis.z * 3.
		var spot := camera.unproject_position(center)
		for touch in [false, true]:
			for actors in [[far, close], [close, far]]:
				assert(Pick.enemy(camera, actors, spot, 1., touch) == "near")
				close.down = true
				assert(Pick.enemy(camera, actors, spot, 1., touch) == "far")
				close.down = false
				close.hide()
				assert(Pick.enemy(camera, actors, spot, 1., touch) == "far")
				close.show()
		far.position = camera.position + camera.global_basis.z * 5.
		assert(Pick.enemy(camera, [far], spot, 1., true) == "")
		var head := camera.unproject_position(Vector3.UP * 2.)
		assert(Pick.enemy(camera, [close], head, 1., false) == "near")
		assert(Pick.enemy(camera, [close], spot + Vector2(220, 0), .315, true) == "")
		close.hostile = false
		assert(Pick.enemy(camera, [close], spot, 1., false) == "")
		close.hostile = true
	far.position = close.position
	close.badge.text = "Wolf"
	far.badge.text = "Thief"
	var areas: Array[Rect2] = []
	Pick.Sign.enemy_caption(camera, close.badge, areas)
	Pick.Sign.enemy_caption(camera, far.badge, areas)
	assert(areas.size() == 2 and far.badge.offset.y > 0.)
	var raised := areas[1].get_center()
	for touch in [false, true]:
		for actors in [[far, close], [close, far]]:
			assert(Pick.enemy(camera, actors, raised, 1., touch) == "far")
			assert(Pick.enemy(camera, actors, areas[0].get_center(), 1., touch) == "near")
	far.badge.position.y = 1.2
	far.badge.offset = Vector2.ZERO
	var overlap := camera.unproject_position(far.badge.global_position)
	assert(Pick.enemy(camera, [close, far], overlap, 1., false) == "far")
	far.badge.hide()
	assert(Pick.enemy(camera, [close, far], overlap, 1., false) == "near")
	far.badge.show()
	far.badge.layers = 2
	camera.cull_mask = 1
	assert(Pick.enemy(camera, [close, far], overlap, 1., false) == "near")
	camera.cull_mask = 0xfffff
	far.down = true
	assert(Pick.enemy(camera, [close, far], overlap, 1., false) == "near")
	_test_orchard(camera)
	_test_story_object(camera)
	_test_supplies(camera)
	_test_shoal(camera)
	_test_station(camera)
	_test_dials(camera)
	var bench := Vector3(-6, 0, -1.65)
	for angle: float in [0., 1.57, 3.14]:
		camera.position = bench + Vector3(0, 5., 8.).rotated(Vector3.UP, angle)
		camera.look_at(bench)
		for spot in [Vector3(-.76, .9, .32), Vector3(.9, 2., .4)]:
			assert(Pick.workbench(camera, camera.unproject_position(bench + spot), bench, false))
		var away := camera.unproject_position(bench + camera.global_basis.x * 2.4)
		assert(not Pick.workbench(camera, away, bench, true))
	_test_host(camera)
	print("Projected picking passed for desktop and touch across three camera angles")
	quit()
