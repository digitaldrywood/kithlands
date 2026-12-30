extends Node2D
const Frames := preload("res://field_panels.gd")
## Keep the selected enemy readable through party members. Draw below the HUD,
## using the interpolated actor rather than the last network position.

const Quarry := preload("res://quarry_portrait.gd")
const INK := Color("230f0a")
const GOLD := Color("ffdc83")
const SCARLET := Color("ee4930")
@onready var hud := get_parent()
@onready var game := hud.get_parent()
var look_area := Rect2()
var look_tip := Rect2()
var look_target := ""
var _marker := Rect2()
var _marked := ""
var _escape_center := Vector2.INF
var _escape_radius := 0.
var _escape_leader := ""
var _escape_goal := Vector2.INF
var hover_id := ""


func escape_at(mouse: Vector2) -> Vector2:
	if not is_visible_in_tree() or not hud.sheet.visible or hud.danger == 2:
		return Vector2.INF
	if not _escape_center.is_finite() or mouse.distance_to(_escape_center) > _escape_radius:
		return Vector2.INF
	return live_escape(hud.info, hud.age, _escape_leader, _escape_goal)


static func live_escape(info: Dictionary, age: float, leader: String, goal: Vector2) -> Vector2:
	if not info.get("combat"):
		return Vector2.INF
	var member: Dictionary = info.party[int(info.leader)]
	if member.id != leader or member.get("hp", 0) <= 0 or member.get("impact", 0.) <= age:
		return Vector2.INF
	if not member.has("dodge_exit"):
		return Vector2.INF
	var destination := Vector2(member.dodge_exit.x, member.dodge_exit.z)
	return destination if destination.distance_to(goal) < .25 else Vector2.INF


func hits_marker(mouse: Vector2, target: String) -> bool:
	if not target or target != _marked or not is_visible_in_tree() or not hud.sheet.visible:
		return false
	var unit := _marker.size.x / 134.
	var local := (mouse - _marker.position) / unit
	return Rect2(18, 13, 113, 30).has_point(local) or local.distance_to(Vector2(24, 27)) <= 22.


func points_to(mouse: Vector2, target: String) -> bool:
	return is_visible_in_tree() and hud.sheet.visible and target != "" and target == look_target and (look_area.has_point(mouse) or look_tip.has_point(mouse))


func _process(_delta: float) -> void:
	visible = hud.sheet.visible and (
		not hover_id.is_empty() or not hud.foe.is_empty() or hud.info.get("combat", false) or hud.info.has("caster")
		or (hud.loot_button and hud.loot_button.is_visible_in_tree()) or not hud.interaction_marker().is_empty()
	)
	if visible:
		queue_redraw()


static func preview_rect(screen: Rect2, center: Vector2, pointer: Vector2, size: Vector2, reserved: Array[Rect2]) -> Rect2:
	if screen.size.x < size.x or screen.size.y < size.y:
		return Rect2()
	var extent := size * .5 + Vector2(45., 34.)
	for side in [Vector2.RIGHT, Vector2.LEFT, Vector2.DOWN, Vector2.UP, Vector2(1, 1.6), Vector2(-1, 1.6), Vector2(1, -1.6), Vector2(-1, -1.6), Vector2(0, 2.3), Vector2(0, -2.3), Vector2(1, 2.7), Vector2(-1, 2.7)]:
		var corner: Vector2 = center + side * extent - size * .5
		var area := Rect2(corner.clamp(screen.position, screen.end - size).round(), size)
		if area.grow(26.).has_point(center) or area.grow(16.).has_point(pointer):
			continue
		var clear := true
		for box in reserved:
			if box.intersects(area):
				clear = false
				break
		if clear:
			return area
	return Rect2()


static func preview_detail(info: Dictionary, foe: Dictionary, age: float) -> String:
	if not info.get("combat"):
		var training := Quarry.training_hint(info, foe)
		return (training if training else "Click to select") + "  ·  Right-click to attack"
	var hp := "%d%% HP" % health_percent(foe.hp, foe.max_hp)
	var remaining: float = foe.get("remaining", 0.) - age
	if foe.get("cast") and remaining > 0.:
		return "%s  ·  %s %ss" % [hp, foe.cast, preload("res://field_action_bar.gd").countdown(remaining)]
	var stun: float = foe.get("stun_left", 0.) - age
	if stun > 0.:
		return "%s  ·  Stunned %ss" % [hp, preload("res://field_action_bar.gd").countdown(stun)]
	var victim: String = foe.get("victim", "")
	if victim:
		for member in info.party:
			if member.id == victim and member.hp > 0:
				return "%s  ·  Targeting %s" % [hp, member.name]
	return hp


static func reserve_combatants(reserved: Array[Rect2], scene, unit: float, marks: Array[Dictionary]) -> void:
	var camera: Camera3D = scene.camera
	for mark in marks:
		reserved.append(Rect2(mark.box.position / unit, mark.box.size / unit).grow(5.))
	for actor in scene.actors.values():
		if not actor.is_visible_in_tree() or actor.down:
			continue
		var tag: Label3D = actor.badge
		if tag.is_visible_in_tree() and tag.text:
			var box := preload("res://field_sign.gd").caption_bounds(camera, tag)
			if box.has_area():
				reserved.append(Rect2(box.position / unit, box.size / unit).grow(4.))
		var foot: Vector3 = actor.global_position
		var head: Vector3 = foot + Vector3.UP * actor.anchor_height
		if camera.is_position_behind(head) or camera.is_position_behind(foot):
			continue
		var top := camera.unproject_position(head) / unit
		var base := camera.unproject_position(foot) / unit
		var width := clampf(top.distance_to(base) * .3, 25., 96.)
		reserved.append(Rect2(base, Vector2.ZERO).expand(top).grow_individual(width, 6., width, 6.))


