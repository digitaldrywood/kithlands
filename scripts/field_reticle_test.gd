extends SceneTree
## Project a selected target and place real damage-number rooms around it.
const Party := preload("res://party_frame.gd")
const Focus := preload("res://field_reticle.gd")
const CombatText := preload("res://combat_text.gd")
var failures := 0


class Foe extends Node3D:
	var down := false
	var anchor_height := 1.75
	var badge := Label3D.new()

	func _ready() -> void:
		add_child(badge)
		badge.position.y = anchor_height
		badge.hide()


func check(ok: bool, message: String) -> void:
	if not ok:
		failures += 1
		push_error(message)


func _initialize() -> void:
	call_deferred("_run")


func _check_look_controls(size: Vector2, portrait: bool) -> void:
	var screen := Rect2(Vector2.ZERO, size).grow(-8.)
	var joystick := Rect2(34, size.y - (322 if portrait else 201), 144, 144)
	var reserved: Array[Rect2] = [
		joystick, Rect2(0, 0, 306, 492 if portrait else 331),
		Rect2(size.x - 283, size.y - (373 if portrait else 165), 265, 147),
		Rect2(size.x - 232, 0, 232, 169), Rect2(size.x * .5 - 204, size.y - 132, 408, 132),
		Rect2(size.x - 362 if portrait else size.x * .5 - 172, 128 if portrait else 14, 344, 117)
	]
	for degree in 360:
		var direction := Vector2.RIGHT.rotated(deg_to_rad(degree))
		var extent := size * .5 - Vector2.ONE * 55.
		var desired := size * .5 + direction / maxf(absf(direction.x) / extent.x, absf(direction.y) / extent.y)
		var tip := Focus.look_position(screen, desired, direction, reserved)
		var arrow := Rect2(tip - Vector2.ONE * 20., Vector2.ONE * 40.)
		var button := Rect2(tip - direction * 67. - Vector2(38, 23), Vector2(76, 46))
		check(screen.encloses(arrow) and screen.encloses(button), "Look outside viewport")
		for area in reserved:
			check(not area.intersects(arrow) and not area.intersects(button), "Look covered by HUD")
	check(not Focus.look_position(screen, size * .5, Vector2.DOWN, [screen]).is_finite(), "Look through modal")


func _check_interactions(hud) -> void:
	var screen := Rect2(0., 0., 1088., 842.)
	var anchor := Vector2(445, 305)
	var slot := Focus.interaction_slot(anchor, 23., screen, [])
	check(slot.distance_to(anchor) >= 38., "F covered a quest or turn-in icon")
	var blocked: Array[Rect2] = [Rect2(slot, Vector2.ZERO).grow(24.)]
	var alternate := Focus.interaction_slot(anchor, 23., screen, blocked)
	check(alternate.is_finite() and not blocked[0].has_point(alternate), "F covered another NPC")
	blocked.append(screen)
	check(not Focus.interaction_slot(anchor, 23., screen, blocked).is_finite(), "F forced into occupied space")
	var previous_touch: bool = hud.touch
	hud.touch = false
	var ivo := {"id":"shift_ivo", "label":"Talk to Ferryman Ivo"}
	var bren := {"id":"aid_alden_0", "label":"Lockhand Bren"}
	hud.sites = {ivo.id: ivo, bren.id: bren}
	var sent := []
	var record := func(action): sent.append(action)
	hud.ordered.connect(record)
	for pair in [[ivo, bren], [bren, ivo]]:
		hud.options = pair
		var marker: String = hud.interaction_marker()
		check(marker == pair[0].id, "crossing the bridge left F on the previous speaker")
		hud.interact_first()
		check(sent.pop_back() == "use:" + marker, "F and its world cue disagreed")
	hud.approach_id = ivo.id
	hud.toast_left = 4.
	hud.interact_first()
	check(not hud.interaction_marker() and not sent, "approaching Ivo offered a different speaker")
	hud.cancel_approach()
	hud.arrival_id = ivo.id
	hud._prioritize_arrival()
	check(hud.interaction_marker() == ivo.id, "arrival lost the chosen speaker")
	hud.interact_first()
	check(sent.pop_back() == "use:" + ivo.id, "F ignored arrival priority")
	hud.touch = true
	check(not hud.interaction_marker(), "keyboard prompt on touch")
	hud.touch = false
	hud.options = [ivo, {"id":"@roster"}]
	check(not hud.interaction_marker(), "single speaker and roster drew a world cue")
	hud.options = [ivo, bren]
	ivo.resource = true
	check(not hud.interaction_marker(), "revealed a hidden gathering node")
	hud.ordered.disconnect(record)
	hud.options = []
	hud.sites = {}
	hud.touch = previous_touch


