extends SceneTree
const Sign := preload("res://field_sign.gd")


class Member:
	extends Node3D
	var anchor_height := 2.4
	var mount := false
	var jumping := false
	var rig := Node3D.new()


func _initialize() -> void:
	call_deferred("_run")


func _cast_changes(camera: Camera3D) -> void:
	var actor := preload("res://field_actor.gd").new()
	root.add_child(actor)
	actor.set_process(false)
	var record := {"id": "diver", "kind": "bat", "x": 0., "z": 0., "hp": 5, "level": 1, "cast": "Dive", "name": "Bat", "radius": 2., "duration": 2., "remaining": 1., "aoe_x": 0., "aoe_z": 1.}
	actor.spawn(record, true)
	actor.update(record, true, 2., Vector3.BACK)
	var tag := actor.badge
	assert(tag.text == "Bat\nDive  ·  1.0s")
	assert(actor.update_warning(.09) and tag.text.ends_with("1.0s"))
	assert(actor.update_warning(.1) and tag.text.ends_with("0.9s"))
	record.cast = "Scree dive"
	record.remaining = .9
	actor.update(record, true, 2., Vector3.BACK)
	assert(tag.text == "Bat\nScree dive  ·  0.9s")
	var reference := Label3D.new()
	root.add_child(reference)
	var start := camera.position
	for touch in [false, true]:
		for size in [28, 32]:
			camera.position.x += .15
			tag.font_size = size
			tag.outline_size = size / 4
			tag.font = FontVariation.new()
			tag.font.base_font = ThemeDB.fallback_font
			for spacing in [0, 4]:
				tag.font.spacing_glyph = spacing
				var areas: Array[Rect2] = []
				Sign.cast_caption(camera, tag, areas, touch, actor)
				reference.global_transform = tag.global_transform
				reference.font = tag.font
				reference.font_size = size
				reference.outline_size = tag.outline_size
				reference.pixel_size = tag.pixel_size
				reference.text = tag.text
				reference.offset = tag.offset
				assert(areas[0].is_equal_approx(Sign.caption_bounds(camera, reference)))
				Sign.cast_caption(camera, tag, areas, touch, actor)
				assert(not areas[0].intersects(areas[1]))
				assert(areas[1].is_equal_approx(Sign.caption_bounds(camera, tag)))
	camera.position = start
	assert(not actor.update_warning(.9) and not tag.visible)
	record.cast = ""
	record.remaining = 0.
	actor.update(record, true, 2., Vector3.BACK)
	assert(tag.text == "Bat  ·  1")
	record.cast = "Scree dive"
	record.remaining = .9
	actor.update(record, true, 2., Vector3.BACK)
	assert(tag.visible and tag.text == "Bat\nScree dive  ·  0.9s")
	reference.free()
	actor.free()


func _time_captions() -> void:
	var camera := Camera3D.new()
	root.add_child(camera)
	camera.position = Vector3(0., 1.75, 5.)
	camera.current = true
	var actor := preload("res://field_actor.gd").new()
	root.add_child(actor)
	actor.spawn({"id": "probe", "kind": "bat", "x": 0., "z": 0., "hp": 2, "level": 5}, true)
	actor.set_process(false)
	actor._warning_title = "Scree Bat\nScree dive  ·  "
	actor._warning_remaining = 2.
	var areas: Array[Rect2] = []
	for mode in ["cast", "name"]:
		actor.badge.text = "Scree Bat  ·  5"
		actor.badge.pixel_size = .006
		var times: Array[float] = []
		var total := 0.
		for repeat in 8:
			var start := Time.get_ticks_usec()
			for tick in 6000:
				areas.clear()
				actor.position.x = sin(tick * .02) * .7
				if mode == "cast":
					actor.update_warning(float(tick % 120) / 60.)
					Sign.cast_caption(camera, actor.badge, areas, false, actor)
				else:
					Sign.enemy_caption(camera, actor.badge, areas)
				total += areas[0].size.x
			if repeat > 0:
				times.append((Time.get_ticks_usec() - start) / 6000.)
		times.sort()
		print("%s median %.3f us, accumulated width %.3f px" % [mode, times[3], total])
	actor.free()
	camera.free()