func _draw_preview(marks: Array[Dictionary]) -> void:
	if not hover_id or hud.touch or hover_id == hud.foe.get("id", ""):
		return
	var actor = game.actors.get(hover_id)
	if not actor or not actor.is_visible_in_tree() or actor.down:
		return
	var camera: Camera3D = game.camera
	var chest: Vector3 = actor.global_position + Vector3.UP * actor.anchor_height * .51
	if not camera.is_position_in_frustum(chest):
		return
	var foe: Dictionary = {}
	for entry in hud.info.enemies:
		if entry.id == hover_id:
			foe = entry
			break
	if foe.is_empty() or foe.hp <= 0:
		return
	var unit: float = hud.sheet.scale.x
	var center := camera.unproject_position(chest) / unit
	var mouse := get_viewport().get_mouse_position() / unit
	var frame := Rect2(Vector2.ZERO, hud.sheet.size).grow(-8.)
	var reserved := _hud_obstacles(unit)
	if look_target:
		reserved.append(Rect2(look_area.position / unit, look_area.size / unit))
		reserved.append(Rect2(look_tip.position / unit, look_tip.size / unit))
	if hud.info.get("combat") or not marks.is_empty():
		reserve_combatants(reserved, game, unit, marks)
	elif actor.badge.is_visible_in_tree():
		var tag := preload("res://field_sign.gd").caption_bounds(camera, actor.badge)
		reserved.append(Rect2(tag.position / unit, tag.size / unit))
	if _marker.has_area() and _marked:
		reserved.append(Rect2(_marker.position / unit, _marker.size / unit))
	var title := "Lv %d  ·  %s" % [foe.level, foe.name]
	var label: float = hud.font.get_string_size(title, HORIZONTAL_ALIGNMENT_LEFT, -1, 16).x
	var hint := preview_detail(hud.info, foe, hud.age)
	var hint_width: float = hud.font.get_string_size(hint, HORIZONTAL_ALIGNMENT_LEFT, -1, 13).x
	var area := preview_rect(frame, center, mouse, Vector2(ceilf(maxf(label, hint_width)) + 70., 63.), reserved)
	draw_set_transform(center * unit, 0., Vector2.ONE * unit)
	for side in [-1., 1.]:
		var arc := PackedVector2Array([Vector2(19 * side, -9), Vector2(25 * side, 0), Vector2(19 * side, 9)])
		draw_polyline(arc, INK, 5., true)
		draw_polyline(arc, Color("fff3bf"), 2., true)
	if area.has_area():
		draw_set_transform(area.position * unit, 0., Vector2.ONE * unit)
		hud.panels.draw(self, Rect2(Vector2.ZERO, area.size), Color("d59b52"), Color("091522"), 7)
		draw_string(hud.font, Vector2(55, 23), title, HORIZONTAL_ALIGNMENT_LEFT, -1, 16, Quarry.target_color(hud.info, foe.level))
		draw_string(hud.font, Vector2(55, 46), hint, HORIZONTAL_ALIGNMENT_LEFT, -1, 13, Color("fff2d9"))
		draw_set_transform((area.position + Vector2(28, 31)) * unit, 0., Vector2.ONE * unit * .8)
		Quarry.medallion(self, Vector2.ZERO, foe, false, hud.info.get("contract_id", ""))
	draw_set_transform(Vector2.ZERO)


func _draw() -> void:
	var marks := cast_marks(game)
	_draw_focus(marks)
	_draw_preview(marks)


static func look_position(screen: Rect2, desired: Vector2, direction: Vector2, reserved: Array[Rect2]) -> Vector2:
	var footprint := Rect2(-20., -20., 40., 40.).merge(Rect2(-direction * 67. - Vector2(38., 23.), Vector2(76., 46.)))
	var room := Rect2(screen.position - footprint.position, screen.size - footprint.size)
	var tip := desired.clamp(room.position, room.end)
	var blocked: Array[Rect2] = []
	var xs := [tip.x]
	var ys := [tip.y]
	var best := Vector2.INF
	var score := INF
	for area in reserved:
		if not area.has_area():
			continue
		var zone := Rect2(area.position - footprint.end, area.size + footprint.size).grow(4.)
		blocked.append(zone)
	if not blocked.any(func(zone): return zone.has_point(tip)):
		return tip
	for zone in blocked:
		xs.append(zone.position.x - 1.)
		xs.append(zone.end.x)
		ys.append(zone.position.y - 1.)
		ys.append(zone.end.y)
	for x in xs:
		if x < room.position.x or x > room.end.x:
			continue
		for y in ys:
			var candidate := Vector2(x, y)
			var cost := candidate.distance_squared_to(tip)
			if cost >= score or y < room.position.y or y > room.end.y:
				continue
			var free := true
			for zone in blocked:
				if zone.has_point(candidate):
					free = false
					break
			if free:
				best = candidate
				score = cost
	return best


func _hud_obstacles(unit: float) -> Array[Rect2]:
	var reserved := caption_controls(hud)
	for control in [hud.joystick, game.shelf.trigger, game.tactics.trigger, hud.loot_button]:
		if control and control.is_visible_in_tree():
			var area: Rect2 = control.get_global_rect()
			reserved.append(Rect2(area.position / unit, area.size / unit))
	if game.atlas.is_visible_in_tree():
		var map: Rect2 = game.atlas.get_global_transform_with_canvas() * game.atlas.window
		reserved.append(Rect2(map.position / unit, map.size / unit))
	if hud.pack.is_visible_in_tree():
		var start := Vector2(hud.bar_start - 10., hud.sheet.size.y - hud.bar_offset - 132.)
		reserved.append(Rect2(start, Vector2(hud.pack.get_rect().end.x + 10., hud.sheet.size.y) - start))
	return reserved