func _run() -> void:
	_check_look_controls(Vector2(672, 1075), true)
	_check_look_controls(Vector2(1280, 720), false)
	_check_look_controls(Vector2(940, 540), false)
	check(Party.impact_fraction({"impact": 3., "impact_duration": 4.}, 1.) == .5, "long warning")
	check(Party.impact_fraction({"impact": .75, "impact_duration": 1.}, .25) == .5, "short warning")
	check(Party.impact_fraction({"impact": .05}, .1) == 0., "expired warning")
	check(Party.impact_fraction({}, 0.) == 0., "no warning")
	for prominent in [false, true]:
		var placed: Array[Vector2] = []
		var area := Rect2(0., 0., 720., 1280.)
		for i in 3:
			var spot := Focus.exposure_spot(area.get_center(), placed, area, 18., prominent)
			check(spot.is_finite(), "missing warning on stacked hero " + str(i))
			for previous in placed:
				check(spot.distance_to(previous) > 54., "overlapping party warnings")
			placed.append(spot)
	check(Focus.health_percent(0, 1944) == 0, "defeated")
	check(Focus.health_percent(1, 1944) == 1, "living target rounded to zero")
	check(Focus.health_percent(124, 1944) == 6, "elite")
	check(Focus.health_percent(1943, 1944) == 99, "injured target rounded to full")
	check(Focus.health_percent(214, 214) == 100, "full")
	var fight := {"combat":true, "party":[{"id":"1", "name":"Rook", "hp":33}]}
	var rival := {"hp":124, "max_hp":1944, "victim":"1"}
	rival.level = 4
	var veteran := {"leader_gray":8, "party_gray":4}
	check(Focus.preview_detail(veteran, rival, 0.).begins_with("No kill XP"), "gray for everyone")
	rival.level = 8
	check(Focus.preview_detail(veteran, rival, 0.).begins_with("Ally XP only"), "missed catch-up")
	rival.level = 9
	check(Focus.preview_detail(veteran, rival, 0.).begins_with("Click"), "eligible target")
	check(Focus.preview_detail({}, rival, 0.).contains("Right-click"), "missing exploration controls")
	check(Focus.preview_detail(fight, rival, 0.) == "6% HP  ·  Targeting Rook", "wrong rival victim")
	fight.party[0].hp = 0
	check(Focus.preview_detail(fight, rival, 0.) == "6% HP", "downed target")
	rival.erase("victim")
	rival.cast = "Tempest"
	rival.remaining = 1.
	check(Focus.preview_detail(fight, rival, .25) == "6% HP  ·  Tempest 0.8s", "wrong rival cast")
	check(Focus.preview_detail(fight, rival, 1.) == "6% HP", "expired cast")
	rival.stun_left = 1.5
	check(Focus.preview_detail(fight, rival, 1.) == "6% HP  ·  Stunned 0.5s", "missed stun")
	var view := SubViewport.new()
	root.add_child(view)
	var camera := Camera3D.new()
	var numbers := CombatText.new()
	var selected := Foe.new()
	var neighbor := Foe.new()
	var hud := {
		"sheet":Control.new(), "target":Button.new(), "pursue":Button.new(),
		"guide_bottom": 0., "bar_offset": 0., "collapsed":true, "age":0., "overlay_areas":[], "journal_button":Button.new(), "info":{"combat":true}, "foe":{"id":"a", "hp":124, "max_hp":1944, "cast":""}
	}
	for node in [camera, selected, neighbor, numbers, hud.sheet, hud.target, hud.pursue, hud.journal_button]:
		view.add_child(node)
	var live_hud := preload("res://field_hud.gd").new()
	live_hud.process_mode = Node.PROCESS_MODE_DISABLED
	view.add_child(live_hud)
	live_hud.hide()
	_check_interactions(live_hud)
	var scene := {"camera":camera, "actors":{"a":selected, "b":neighbor}, "hud":hud}
	camera.position = Vector3(0., selected.anchor_height, 7.)
	view.size = Vector2i(1280, 2770)
	await process_frame
	hud.sheet.scale = Vector2.ONE * 1.86
	numbers.canvas = Vector2(view.size)
	_stacked_party(scene, numbers)
	for size in [Vector2i(1280, 720), Vector2i(1280, 1554), Vector2i(1280, 1937)]:
		view.size = size
		await process_frame
		var unit := 1.86 if size.y > 1600 else 1.
		numbers.canvas = Vector2(size)
		hud.sheet.scale = Vector2.ONE * unit
		hud.sheet.size = Vector2(size) / unit
		_stacked_party(scene, numbers)
		var head := camera.unproject_position(Vector3.UP * selected.anchor_height)
		var marker := Focus.marker_rect(scene)
		hud.overlay_areas.append(Rect2(marker.position / unit, marker.size / unit))
		check(not Focus.marker_rect(scene).has_area(), "health badge behind incoming spell")
		hud.overlay_areas.clear()
		check(Focus.marker_rect(scene) == marker, "health badge missing after spell")
		if unit <= 1.:
			hud.target.position = head - Vector2(170., 130.)
			hud.target.size = Vector2(340., 79.)
			hud.pursue.position = hud.target.position
			check(not Focus.marker_rect(scene).has_area(), "target panel pushed health onto the enemy")
			hud.target.position = Vector2.ZERO
			hud.target.size = Vector2.ZERO
			hud.pursue.position = Vector2.ZERO
		hud.foe.merge({"kind": "bat", "remaining": .9, "radius": 2.})
		var pin := head + Vector2.DOWN * 40.
		var first := Focus.flight_tip(camera, selected, pin, unit, [], [])
		selected.position.y = .55
		var raised := Focus.flight_tip(camera, selected, pin, unit, [], [])
		var ears := camera.unproject_position(selected.to_global(Vector3(0., 1.5, .125)))
		check(raised.y < first.y and raised.y + 10. * unit < ears.y, "Dive fallback covered the ears")
		var warning := Rect2(raised, Vector2.ONE * 4.)
		check(not Focus.flight_tip(camera, selected, pin, unit, [], [{"box": warning}]).is_finite(), "Dive arrow covered a cast")
		check(not Focus.flight_tip(camera, selected, pin, unit, [Rect2(raised / unit, Vector2.ONE)], []).is_finite(), "Dive arrow covered the HUD")
		selected.position.y = 0.
		var lifted := Focus.marker_rect(scene)
		check(lifted.has_area() and lifted.end.y < marker.end.y, "bat dive headroom")
		hud.foe.remaining = 0.
		check(Focus.marker_rect(scene) == marker, "bat marker stayed raised")
		for key in ["kind", "remaining", "radius"]:
			hud.foe.erase(key)
		var caster := {"id": "1", "name": "Rook", "hero_id": "rook", "hp": 70, "tactic": {"cast_target": "b", "channel": {"duration": 1., "remaining": .8}}}
		hud.age = .2
		hud.info.target = "a"
		hud.info.party = [caster]
		neighbor.position.x = -1.9
		live_hud.info = hud.info
		live_hud.age = hud.age
		live_hud.foe = {}
		live_hud.sheet.scale = hud.sheet.scale
		live_hud.sheet.size = hud.sheet.size
		check(Focus.caption_controls(live_hud).is_empty(), "hidden HUD blocked enemy names")
		live_hud.show()
		var previous_guide := live_hud.guide_bottom
		var previous_target := live_hud.target.get_rect()
		live_hud.guide_bottom = 325.
		live_hud.target.position = Vector2(347., 214.)
		live_hud.target.size = Vector2(260., 80.)
		live_hud.target.show()
		var controls := Focus.caption_controls(live_hud)
		check(controls[0].has_point(Vector2(285., 320.)), "quest objective missing from caption layout")
		var target_card := live_hud.target.get_rect().grow(6.)
		check(controls.has(target_card), "idle focus panel missing from caption layout")
		var tag := Label3D.new()
		view.add_child(tag)
		tag.text = "Iron Steward"
		var screen := live_hud.sheet.get_global_transform_with_canvas()
		var blocked := screen * target_card
		tag.position = camera.project_position(Vector2(blocked.get_center().x, blocked.position.y + 1.), 7.)
		var reserved: Array[Rect2] = []
		for control in controls:
			reserved.append(screen * control)
		var sign = preload("res://field_sign.gd")
		sign.enemy_caption(camera, tag, reserved)
		check(tag.visible and not sign.caption_bounds(camera, tag).intersects(blocked), "name did not clear focus panel")
		var previous_pursue := live_hud.pursue.get_rect()
		var prior_visibility := live_hud.pursue.visible
		live_hud.pursue.show()
		live_hud.pursue.position = Vector2(320., 214.)
		live_hud.pursue.size = Vector2(266., 79.)
		live_hud.target.position = Vector2(590., 214.)
		live_hud.target.size = Vector2(74., 79.)
		live_hud.foe = hud.foe.duplicate()
		live_hud.info = hud.info.duplicate()
		live_hud.info.focus = {"quest":{"name":"Old Mill"}}
		for casting in [true, false]:
			live_hud.foe.cast = "Tempest" if casting else ""
			var row := Rect2(344., 298. if casting else 328., 296., 27.)
			var alert := screen * row
			reserved.clear()
			for control in Focus.caption_controls(live_hud):
				reserved.append(screen * control)
			check(reserved.any(func(area): return area.encloses(alert)), "target warning missing at " + str(size))
			var direction := Vector2.UP
			var tip := Focus.look_position(Rect2(Vector2.ZERO, Vector2(size)), alert.get_center(), direction, reserved)
			check(tip.is_finite() and not alert.intersects(Rect2(tip - Vector2(20., 20.), Vector2(40., 40.))), "Look arrow covered warning")
			check(not alert.intersects(Rect2(tip - direction * 67. - Vector2(38., 23.), Vector2(76., 46.))), "Look button covered warning")
			tag.position = camera.project_position(alert.get_center(), 7.)
			sign.enemy_caption(camera, tag, reserved)
			check(not tag.visible or not sign.caption_bounds(camera, tag).intersects(alert), "name covered target warning")
		live_hud.pursue.position = previous_pursue.position
		live_hud.pursue.size = previous_pursue.size
		live_hud.pursue.visible = prior_visibility
		live_hud.foe = hud.foe
		live_hud.info = hud.info
		tag.position = camera.project_position(Vector2(blocked.get_center().x, blocked.position.y + 1.), 7.)
		live_hud.target.hide()
		reserved.clear()
		for control in Focus.caption_controls(live_hud):
			reserved.append(screen * control)
		sign.enemy_caption(camera, tag, reserved)
		check(tag.visible and tag.offset.is_zero_approx() and sign.caption_bounds(camera, tag).intersects(blocked), "closed focus panel blocked enemy names")
		tag.queue_free()
		live_hud.target.position = previous_target.position
		live_hud.target.size = previous_target.size
		live_hud.guide_bottom = previous_guide
		live_hud.hide()
		var marks := Focus.cast_marks({"camera":camera, "actors":scene.actors, "hud":live_hud})
		live_hud.info = {}
		check(marks.size() == 1, "missing split target at " + str(size))
		if marks:
			var badge: Rect2 = marks[0].box
			check(not badge.intersects(marker) and is_equal_approx(marks[0].progress, .4), "split target label")
			hud.overlay_areas.append(Rect2(badge.position / unit, badge.size / unit))
			var alternate := Focus.cast_marks(scene)
			check(alternate.size() == 1 and not alternate[0].box.intersects(badge), "cast overlaps impact warning")
			hud.overlay_areas.clear()
			var blockers: Array[Rect2] = []
			Focus.reserve_combatants(blockers, scene, unit, marks)
			check(blockers.size() == 3, "expected two silhouettes and one cast")
			var pointer := camera.unproject_position(neighbor.position + Vector3.UP * .85) / unit
			var card := Focus.preview_rect(Rect2(Vector2.ZERO, hud.sheet.size), pointer, pointer, Vector2(250, 63), blockers)
			check(card.has_area() and not blockers.any(func(box): return box.intersects(card)), "preview covered combatants or cast")
			neighbor.badge.text = "Tempest"
			neighbor.badge.show()
			blockers.clear()
			Focus.reserve_combatants(blockers, scene, unit, marks)
			check(blockers.size() == 4, "missing windup caption")
			neighbor.badge.hide()
			var companion := Foe.new()
			view.add_child(companion)
			scene.actors[caster.id] = companion
			companion.position = camera.project_position(badge.get_center(), 7.) - Vector3.UP * .85
			var body: Rect2 = preload("res://field_sign.gd").clearances(camera, [caster], scene.actors)[0]
			var rerouted := Focus.cast_marks(scene)
			check(body.intersects(badge) and rerouted.size() == 1 and not body.intersects(rerouted[0].box), "caster label hid a hero at " + str(size))
			scene.actors.erase(caster.id)
			companion.queue_free()
			var room := Vector2(60., 38.) * unit
			var pos := numbers._slot(badge.get_center(), room, scene, unit)
			check(pos.is_finite() and not Rect2(pos, room).intersects(badge), "damage obscured caster")
		var fallback := Vector3(4., 0., 1.)
		var other := {"b": {"x": -2., "z": 3., "hp": 1}}
		var actor := preload("res://field_actor.gd")
		check(actor.party_focus(caster, other, fallback) == Vector3(-2., 0., 3.), "caster faces selection")
		var guard := {"id": "0", "name": "Alden", "hero_id": "alden", "hp": 77, "tactic": {"order_target": "b"}}
		hud.info.party = [guard]
		var interception := Focus.cast_marks(scene)
		check(interception.size() == 1 and interception[0].portrait == "alden", "missing companion target")
		check(actor.party_focus(guard, other, fallback) == Vector3(-2., 0., 3.), "guard facing")
		hud.info.target = "b"
		check(Focus.cast_marks(scene).is_empty(), "duplicate companion target")
		hud.info.target = "a"
		hud.info.party = [caster]
		other.b.hp = 0
		check(actor.party_focus(caster, other, fallback) == fallback, "dead cast target")
		hud.info.target = "b"
		check(Focus.cast_marks(scene).is_empty(), "duplicate on selection")
		hud.info.target = "a"
		neighbor.down = true
		check(Focus.cast_marks(scene).is_empty(), "lingering after death")
		neighbor.down = false
		hud.age = .81
		check(Focus.cast_marks(scene).is_empty(), "expired cast")
		hud.age = .2
		hud.info.caster = "rook"
		hud.info.remaining = .7
		hud.info.duration = 1.
		caster.tactic.erase("channel")
		check(Focus.cast_marks(scene).size() == 1, "manual cast")
		neighbor.position.z = 12.
		check(Focus.cast_marks(scene).is_empty(), "cast behind camera")
		neighbor.position = Vector3.ZERO
		hud.info = {"combat": true}
		check(marker.has_point(head), "anchor at " + str(size))
		for i in 3:
			var room := Vector2(64, 47) * unit
			var silhouettes := preload("res://field_sign.gd").clearances(camera, [hud.foe], scene.actors)
			var pos := numbers._slot(head, room, scene, unit, silhouettes)
			check(not Rect2(pos, room).intersects(silhouettes[0]), "damage obscured selected foe")
			var rect := Rect2(pos, room)
			check(pos.is_finite() and not marker.intersects(rect), "damage text covered focus")
			numbers.active.append({"box": rect})
		numbers.active.clear()
		if unit > 1.:
			# Reproject under the compact journal and then under the target panel.
			selected.position.x = -1.45
			var anchor := camera.unproject_position(selected.position + Vector3.UP * selected.anchor_height)
			hud.journal_button.position.y = anchor.y / unit - 32
			hud.journal_button.size = Vector2(230, 40)
			var under_journal := Focus.marker_rect(scene)
			check(under_journal.has_area() and under_journal.position.y >= hud.journal_button.get_rect().end.y * unit, "compact journal")
			hud.guide_bottom = anchor.y / unit + 120.
			check(not Focus.marker_rect(scene).has_area(), "marker covered quest text")
			hud.guide_bottom = 0.
			hud.journal_button.position.y = 0
			selected.position.x = 1.45
			hud.target.position = Vector2(360, anchor.y / unit - 86)
			hud.pursue.position = hud.target.position
			hud.target.size = Vector2(200, 70)
			var under_focus := Focus.marker_rect(scene)
			check(under_focus.has_area() and under_focus.position.y >= (hud.target.get_rect().end.y + 34) * unit, "compact threat line")
			hud.target.position = Vector2.ZERO
			hud.pursue.position = Vector2.ZERO
			selected.position.x = 0
		hud.info.party = [{"id":"b"}]
		neighbor.position.y = .22
		check(not Focus.marker_rect(scene).has_area(), "health marker covered a companion at " + str(size))
		neighbor.position.x = 3.
		check(Focus.marker_rect(scene).has_area(), "marker did not return after the ally cleared it")
		neighbor.position = Vector3.ZERO
		hud.info.erase("party")
		neighbor.badge.show()
		var higher := Focus.marker_rect(scene)
		check(higher.has_area() and higher.end.y < head.y, "other name overlapped marker")
		neighbor.badge.hide()
		hud.foe.hp = 0
		check(not Focus.marker_rect(scene).has_area(), "lethal snapshot")
		hud.foe.hp = 124
		selected.down = true
		check(not Focus.marker_rect(scene).has_area(), "lingering on defeated actor")
		selected.down = false
		selected.position.z = 11.
		check(not Focus.marker_rect(scene).has_area(), "behind camera")
		selected.position.z = 0.
		hud.info.combat = false
		check(not Focus.marker_rect(scene).has_area(), "outside battle")
		hud.info.combat = true
	view.queue_free()
	await process_frame
	print("Reticle failures: ", failures)
	quit(1 if failures else 0)