func _rescue() -> void:
	const Hosts := preload("res://quest_hosts.gd")
	var site := {"id": "origin_alden_2", "kind": "story", "name": "Align the millstone pointers"}
	var active := {"origin_alden_2": "active"}
	assert(Hosts.cue(site, active).speaker == site.name)
	var cue := Hosts.cue(site, active, {"beacon": site, "objective": "Find Nilo at the millstone"})
	assert(cue.review == "Find Nilo at the millstone" and not cue.has("speaker"))
	assert(Hosts.rescue_mark(site.id + "_guide") and not Hosts.rescue_mark(site.id))
	var mesh := preload("res://expedition.gd")._rescue_mark()
	assert(mesh.get_surface_count() == 1 and mesh.get_aabb().size.x >= 2.4)
	var catch_area := preload("res://expedition.gd")._siding_catch().get_aabb()
	assert(catch_area.size.x >= 4.9 and catch_area.size.z >= 4.9)
	assert(catch_area.size.x < 5.2 and catch_area.size.z < 5.2)


func _run() -> void:
	_rescue()
	if "--timing" in OS.get_cmdline_user_args():
		_time_captions()
	var camera := Camera3D.new()
	root.add_child(camera)
	camera.position = Vector3(0, 1.5, 4)
	camera.current = true
	_cast_changes(camera)
	var actor := Member.new()
	root.add_child(actor)
	var site := {"id": "instructor", "kind": "npc", "x": 0., "z": 0., "name": "Instructor"}
	var marker := Sign.new()
	root.add_child(marker)
	marker.prepare(site)
	var objective := "Follow the tide"
	var party := [{"id": "lead"}]
	var actors := {"lead": actor}
	var areas := Sign.clearances(camera, party, actors)
	marker.present(camera, site, objective, true, areas)
	assert(marker.text == "" and marker.badge.visible and not marker.badge.no_depth_test)
	var spot := Vector3(0., 1.5, 0.)
	var projected := camera.unproject_position(spot)
	var panel := Rect2(projected - Vector2(46., 55.), Vector2(92., 118.))
	var panels: Array[Rect2] = [panel]
	marker.point_to(camera, spot, true, panels)
	assert(panels.size() == 2 and not panel.intersects(panels[1]))
	assert(panels[1].has_point(camera.unproject_position(marker.click_point())))
	marker.point_to(camera, camera.position + Vector3.BACK, true, panels)
	assert(not marker.badge.visible and panels.size() == 2)
	marker.present(camera, site, objective, true, areas)
	assert(marker.badge.visible and not marker.badge.flip_v and marker.badge.texture == Sign.OBJECTIVE)
	actor.add_child(actor.rig)
	actor.rig.position.y = .8
	actor.mount = true
	marker.position.y = 2.75
	var head := Sign.raised_head(camera, actor)
	areas = Sign.clearances(camera, party, actors)
	areas.append(head)
	marker.present(camera, site, objective, true, areas, head)
	assert(marker.badge.visible and marker.text.is_empty())
	assert(not head.has_point(camera.unproject_position(marker.click_point())))
	actor.mount = false
	actor.jumping = true
	assert(Sign.raised_head(camera, actor) == head)
	actor.jumping = false
	marker.position.y = 1.5
	assert(not Sign.raised_head(camera, actor).has_area())
	actor.position.x = 3.
	areas = Sign.clearances(camera, party, actors)
	marker.present(camera, site, objective, true, areas)
	assert(marker.text == objective and not marker.badge.visible)
	# Another landmark in the same place should not layer text on text.
	marker.present(camera, site, objective, true, areas)
	assert(marker.text == "" and marker.badge.visible)
	var errand := {"speaker": "Kit", "status": "offer"}
	marker.present(camera, site, "", false, areas, Rect2(), errand)
	assert(marker.text == "Talk to Kit" and marker.offset.y > 0.)
	assert(marker.quest_mark.visible and marker.quest_mark.text == "!")
	assert(marker.click_point().is_equal_approx(marker.quest_mark.global_position))
	marker.present(camera, site, objective, false, [], Rect2(), errand)
	var crest: Sprite3D = marker.quest_mark.crest
	assert(crest.visible and crest.texture == Sign.OBJECTIVE and crest.layers == marker.layers)
	assert(marker.quest_mark.text.is_empty() and marker.click_point().is_equal_approx(crest.global_position))
	var desktop := crest.pixel_size
	marker.present(camera, site, objective, true, [], Rect2(), errand)
	assert(crest.pixel_size > desktop)
	marker.present(camera, site, "", false, [], Rect2(), errand)
	assert(not crest.visible and marker.quest_mark.text == "!")
	errand.status = "active"
	marker.present(camera, site, "", true, [], Rect2(), errand)
	assert(marker.text == "Kit  ·  In progress" and marker.offset.y > 0.)
	assert(marker.quest_mark.visible and marker.quest_mark.text == "?")
	var active_color := marker.modulate
	errand.status = "ready"
	marker.present(camera, site, "", false, [], Rect2(), errand)
	assert(marker.text == "Talk to Kit" and marker.modulate != active_color)
	assert(marker.quest_mark.visible and marker.quest_mark.text == "?")
	camera.position.z = 20.
	marker.present(camera, site, "", true, [], Rect2(), errand)
	assert(marker.quest_mark.visible and marker.text.is_empty())
	assert(marker.click_point().is_equal_approx(marker.quest_mark.global_position))
	camera.position.z = 4.
	errand.status = "done"
	marker.present(camera, site, "", true, [], Rect2(), errand)
	assert(not marker.quest_mark.visible and marker.text == "Tap to talk to Kit")
	var opening := {"kind": "story", "prop": "treasure", "x": 0., "z": 0., "name": "Vials"}
	var offer := {"speaker": opening.name, "status": "offer", "local": true}
	marker.present(camera, opening, "", false, [], Rect2(), offer)
	assert(marker.text == "Inspect Vials")
	marker.present(camera, opening, "", true, [], Rect2(), offer)
	assert(marker.text == "Tap to inspect Vials")
	marker.host_bounds = AABB(Vector3(.25, 0., -.96), Vector3(.8, 1.7, .6))
	var top := marker.host_bounds.get_center()
	top.y = marker.host_bounds.end.y
	for touch in [false, true]:
		marker.present(camera, opening, "", touch, [], Rect2(), offer)
		var symbol := camera.unproject_position(marker.click_point())
		assert(absf(symbol.x - camera.unproject_position(top).x) < 1.)
		assert(absf(Sign.caption_bounds(camera, marker).get_center().x - symbol.x) < 1.)
		for corner in 8:
			var edge := camera.unproject_position(marker.host_bounds.get_endpoint(corner))
			assert(symbol.y + (24. if touch else 21.) < edge.y)
		var corner_panel := Rect2(Vector2(symbol.x + 60., 0.), Vector2(300., symbol.y + 10.))
		marker.present(camera, opening, "", touch, [corner_panel], Rect2(), offer)
		assert(marker.text.contains("Vials") and not Sign.caption_bounds(camera, marker).intersects(corner_panel))
		var occupied: Array[Rect2] = []
		marker.present(camera, opening, "Align the cutters", touch, occupied, Rect2())
		assert(occupied.size() == 1)
		for corner in 8:
			assert(occupied[0].end.y < camera.unproject_position(marker.host_bounds.get_endpoint(corner)).y)
	var prior_size := root.size
	root.size = Vector2i(780, 1688)
	var edge_site := opening.duplicate()
	edge_site.name = "Discarded vials"
	var edge_offer := offer.duplicate()
	edge_offer.speaker = edge_site.name
	marker.present(camera, edge_site, "Inspect the discarded vials", true, [], Rect2(), edge_offer)
	assert(marker.text == edge_site.name and marker.quest_mark.crest.visible)
	assert(root.get_visible_rect().encloses(Sign.caption_bounds(camera, marker)))
	var emblem := marker.quest_mark.crest
	var width := emblem.pixel_size * emblem.texture.get_width()
	var left := camera.unproject_position(emblem.global_position)
	var right := camera.unproject_position(emblem.global_position + camera.global_basis.x * width)
	assert(left.distance_to(right) > 64.)
	var original_bounds := marker.host_bounds
	for side: float in [-1., 1.]:
		marker.host_bounds = AABB(original_bounds.position + Vector3.RIGHT * side * 8., original_bounds.size)
		marker.present(camera, edge_site, "Inspect the discarded vials", true, [], Rect2(), edge_offer)
		assert(marker.quest_mark.visible and marker.text.contains("‹" if side < 0. else "›"))
		var tap := camera.unproject_position(marker.click_point())
		assert(root.get_visible_rect().grow(-32.).has_point(tap))
		assert(signf(tap.x - root.size.x * .5) == side)
		assert(root.get_visible_rect().encloses(Sign.caption_bounds(camera, marker)))
	marker.host_bounds = original_bounds
	root.size = prior_size
	marker.host_bounds = AABB()
	opening.prop = "npc"
	offer.speaker = "Elin"
	marker.present(camera, opening, "", false, [], Rect2(), offer)
	assert(marker.text == "Talk to Elin")
	var enemy_area: Array[Rect2] = []
	for index in 5:
		var name_tag := Label3D.new()
		root.add_child(name_tag)
		name_tag.position = Vector3(0., 1.5, 0.)
		name_tag.font_size = 33
		name_tag.pixel_size = .006
		name_tag.text = "Mill Bat"
		Sign.enemy_caption(camera, name_tag, enemy_area)
		assert(name_tag.visible == (index < 4))
		if name_tag.visible:
			var actual := Sign.caption_bounds(camera, name_tag)
			assert(actual.is_equal_approx(enemy_area[index]))
			for previous in index:
				assert(not actual.intersects(enemy_area[previous]))
		Sign.enemy_caption(camera, name_tag, [])
		assert(name_tag.visible and name_tag.offset.is_zero_approx())
		var screen := root.get_visible_rect()
		for edge in [8., screen.end.x - 8.]:
			name_tag.position = camera.project_position(Vector2(edge, screen.get_center().y), 4.)
			var labels: Array[Rect2] = []
			Sign.enemy_caption(camera, name_tag, labels)
			assert(name_tag.visible and screen.encloses(Sign.caption_bounds(camera, name_tag)))
			assert(labels[0].is_equal_approx(Sign.caption_bounds(camera, name_tag)))
		name_tag.position = camera.project_position(Vector2(-10., screen.get_center().y), 4.)
		Sign.enemy_caption(camera, name_tag, [])
		assert(not name_tag.visible)
		name_tag.queue_free()
	var warning := Label3D.new()
	actor.add_child(warning)
	warning.text = "The Undertow Archivist\nUndertow  ·  1.7s"
	warning.font_size = 33
	var viewport := root.get_visible_rect()
	actor.global_position = camera.project_position(viewport.get_center(), 4.)
	warning.global_position = camera.project_position(Vector2(viewport.get_center().x, -50.), 4.)
	for touch in [false, true]:
		Sign.cast_caption(camera, warning, [], touch, actor)
		assert(warning.visible and viewport.encloses(Sign.caption_bounds(camera, warning)))
		Sign.cast_caption(camera, warning, [], touch)
		assert(not warning.visible)
		warning.show()
		actor.position.x += 30.
		Sign.cast_caption(camera, warning, [], touch, actor)
		assert(not warning.visible)
		actor.position.x -= 30.
	actor.position = Vector3.ZERO
	warning.queue_free()
	var instructor := Label3D.new()
	root.add_child(instructor)
	instructor.font_size = 32
	instructor.text = "Instructor"
	instructor.position = Vector3(0., 1.5, 2.)
	Sign.instructor(instructor, camera)
	assert(instructor.visible and instructor.pixel_size < .007)
	var cursor := camera.unproject_position(instructor.global_position)
	actor.position = Vector3(0., 0., 2.)
	actor.rig.position.y = 0.
	Sign.arrange_captions(camera, [instructor], actor)
	assert(not Sign.caption_bounds(camera, instructor).has_point(cursor))
	assert(not Sign.caption_bounds(camera, instructor).intersects(Sign._head_bounds(camera, actor)))
	actor.position.x = 3.
	Sign.arrange_captions(camera, [instructor], actor)
	assert(instructor.offset.is_zero_approx() and not instructor.no_depth_test)
	var host := {"cue": instructor}
	assert(Sign.resident_hit([host], camera, cursor).get("page", "") == "circle")
	host.exchange = true
	assert(Sign.resident_hit([host], camera, cursor).get("page", "") == "exchange")
	var block := Rect2(cursor - Vector2(55, 45), Vector2(110, 90))
	Sign.arrange_captions(camera, [instructor], actor, block)
	var shifted := Sign.caption_bounds(camera, instructor)
	assert(not shifted.intersects(block))
	for frame in 10:
		Sign.arrange_captions(camera, [instructor], actor, block)
		assert(instructor.no_depth_test and Sign.caption_bounds(camera, instructor) == shifted)
		assert(Sign.caption_bounds(camera, instructor, false).has_point(cursor))
	assert(Sign.resident_hit([host], camera, shifted.get_center()).get("page") == "exchange")
	Sign.arrange_captions(camera, [instructor], actor)
	assert(instructor.offset.is_zero_approx() and not instructor.no_depth_test)
	var reserved: Array[Rect2] = [block]
	Sign.instructor(instructor, camera, reserved)
	var moved := Sign.caption_bounds(camera, instructor)
	assert(not moved.intersects(block) and instructor.no_depth_test)
	assert(Sign.resident_hit([host], camera, moved.get_center()).get("page", "") == "exchange")
	assert(Sign.resident_hit([host], camera, cursor).get("page", "") == "")
	Sign.instructor(instructor, camera)
	assert(instructor.offset.is_zero_approx() and not instructor.no_depth_test)
	instructor.layers = Sign.HUD_MASK
	camera.set_cull_mask_value(Sign.HUD_LAYER, false)
	assert(Sign.resident_hit([host], camera, cursor).get("page", "") == "")
	camera.set_cull_mask_value(Sign.HUD_LAYER, true)
	var speaker := Node3D.new()
	root.add_child(speaker)
	speaker.position = Vector3(0., 0., 2.)
	instructor.reparent(speaker)
	var partner := Node3D.new()
	root.add_child(partner)
	partner.position = Vector3(1.4, 0., 2.)
	var second := {"rig": partner, "partner": host}
	var click := camera.unproject_position(partner.position + Vector3.UP)
	assert(Sign.resident_hit([second], camera, click).get("page", "") == "exchange")
	assert(is_same(Sign.resident_hit([second], camera, click).resident, second))
	host.exchange = false
	assert(Sign.resident_hit([second], camera, click).get("page", "") == "circle")
	instructor.hide()
	assert(Sign.resident_hit([second], camera, click).get("page", "") == "")
	instructor.show()
	partner.free()
	instructor.reparent(root)
	speaker.free()
	var lesson := {"nameplate": instructor}
	assert(Sign.resident_hit([lesson], camera, cursor).get("page", "") == "mentor")
	assert(Sign.resident_hit([lesson], camera, cursor + Vector2.DOWN * 55).get("page", "") == "")
	actor.position = Vector3(0., 0., 2.)
	lesson.rig = actor
	var body := camera.unproject_position(actor.position + Vector3.UP * .9)
	assert(Sign.resident_hit([lesson], camera, body).get("page", "") == "mentor")
	assert(Sign.resident_hit([lesson], camera, body + Vector2.RIGHT * 90).get("page", "") == "")
	actor.hide()
	assert(Sign.resident_hit([lesson], camera, body).get("page", "") == "")
	actor.show()
	instructor.position.y = 4.
	Sign.instructor(instructor, camera)
	assert(not instructor.visible)
	assert(Sign.resident_hit([lesson], camera, cursor).get("page", "") == "")
	assert(Sign.resident_hit([lesson], camera, body).get("page", "") == "")
	var site_prompt := preload("res://site_prompt.gd")
	var rescue := {"active": true, "next_site": "forge", "label": "Engage guard"}
	var task := {"id": "forge", "label": "Forge links"}
	assert(site_prompt.describe(task, {}, rescue) == "Engage guard")
	assert(site_prompt.describe({"id": "camp", "label": "Leave"}, {}, rescue) == "Leave")
	rescue.active = false
	assert(site_prompt.describe(task, {}, rescue) == "Forge links")
	var deposit := {"node": {"kind": "mine", "name": "Silver"}}
	var option := {"id": "node", "label": "Silver"}
	assert(site_prompt.describe(option, deposit) == "Mine Silver")
	option.missing_trade = "Mining"
	assert(site_prompt.describe(option, deposit) == "Review Mining\nSilver")
	var quay := {"host": {"kind": "detour", "prop": "npc", "name": "Quay"}}
	assert(site_prompt.describe({"id": "host", "label": "Talk to Kit"}, quay) == "Talk to Kit")
	print("Landmark captions, resident picking and gathering prompts passed")
	quit()