static func flight_tip(
	view: Camera3D, body: Node3D, tip: Vector2, unit: float,
	obstacles: Array[Rect2], marks: Array[Dictionary]
) -> Vector2:
	var ears := body.to_global(Vector3(0., 1.5, .125))
	if view.is_position_behind(ears):
		return Vector2.INF
	tip.y = minf(tip.y, view.unproject_position(ears).y - 11. * unit)
	var box := Rect2(tip / unit - Vector2(13, 12), Vector2(26, 19))
	if box.position.y < 0. or obstacles.any(func(zone): return zone.intersects(box)):
		return Vector2.INF
	var pixels := Rect2(box.position * unit, box.size * unit)
	for cue in marks:
		if pixels.intersects(cue.box):
			return Vector2.INF
	return tip


func _draw_focus(marks: Array[Dictionary]) -> void:
	look_target = ""
	_marked = ""
	_escape_center = Vector2.INF
	var site_id: String = hud.interaction_marker()
	if site_id and game.markers.has(site_id):
		_draw_interaction(game.markers[site_id])
	if hud.loot_button and not hud.info.get("combat", false):
		var drop = game.drops.shortcut_marker(hud.loot_button)
		if drop:
			_draw_loot(drop.center(), game.camera, hud.sheet.scale.x)
	for mark in marks:
		_draw_cast(mark)
	if hud.danger != 2 and hud.info.get("combat"):
		_exposure()
	var enemy = game.actors.get(hud.foe.get("id", ""))
	if not enemy or not enemy.visible or enemy.down:
		return
	var camera: Camera3D = game.camera
	var chest: Vector3 = enemy.global_position + Vector3.UP * enemy.anchor_height * .51
	var size := get_viewport_rect().size
	var scale_ui: float = hud.sheet.scale.x
	if not hud.info.get("combat", false):
		for id in hud.info.get("focus", {}).get("assist_ids", []):
			_draw_assist(game.actors.get(id), camera, scale_ui)
	var center := size * .5
	var local := camera.to_local(chest)
	var behind := local.z >= -camera.near
	var offset := Vector2(local.x, -local.y)
	if not behind:
		offset = camera.unproject_position(chest) - center
	var point := center + offset
	var radius := clampf(245. / maxf(.1, -local.z), 16., 38.) * scale_ui
	var margin := radius + 17 * scale_ui
	var bounds := Rect2(Vector2.ZERO, size).grow(-margin)
	var obstacles := _hud_obstacles(scale_ui)
	var target_area := Rect2(point / scale_ui, Vector2.ZERO).grow(radius / scale_ui)
	if behind or not bounds.has_point(point) or obstacles.any(func(area): return area.intersects(target_area)):
		var direction := offset.normalized() if offset.length_squared() > .001 else Vector2.DOWN
		var extent := (center - Vector2.ONE * margin).max(Vector2.ONE)
		var factor := maxf(absf(direction.x) / extent.x, absf(direction.y) / extent.y)
		var desired := (center + direction / factor) / scale_ui
		for mark in marks:
			obstacles.append(Rect2(mark.box.position / scale_ui, mark.box.size / scale_ui))
		var tip := look_position(Rect2(Vector2.ZERO, hud.sheet.size).grow(-8.), desired, direction, obstacles)
		if not tip.is_finite():
			return
		tip *= scale_ui
		# Give the directional arrow a distance so it cannot be mistaken
		# for a nearby enemy standing under the pointer.
		var aim: Dictionary = hud.info.get("focus", {})
		if aim.has("distance"):
			var pos := tip - direction * (67 * scale_ui)
			look_target = hud.foe.id
			look_area = Rect2(pos - Vector2(38, 23) * scale_ui, Vector2(76, 46) * scale_ui)
			look_tip = Rect2(tip - Vector2.ONE * 20 * scale_ui, Vector2.ONE * 40 * scale_ui)
			draw_set_transform(pos, 0., Vector2.ONE * scale_ui)
			var plaque := Rect2(-36, -21, 72, 42)
			draw_rect(plaque, Color("132733"))
			draw_rect(plaque, GOLD, false, 1.)
			draw_string(hud.font, Vector2(-36, -4), "%.1f m" % aim.distance,
				HORIZONTAL_ALIGNMENT_CENTER, 72, 15, GOLD)
			draw_string(hud.font, Vector2(-36, 14), "Look" if hud.touch else "Look · End",
				HORIZONTAL_ALIGNMENT_CENTER, 72, 13, Color("daedea"))
		draw_set_transform(tip, direction.angle(), Vector2.ONE * scale_ui)
		var arrow := PackedVector2Array(
			[Vector2(6, 0), Vector2(-15, -11), Vector2(-10, 0), Vector2(-15, 11), Vector2(6, 0)]
		)
		draw_colored_polygon(arrow, SCARLET)
		draw_polyline(arrow, INK, 5, true)
		draw_polyline(arrow, GOLD, 2, true)
		return
	_attack_edge(camera, enemy.global_position, scale_ui)
	var area := marker_rect(game)
	if area.has_area():
		_marker = area
		_marked = enemy.actor_id
		_draw_marker(area)
	else:
		var pin := point + Vector2.UP * radius
		if enemy.kind == "bat":
			pin = flight_tip(camera, enemy.body, pin, scale_ui, obstacles, marks)
		if pin.is_finite():
			draw_set_transform(pin, 0., Vector2.ONE * scale_ui)
			var mark := PackedVector2Array([
				Vector2(-10, -9), Vector2(0, -5), Vector2(10, -9), Vector2(0, 4), Vector2(-10, -9)
			])
			draw_colored_polygon(mark, SCARLET)
			draw_polyline(mark, INK, 5., true)
			draw_polyline(mark, GOLD, 2., true)
			draw_set_transform(Vector2.ZERO)
	if hud.info.get("combat") and hud.info.get("focus", {}).get("elite"):
		var room := minf(point.x - bounds.position.x, bounds.end.x - point.x)
		radius = minf(radius + room, clampf(620. / maxf(.1, -local.z), 29., 78.) * scale_ui)
	for side in [-1, 1]:
		var dir: Vector2 = Vector2.RIGHT * side
		var tip := point + dir * radius
		var ends := tip + dir * 8 * scale_ui
		var wing := Vector2.UP * 9 * scale_ui
		var bracket := PackedVector2Array([ends + wing, tip, ends - wing])
		draw_polyline(bracket, INK, 6 * scale_ui, true)
		draw_polyline(bracket, GOLD, 3 * scale_ui, true)
		Frames.roundel(self, ends + dir * 3 * scale_ui, 3.5 * scale_ui, INK)
		Frames.roundel(self, ends + dir * 3 * scale_ui, 2.5 * scale_ui, SCARLET)