func _stacked_party(scene: Dictionary, numbers: Node2D) -> void:
	var hud: Dictionary = scene.hud
	var original: Dictionary = hud.info
	var bodies: Dictionary = scene.actors
	var camera: Camera3D = scene.camera
	var area := camera.get_viewport().get_visible_rect()
	var angle := camera.rotation
	camera.look_at(Vector3.ZERO)
	scene.region = {"footing": preload("res://field_footing.gd").new()}
	scene.actors = {"0": bodies.a, "1": bodies.a, "2": bodies.a}
	hud.info = {"combat": true, "party": []}
	for i in 3:
		hud.info.party.append({"id": str(i), "hp": 1, "impact": .6, "impact_duration": 1., "impact_lethal": true, "dodge_exit": {"x": 0., "z": 3.}})
	for mode in [0, 1, 2]:
		hud.danger = mode
		for leader in 3:
			hud.info.leader = leader
			var reserved: Array[Rect2] = []
			var marks := Focus.exposure_marks(scene, area, reserved)
			if mode == 2:
				check(marks.is_empty() and reserved.is_empty(), "hidden warnings still took space")
				continue
			check(marks.size() == 3 and marks[0].slot == leader, "leader lost priority")
			check(reserved.size() == 4 and marks[0].tip.is_finite(), "missing escape route")
			if reserved.size() != 4:
				continue
			var arrow := reserved[0]
			if area.size.y > 2. * area.size.x:
				var width: float = marks[0].reach * 1.24 * 390. / area.size.x
				check(width >= 15., "phone chevrons too small")
			for mark in marks:
				check(mark.spot.distance_to(arrow.get_center()) > mark.radius + arrow.size.x * .5, "portrait on dodge arrow")
			var room := Vector2(54., 42.)
			var center := arrow.get_center()
			numbers.active.append({"box": Rect2(center - room * .5, room), "point": center})
			numbers.clear_casts(scene, reserved, 0)
			check(numbers.active.size() == 1, "lost hit while clearing dodge arrow")
			for item in numbers.active:
				for warning in reserved:
					check(not warning.intersects(item.box), "hit covered a warning")
			numbers.active.clear()
	hud.info.leader = 0
	hud.danger = 0
	var front: Dictionary = hud.info.party[0]
	var goal := Vector2(0., 3.)
	check(Focus.live_escape(hud.info, .1, "0", goal) == goal, "escape did not use the server destination")
	check(not Focus.live_escape(hud.info, .6, "0", goal).is_finite(), "expired escape still active")
	check(not Focus.live_escape(hud.info, .1, "1", goal).is_finite(), "escape survived a leader change")
	check(not Focus.live_escape(hud.info, .1, "0", -goal).is_finite(), "escape crossed to a different route")
	front.impact_lethal = false
	front.impact_damage = 12
	check(not Focus.exposure_marks(scene, area, [])[0].tip.is_finite(), "single routine hit grew an arrow")
	hud.info.enemies = [{"impact_slots": 1, "remaining": .6, "priority_warning": true}]
	check(not Focus.exposure_marks(scene, area, [])[0].tip.is_finite(), "ordinary priority warning grew an arrow")
	hud.info.enemies[0].flank_exit = true
	check(Focus.exposure_marks(scene, area, [])[0].tip.is_finite(), "flank lost its escape route")
	hud.info.enemies = [{"impact_slots": 1, "remaining": .6, "opener_travel": .55}]
	check(Focus.exposure_marks(scene, area, [])[0].tip.is_finite(), "charge lost its escape route")
	hud.info.enemies[0].impact_slots = 2
	check(not Focus.exposure_marks(scene, area, [])[0].tip.is_finite(), "companion charge marked the leader")
	hud.info.enemies = [{"impact_slots": 1, "remaining": .6}, {"impact_slots": 1, "remaining": .6}]
	check(Focus.exposure_marks(scene, area, [])[0].tip.is_finite(), "simultaneous circles lost their safe exit")
	var exit: Dictionary = front.dodge_exit
	front.erase("dodge_exit")
	check(not Focus.live_escape(hud.info, .1, "0", goal).is_finite(), "withdrawn escape still clickable")
	var impact: Dictionary = Focus.exposure_marks(scene, area, [])[0]
	check(not impact.tip.is_finite() and impact.fraction > 0., "withdrawn arrow or missing impact")
	front.dodge_exit = exit
	hud.info.enemies[1].impact_slots = 2
	check(not Focus.exposure_marks(scene, area, [])[0].tip.is_finite(), "another hero's circle triggered an arrow")
	hud.info.erase("enemies")
	front.impact_total = 26
	check(Focus.exposure_marks(scene, area, [])[0].tip.is_finite(), "staggered impacts lost their safe exit")
	camera.rotation = angle
	hud.info = original
	hud.erase("danger")
	scene.actors = bodies
	scene.erase("region")