static func interaction_slot(point: Vector2, radius: float, screen: Rect2, obstacles: Array[Rect2]) -> Vector2:
	for direction in [Vector2.LEFT, Vector2.RIGHT, Vector2.UP, Vector2.DOWN]:
		var at: Vector2 = point + direction * (radius + 16.)
		var area := Rect2(at, Vector2.ZERO).grow(15.)
		if screen.encloses(area) and not obstacles.any(func(other): return other.intersects(area)):
			return at
	return Vector2.INF


func _draw_interaction(marker) -> void:
	if not marker.is_visible_in_tree():
		return
	var camera: Camera3D = game.camera
	var at: Vector3 = marker.click_point()
	if not camera.is_position_in_frustum(at):
		return
	var unit: float = hud.sheet.scale.x
	var point := camera.unproject_position(at) / unit
	var obstacles := _hud_obstacles(unit)
	for other in game.markers.values():
		if not other.visible:
			continue
		if other.text:
			var area := preload("res://field_sign.gd").caption_bounds(camera, other)
			obstacles.append(Rect2(area.position / unit, area.size / unit))
		if other != marker and camera.is_position_in_frustum(other.click_point()):
			var neighbor := camera.unproject_position(other.click_point()) / unit
			obstacles.append(Rect2(neighbor, Vector2.ZERO).grow(35. / unit))
	var radius := (23. if marker.quest_mark and marker.quest_mark.visible else 15.) / unit
	var center := interaction_slot(point, radius, Rect2(Vector2.ZERO, hud.sheet.size), obstacles)
	if not center.is_finite():
		return
	draw_set_transform(center, 0., Vector2.ONE * unit)
	hud.panels.draw(self, Rect2(-13, -13, 26, 26), INK, GOLD, 5)
	draw_string(hud.font, Vector2(-13, 6), "F", HORIZONTAL_ALIGNMENT_CENTER, 26, 16, INK)
	draw_set_transform(Vector2.ZERO)


func _draw_loot(at: Vector3, camera: Camera3D, unit: float) -> void:
	var pos := camera.unproject_position(at) if camera.is_position_in_frustum(at) else Vector2.INF
	var button: Rect2 = hud.loot_button.get_global_rect()
	if get_viewport_rect().grow(-24. * unit).has_point(pos) and not button.grow(24. * unit).has_point(pos):
		draw_set_transform(pos, 0., Vector2.ONE * unit)
		for side in [-1., 1.]:
			var start: float = 0. if side > 0. else PI
			draw_arc(Vector2.ZERO, 19., start - .71, start + .71, 14, INK, 5., true)
			draw_arc(Vector2.ZERO, 19., start - .71, start + .71, 14, GOLD, 2., true)
			draw_circle(Vector2.RIGHT * 19. * side, 3.2, INK, true, -1., true)
			draw_circle(Vector2.RIGHT * 19. * side, 2., Color("fff5d4"), true, -1., true)
	else:
		var offset: Vector3 = at - game.center
		var right := camera.global_basis.x.slide(Vector3.UP).normalized()
		var direction := Vector2(offset.dot(right), offset.dot(right.cross(Vector3.UP)))
		var pin := button.position + Vector2(28., -10.) * unit
		draw_set_transform(pin, direction.angle(), Vector2.ONE * unit)
		var arrow := PackedVector2Array([Vector2(9, 0), Vector2(-6, 7), Vector2(-3, 0), Vector2(-6, -7)])
		draw_colored_polygon(arrow, GOLD)
		arrow.append(arrow[0])
		draw_polyline(arrow, INK, 2., true)
	draw_set_transform(Vector2.ZERO)


func _draw_assist(actor, camera: Camera3D, unit: float) -> void:
	if not actor or not actor.visible or actor.down:
		return
	var chest: Vector3 = actor.global_position + Vector3.UP * actor.anchor_height * .55
	if not camera.is_position_in_frustum(chest):
		return
	var screen := get_viewport_rect().size / unit
	var marker := camera.unproject_position(chest) / unit + Vector2(39, 0)
	marker = marker.clamp(Vector2(16, 16), screen - Vector2(16, 16))
	var panel := focus_bounds(hud).grow(17.)
	if panel.has_point(marker):
		marker.y = panel.end.y
	draw_set_transform(marker * unit, 0, Vector2.ONE * unit)
	var diamond := PackedVector2Array([Vector2.UP, Vector2.RIGHT, Vector2.DOWN, Vector2.LEFT, Vector2.UP])
	for i in diamond.size():
		diamond[i] *= 13
	draw_colored_polygon(diamond.slice(0, 4), INK)
	draw_polyline(diamond, GOLD, 1.8, true)
	draw_line(Vector2.LEFT * 6, Vector2.RIGHT * 6, GOLD, 3)
	draw_line(Vector2.UP * 6, Vector2.DOWN * 6, GOLD, 3)
	draw_set_transform(Vector2.ZERO, 0)


func _attack_edge(camera: Camera3D, target: Vector3, unit: float) -> void:
	var aim: Dictionary = hud.info.get("focus", {})
	if not hud.info.get("combat") or not aim.get("clear") or not aim.get("pursued"):
		return
	if aim.closing or aim.distance < aim.reach + .9 or hud.info.get("path"):
		return
	for foe in hud.info.enemies:
		if foe.get("cast"):
			return
	var member: Dictionary = hud.info.party[int(hud.info.leader)]
	var actor = game.actors.get(member.id)
	if not actor or actor.down or not actor.visible or camera.is_position_behind(actor.global_position):
		return
	var radial: Vector3 = actor.global_position - target
	radial.y = 0.
	if radial.length() < aim.reach + .9:
		return
	radial = radial.normalized() * aim.reach
	var arc := PackedVector2Array()
	for i in range(-5, 6):
		var p := target + radial.rotated(Vector3.UP, i * .13 / aim.reach)
		p.y = game.region.footing.height(p) + .06
		if camera.is_position_behind(p):
			return
		arc.append(camera.unproject_position(p))
	var from := camera.unproject_position(actor.global_position)
	var end := arc[5]
	if end.distance_to(from) < 44. * unit or not get_viewport_rect().grow(-18 * unit).has_point(end):
		return
	var dir := from.direction_to(end)
	var tip := end - dir * 5. * unit
	var wing := dir.orthogonal() * 6. * unit
	var base := tip - dir * 8. * unit
	var arrow := PackedVector2Array([base - wing, tip, base + wing])
	for line in [arc, arrow]:
		draw_polyline(line, INK, 5. * unit, true)
		draw_polyline(line, GOLD, 2.5 * unit, true)


static func focus_bounds(overlay) -> Rect2:
	var bounds: Rect2 = overlay.pursue.get_rect().merge(overlay.target.get_rect())
	var bottom := preload("res://battle_focus.gd").below_target(overlay)
	return bounds.grow_side(SIDE_BOTTOM, maxf(0., bottom - bounds.end.y))


static func caption_controls(hud) -> Array[Rect2]:
	var reserved: Array[Rect2] = []
	if not hud.sheet.is_visible_in_tree():
		return reserved
	reserved.append(guide_rect(hud))
	reserved.append_array(hud.overlay_areas)
	if hud.target.is_visible_in_tree() and hud.pursue.is_visible_in_tree() and hud.foe:
		reserved.append(focus_bounds(hud).grow(6.))
	elif hud.target.is_visible_in_tree():
		reserved.append(hud.target.get_rect().grow(6.))
	var buttons := [hud.caster_button, hud.power_button, hud.march, hud.fold, hud.light, hud.zoom]
	buttons.append(hud.more_actions)
	buttons.append_array(hud.nearby)
	for member in hud.members:
		buttons.append(member.intercept)
		buttons.append(member.mend)
	for button in buttons:
		if button.is_visible_in_tree():
			reserved.append(button.get_rect().grow(6.))
	return reserved


static func guide_rect(overlay) -> Rect2:
	var width := 306.
	if overlay.journal_button.visible:
		var title: Rect2 = overlay.journal_button.get_rect()
		width = maxf(width, title.end.x + title.size.y + 17.)
	return Rect2(0., 0., width, guide_edge(overlay) + 8.)


static func guide_edge(overlay) -> float:
	if not overlay.journal_button.visible:
		return overlay.guide_bottom
	return maxf(overlay.journal_button.get_rect().end.y, overlay.guide_bottom)


# The selected foe loses its world-space name so the focus plaque can carry
# the full title. Keep a compact match to that plaque clear of the melee.
# Combat text reserves the same rectangle when placing damage numbers.
static func marker_rect(scene) -> Rect2:
	var overlay = scene.hud
	if not overlay.get("info") or not overlay.info.get("combat") or not overlay.foe or overlay.foe.get("hp", 0) <= 0:
		return Rect2()
	var enemy = scene.actors.get(overlay.foe.id)
	if not enemy or enemy.down or not enemy.visible or overlay.foe.max_hp <= 0:
		return Rect2()
	var view: Camera3D = scene.camera
	var diving: bool = overlay.foe.get("kind") == "bat" and overlay.foe.get("remaining", 0.) > 0. and overlay.foe.get("radius", 0.) > 0.
	var at: Vector3 = enemy.global_position + Vector3.UP * enemy.anchor_height
	if diving:
		at.y += enemy.anchor_height * .32
	if view.is_position_behind(at):
		return Rect2()
	var unit: float = overlay.sheet.scale.x
	var head := view.unproject_position(at) / unit
	var factor := minf(1., 1.25 / unit)
	var area := Rect2(head.round() - Vector2(70, 45) * factor, Vector2(134, 58) * factor)
	# Lift above a nearby unselected foe's name without covering its text.
	for other in scene.actors.values():
		var tag: Label3D = other.badge
		if other == enemy or not tag.visible or not tag.is_visible_in_tree():
			continue
		if view.is_position_behind(tag.global_position):
			continue
		var offset := view.unproject_position(tag.global_position) / unit - area.get_center()
		if absf(offset.x) < 200. and absf(offset.y) < 47.:
			area.position.y -= 48. - offset.y
			break
	var edge: Vector2 = overlay.sheet.size
	# Let the pin ride below the collapsed journal and focus card on tall screens.
	if area.position.x < 300:
		area.position.y = maxf(area.position.y, guide_edge(overlay) + 3.)
	if area.end.x > edge.x - 250:
		area.position.y = maxf(area.position.y, 245.)
	var focus := focus_bounds(overlay).grow_individual(8., 8., 8., 1.)
	if unit <= 1.:
		focus.end.y = maxf(focus.end.y, overlay.target.get_rect().end.y + 98.)
	if area.intersects(focus):
		area.position.y = focus.end.y
	if (diving or unit <= 1.) and area.end.y > head.y + 14. * factor:
		return Rect2()
	var chest := view.unproject_position(at.lerp(enemy.global_position, .49)) / unit
	if area.end.y > chest.y - 12. or not Rect2(Vector2(4, 8), edge - Vector2(8, 124)).encloses(area):
		return Rect2()
	for notice: Rect2 in overlay.overlay_areas:
		if area.intersects(notice.grow(4.)):
			return Rect2()
	var marker := Rect2(area.position * unit, area.size * unit)
	for body in preload("res://field_sign.gd").clearances(view, overlay.info.get("party", []), scene.actors):
		if marker.intersects(body):
			return Rect2()
	return marker


static func cast_marks(scene) -> Array[Dictionary]:
	var marks: Array[Dictionary] = []
	var overlay = scene.hud
	var info: Dictionary = overlay.info
	var view: Camera3D = scene.camera
	var reserved: Array[Rect2] = []
	for member in info.get("party", []):
		var plan: Dictionary = member.get("tactic", {})
		var order: bool = not plan.get("cast_target", "")
		var id: String = plan.get("order_target", "") if order else plan.cast_target
		if not id or id == info.get("target") or member.hp <= 0:
			continue
		var spell: Dictionary = plan.get("channel", info if info.get("caster") == member.hero_id else {})
		var enemy = scene.actors.get(id)
		if not enemy or enemy.down or not enemy.visible:
			continue
		if not order and (spell.get("remaining", 0.) <= overlay.age or spell.get("duration", 0.) <= 0.):
			continue
		var at: Vector3 = enemy.global_position + Vector3.UP * enemy.anchor_height * .69
		if view.is_position_behind(at):
			continue
		var unit: float = overlay.sheet.scale.x
		var point := view.unproject_position(at) / unit
		var screen := Rect2(Vector2.ZERO, overlay.sheet.size).grow(-8.).grow_side(SIDE_BOTTOM, -108. - overlay.bar_offset)
		if not screen.has_point(point):
			continue
		if reserved.is_empty():
			reserved.append(guide_rect(overlay))
			for panel: Rect2 in overlay.overlay_areas:
				reserved.append(panel.grow(5.))
			reserved.append(Rect2(screen.end.x - 246., 0., 254., 245.))
			reserved.append(overlay.target.get_rect().merge(overlay.pursue.get_rect()).grow(8.).grow_side(SIDE_BOTTOM, 90.))
			var plaque := marker_rect(scene)
			if plaque.has_area():
				reserved.append(Rect2(plaque.position / unit, plaque.size / unit).grow(6.))
			for body in preload("res://field_sign.gd").clearances(view, info.party, scene.actors):
				reserved.append(Rect2(body.position / unit, body.size / unit).grow(4.))
			for actor in scene.actors.values():
				var tag: Label3D = actor.badge
				if tag.is_visible_in_tree() and tag.text:
					var box := preload("res://field_sign.gd").caption_bounds(view, tag)
					reserved.append(Rect2(box.position / unit, box.size / unit).grow(4.))
		var side := -1. if point.x < screen.get_center().x else 1.
		var size := Vector2(100, 34) * minf(1., 1.4 / unit)
		for shift in [Vector2(side, -.5), Vector2(-side, -.5), Vector2(side, .5), Vector2(-side, .5), Vector2(0, -1.5), Vector2(side, 1.4), Vector2(-side, 1.4), Vector2(side * 1.6, .5), Vector2(-side * 1.6, .5)]:
			var pos: Vector2 = point + shift * Vector2(size.x, size.y * 1.8)
			var area := Rect2(pos.round() - size * .5, size)
			if not screen.encloses(area) or reserved.any(func(rect: Rect2): return rect.intersects(area)):
				continue
			reserved.append(area.grow(5.))
			marks.append({"box": Rect2(area.position * unit, area.size * unit), "point": point * unit,
				"name": member.name, "spell": spell.get("cast", ""), "portrait": member.hero_id if order else "",
				"progress": 0. if order else 1. - (spell.remaining - overlay.age) / spell.duration})
			break
	return marks


func _draw_cast(mark: Dictionary) -> void:
	var box: Rect2 = mark.box
	var unit := box.size.x / 100.
	var tip: Vector2 = mark.point
	var edge := Color("89e6af") if mark.portrait else Color("93edfc")
	var origin := box.get_center()
	var axis := origin.direction_to(tip)
	tip -= axis * 10. * unit
	draw_line(origin, tip, INK, 4. * unit, true)
	draw_line(origin, tip, edge, 1.5 * unit, true)
	Frames.roundel(self, tip, 4. * unit, INK)
	Frames.roundel(self, tip, 2.5 * unit, edge)
	draw_set_transform(box.position, 0., Vector2.ONE * unit)
	hud.panels.draw(self, Rect2(0, 0, 100, 34), edge, Color("102436"), 6)
	if mark.portrait:
		if hud.PORTRAITS.has(mark.portrait):
			draw_texture_rect(hud.PORTRAITS[mark.portrait], Rect2(5, 4, 26, 26), false)
		draw_string(hud.font, Vector2(32, 22), mark.name, HORIZONTAL_ALIGNMENT_CENTER, 64, 15, Color.WHITE)
		draw_set_transform(Vector2.ZERO)
		return
	var inset := 7.
	for skill in hud.skills:
		if skill.name == mark.spell and hud.ICONS.has(skill.icon):
			draw_texture_rect(hud.ICONS[skill.icon], Rect2(5, 4, 26, 26), false)
			inset = 34.
			break
	var width := 93. - inset
	draw_rect(Rect2(inset, 24, width, 4), Color("36546a"))
	draw_rect(Rect2(inset, 24, width * clampf(mark.progress, 0., 1.), 4), edge)
	draw_string(hud.font, Vector2(inset, 19), mark.name, HORIZONTAL_ALIGNMENT_CENTER, width, 15, Color.WHITE)
	draw_set_transform(Vector2.ZERO)


static func health_percent(hp: int, maximum: int) -> int:
	if hp <= 0 or maximum <= 0:
		return 0
	return 100 if hp >= maximum else clampi(roundi(100. * hp / maximum), 1, 99)


func _draw_marker(area: Rect2) -> void:
	var unit := area.size.x / 134.
	var foe: Dictionary = hud.foe
	draw_set_transform(area.position, 0., Vector2.ONE * unit)
	draw_rect(Rect2(18, 14, 112, 28), INK)
	var hovered: bool = not hud.touch and hits_marker(get_viewport().get_mouse_position(), foe.id)
	draw_rect(Rect2(18, 14, 112, 28), Color("fff3bf") if hovered else GOLD, false, 4. if hovered else 2.)
	draw_rect(Rect2(42, 17, 85, 22), Color("4a1c21"))
	var fill := 85. * clampf(float(foe.hp) / foe.max_hp, 0., 1.)
	draw_rect(Rect2(42, 17, fill, 22), Color("bb3037"))
	var word := "%d%%" % health_percent(foe.hp, foe.max_hp)
	draw_string_outline(hud.font, Vector2(43, 35), word, HORIZONTAL_ALIGNMENT_CENTER, 84, 19, 5, INK)
	draw_string(hud.font, Vector2(43, 35), word, HORIZONTAL_ALIGNMENT_CENTER, 84, 19, Color.WHITE)
	var tip := PackedVector2Array([Vector2(61, 42), Vector2(70, 53), Vector2(79, 42)])
	draw_polyline(tip, INK, 5., true)
	draw_colored_polygon(tip, GOLD)
	draw_set_transform(area.position + Vector2(24, 27) * unit, 0., Vector2.ONE * unit * .8)
	Quarry.medallion(self, Vector2.ZERO, foe, hud.info.get("focus", {}).get("elite", false), hud.info.get("contract_id", ""))
	draw_set_transform(Vector2.ZERO)


# The server accounts for line of sight and overlapping casts. A displaced
# marker keeps a short pointer to the actual ground contact in a tight group.
static func _exit_tip(scene, foot: Vector2, destination: Dictionary, r: float) -> Vector2:
	var camera: Camera3D = scene.camera
	var ground := Vector3(destination.x, 0., destination.z)
	ground.y = scene.region.footing.height(ground) + .06
	if camera.is_position_behind(ground):
		return Vector2.INF
	var delta := camera.unproject_position(ground) - foot
	if delta.length() < 1.:
		return Vector2.INF
	return foot + delta.normalized() * clampf(delta.length(), r * 3., r * 4.)


func _draw_exit(foot: Vector2, end: Vector2, r: float) -> void:
	var axis := foot.direction_to(end)
	var side := axis.orthogonal() * r * .62
	var stroke := maxf(3.5, r * .21)
	_escape_center = end - axis * r * .6
	_escape_radius = maxf(r + 4., (24. if hud.touch else 17.) * hud.sheet.scale.x)
	var hovered: bool = not hud.touch and get_viewport().get_mouse_position().distance_to(_escape_center) <= _escape_radius
	Frames.roundel(self, _escape_center, r + 2., Color("102125ef"))
	Frames.roundel(self, _escape_center, r + 1., Color("ffe38d") if hovered else Color("66ddcf"), true)
	for i in 2:
		var tip := end - axis * r * .62 * i
		var base := tip - axis * r * .52
		var arrow := PackedVector2Array([base + side, tip, base - side])
		draw_polyline(arrow, INK, stroke * 2., true)
		draw_polyline(arrow, Color("85ffed"), stroke, true)


static func _needs_escape(info: Dictionary, age: float) -> bool:
	var slot := 1 << int(info.leader)
	var exposed := false
	for enemy in info.get("enemies", []):
		if enemy.get("remaining", 0.) <= age or not (int(enemy.get("impact_slots", 0)) & slot):
			continue
		if exposed or enemy.get("opener_travel", 0.) > 0. or enemy.get("flank_exit", false):
			return true
		exposed = true
	return false


static func exposure_marks(scene, area: Rect2, reserved: Array[Rect2]) -> Array[Dictionary]:
	var marks: Array[Dictionary] = []
	var overlay = scene.hud
	if not overlay.info.get("combat") or overlay.danger == 2:
		return marks
	var camera: Camera3D = scene.camera
	var prominent: bool = overlay.danger == 1
	var r := (18. if prominent else 14.) * minf(1.5, overlay.sheet.scale.x)
	var reach := maxf(12., r) * clampf(area.size.y / area.size.x - .15, 1., 2.1)
	var arrow := Rect2()
	var taken: Array[Vector2] = []
	var party: Array = overlay.info.party
	var leader := int(overlay.info.leader)
	for offset in party.size():
		var i := (leader + offset) % party.size()
		var member: Dictionary = party[i]
		var fraction := preload("res://party_frame.gd").impact_fraction(member, overlay.age)
		if fraction <= 0.:
			continue
		var actor = scene.actors.get(member.id)
		if not actor or actor.down or not actor.visible or camera.is_position_behind(actor.global_position):
			continue
		var foot := camera.unproject_position(actor.global_position)
		if not area.has_point(foot):
			continue
		var tip := Vector2.INF
		if i == leader and member.has("dodge_exit"):
			var starter: bool = party.size() == 1 and member.get("level", 1) <= 2
			var staggered := int(member.get("impact_total", 0)) > int(member.get("impact_damage", 0))
			if (
				starter or prominent or staggered or member.get("impact_lethal") or member.get("chain_lethal")
				or _needs_escape(overlay.info, overlay.age)
			):
				tip = _exit_tip(scene, foot, member.dodge_exit, reach)
				if tip.is_finite():
					var center := tip - foot.direction_to(tip) * reach * .6
					arrow = Rect2(center, Vector2.ZERO).grow(reach + 4.)
					reserved.append(arrow)
		var spot := exposure_spot(foot, taken, area, r, prominent, arrow)
		if spot.is_finite():
			taken.append(spot)
			reserved.append(Rect2(foot, Vector2.ZERO).grow(4.).merge(Rect2(spot, Vector2.ZERO).grow(r + 10.)))
		if spot.is_finite() or tip.is_finite():
			marks.append({"slot": i, "fraction": fraction, "foot": foot, "tip": tip, "reach": reach, "spot": spot, "radius": r})
	return marks


func _exposure() -> void:
	for mark in exposure_marks(game, get_viewport_rect(), []):
		var i: int = mark.slot
		var member: Dictionary = hud.info.party[i]
		var foot: Vector2 = mark.foot
		var spot: Vector2 = mark.spot
		var r: float = mark.radius
		var fraction: float = mark.fraction
		if mark.tip.is_finite():
			_escape_leader = member.id
			_escape_goal = Vector2(member.dodge_exit.x, member.dodge_exit.z)
			_draw_exit(foot, mark.tip, mark.reach)
		if not spot.is_finite():
			continue
		var covered: bool = member.get("impact_guarded", false) and not member.get("impact_lethal") and not member.get("chain_lethal")
		var edge := Color("fff2a9") if hud.danger == 1 else GOLD
		if covered:
			edge = Color("9ff5ff")
		draw_line(foot, spot, INK, 5., true)
		draw_line(foot, spot, edge, 2., true)
		Frames.roundel(self, foot, 3., edge)
		Frames.roundel(self, spot, r + 6., INK)
		Frames.roundel(self, spot, r + 4., Color("155266") if covered else Color("812112"))
		var face: Texture2D = hud.portrait(member.hero_id, hud.CRESTS[i])
		draw_texture_rect(face, Rect2(spot - Vector2.ONE * r, Vector2.ONE * r * 2.), false)
		Frames.roundel(self, spot, r, Color("36a8cc") if covered else SCARLET, true)
		var arc := TAU * fraction
		if arc > .001:
			draw_arc(spot, r + 3., -PI * .5, arc - PI * .5, 40, edge, 3., true)
		if covered:
			var crest := spot + Vector2.DOWN * r
			var shield := PackedVector2Array([
				crest + Vector2(-6, -4), crest + Vector2(0, -6), crest + Vector2(6, -4),
				crest + Vector2(5, 3), crest + Vector2(0, 7), crest + Vector2(-5, 3), crest + Vector2(-6, -4)
			])
			draw_colored_polygon(shield, Color("155266"))
			draw_polyline(shield, INK, 4., true)
			draw_polyline(shield, edge, 2., true)
			draw_line(crest + Vector2.UP * 3., crest + Vector2.DOWN * 4., edge, 2., true)
		if hud.danger == 1:
			var flag := spot + Vector2.RIGHT * r
			Frames.roundel(self, flag, 10., INK)
			Frames.roundel(self, flag, 8., SCARLET)
			draw_line(flag - Vector2.UP * 1., flag + Vector2.UP * 5., Color.WHITE, 3., true)
			Frames.roundel(self, flag + Vector2.DOWN * 4., 1.7, Color.WHITE)


static func exposure_spot(foot: Vector2, taken: Array[Vector2], area: Rect2, radius: float, prominent: bool, arrow := Rect2()) -> Vector2:
	var margin := radius + (10. if prominent else 9.)
	var bounds := area.grow(-margin)
	for axis in [Vector2.DOWN, Vector2.RIGHT, Vector2.LEFT, Vector2.UP, Vector2.ONE, Vector2(-1., 1.), Vector2(1., -1.), -Vector2.ONE]:
		var point: Vector2 = foot + axis * margin * 1.55
		if not bounds.has_point(point):
			continue
		if arrow.has_area() and point.distance_to(arrow.get_center()) <= margin + arrow.size.x * .5:
			continue
		if taken.all(func(p): return p.distance_to(point) > margin * 2.):
			return point
	return Vector2.INF
