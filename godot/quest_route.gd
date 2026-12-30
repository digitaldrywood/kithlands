extends Button
## The title opens the journal. The route below it acts on the displayed
## objective only. Keep deliveries, choices and claims inside their menus.

signal scout_foe(id: String)
signal face_foe(id: String)
signal face_site(id: String)
signal preview_quest(id: String)

const Journal := preload("res://field_journal.gd")
const BADGE := preload("res://compass/quest.svg")
var secondary: Button
var held_action := ""
var secondary_action := ""
var secondary_label := ""
var secondary_detail := ""
var order := ""
var caption := ""
var pressed_order := ""
var destination_delta := Vector2.ZERO
var view_bearing := 0.
var show_direction := false
var tracker_width := 276.
var tap := 39.
var point := 15
var goal_height := 54.


func size_tracker(units: float) -> void:
	tap = ceilf(44. * units) if units else 39.
	point = ceili(13. * units) if units else 15
	tracker_width = clampf(roundf(244. * units), 316., 502.) if units else 276.
	goal_height = 3. * (point + 5.) + 10. if units else 54.


func _place_goal(hud, y: float) -> void:
	hud._place(self, 17, y, tracker_width, goal_height, caption)


func _ready() -> void:
	button_down.connect(func(): pressed_order = order)


func follow(hud) -> void:
	if visible and order and pressed_order == order:
		if order.begins_with("view:"):
			face_site.emit(order.trim_prefix("view:"))
			return
		if order.begins_with("scout:"):
			scout_foe.emit(order.trim_prefix("scout:"))
			return
		if order.begins_with("face:"):
			face_foe.emit(order.trim_prefix("face:"))
			return
		if order.begins_with("talk:") or order.begins_with("use:"):
			hud.ordered.emit(order)
			return
		if order.begins_with("journal:"):
			hud.journal.emit()
			return
		hud.show_map.emit()
		if hud.info.get("first_steps"):
			hud.ordered.emit("guide:seen")


func _patrol(info: Dictionary, id: String, leader: Dictionary) -> bool:
	var enemy := Journal.patrol(info, id)
	if not enemy:
		return false
	var selected: bool = info.get("target") == id
	destination_delta = Vector2(enemy.x - leader.x, enemy.z - leader.z)
	order = ("face:" if selected else "scout:") + id
	caption = "%.1f m   ·   %s  ›" % [destination_delta.length(), "Face enemy" if selected else "Select enemy"]
	return true


func refresh(hud, y: float) -> void:
	order = ""
	destination_delta = Vector2.ZERO
	var quest: Dictionary = hud.tracked
	if hud.collapsed or hud.info.combat or hud.info.get("hide_objective") or not quest or quest.has("wave"):
		hide()
		return
	if Journal.has_stations(hud.info, quest):
		order = "map:" + quest.id
		caption = "Map  ·  " + hud.info.detour.map_clue if hud.info.detour.get("map_clue") else "Map explored stations"
		_place_goal(hud, y)
		return
	var talk := Journal.conversation(quest)
	if talk:
		order = talk
		caption = "Discuss reward  ›" if quest.get("ready") else "Discuss quest  ›"
		_place_goal(hud, y)
		return
	var command: String = quest.get("action", "")
	var destination: String = command.substr(4) if command.begins_with("use:") else quest.get("next_site", "")
	var site: Dictionary = quest.get("beacon", quest.get("trophy_site", hud.sites.get(destination, {})))
	if quest.get("beacon"):
		destination = site.id
		command = ""
	var nearby := Journal.nearby(hud.info, destination)
	if quest.get("search_nearby") and site.get("name"):
		order = "map:" + destination
		caption = "Map  ·  " + site.name
		_place_goal(hud, y)
		return
	if destination and destination == hud.info.get("gathering"):
		caption = "Stay still to finish"
		_place_goal(hud, y)
		return
	if command.begins_with("use:") and nearby.get("inspection") and nearby.inspection == quest.get("id"):
		order = command
		caption = "Inspect here  ›"
		_place_goal(hud, y)
		return
	if site.get("resource") and site.get("search_area"):
		order = "journal:" + quest.id
		caption = "Search %s  ›" % site.search_area
		_place_goal(hud, y)
		return
	if not site or site.get("resource"):
		hide()
		return
	var leader: Dictionary = hud.info.party[int(hud.info.leader)]
	var target := Journal.site_point(hud.info, site.get("id", destination), Vector2(site.x, site.z))
	var offset := target - Vector2(leader.x, leader.z)
	var hosts = hud.info.get("quest_hosts")
	var errand = hud.info.get("detour")
	var can_use: bool = command.begins_with("use:") and not nearby.is_empty() and not nearby.get("missing_trade")
	if (
		site.get("kind") == "story" and site.get("prop") == "trail"
		and command == "use:" + destination
		and _patrol(hud.info, destination, leader)
	):
		_place_goal(hud, y)
		return
	if can_use and site.get("kind") == "frontier" and quest.get("active"):
		order = command
		caption = quest.label + "  ›"
	elif can_use and nearby.get("travel"):
		order = command
		caption = "Travel now  ›"
		if site.get("kind") == "dungeon":
			caption = "Leave dungeon  ›" if nearby.label == site.name else nearby.label + "  ›"
	elif can_use and site.get("kind") == "story" and nearby.get("work_seconds", 0) > 0:
		order = command
		var pledge: bool = hosts != null and hosts.get(quest.get("choice_site", "")) == "pledge"
		caption = "%s   ·   %.1f s  ›" % ["Work, then review pledge" if pledge else "Start here", nearby.work_seconds]
	elif can_use and nearby.get("trial") and site.get("kind") == "story":
		order = command
		caption = nearby.label + "  ›"
	elif can_use and (
		site.get("kind") in ["npc", "council"]
		or site.get("prop") == "npc"
		or (hosts and hosts.has(destination))
		or (errand and errand.host == destination)
	):
		order = "use:" + destination
		if site.get("kind") == "story" and site.get("prop") != "npc":
			caption = "Review reward  ›" if hosts and hosts.get(destination) == "ready" else "Inspect  ›"
		else:
			var talk_to := "Talk to %s" % (errand.speaker if errand and errand.host == destination else site.name)
			if (quest.get("offer") or quest.get("ready")) and errand and errand.host == destination and Journal.errand_giver(quest, hud.info):
				caption = "Review reward  ›" if quest.get("ready") else "Review quest  ›"
			else:
				caption = "Start conversation  ›" if quest.get("objective") == talk_to else talk_to + "  ›"
	elif can_use and site.get("kind") == "sigil" and site.get("tone", 0) > 0 and nearby.get("label"):
		order = command
		caption = nearby.label + "  ›"
	elif can_use and site.get("kind") in ["detour_work", "detour", "shift", "toll", "nursery", "apiary", "roost", "conch", "testimony", "ward_marker", "work_order", "reedway", "assay", "side", "flue", "swarm", "quorum", "lift", "choir", "hearing", "wage", "grovewalk", "plumb", "dial"] and nearby.get("label"):
		order = command
		caption = nearby.label + "  ›"
		if site.kind == "dial" and quest.get("objective") == nearby.label and hud.info.get("lights") == 7:
			caption = "Learn carving  ›" if quest.get("lessons") else "Interact here  ›"
	elif (
		quest.get("offer") and site.get("kind") == "story" and command == "use:" + destination
		and nearby.is_empty() and not hud.info.get("target") and offset.length_squared() <= 144.
		and hosts and hosts.get(destination) == "offer"
	):
		destination_delta = offset
		order = "view:" + destination
		var action := "Face speaker" if site.get("prop") == "npc" else "Look at clue"
		caption = bearing(offset) + "   ·   " + action + "  ›"
	else:
		order = "map:" + destination
		if nearby.is_empty() and site.get("kind") not in preload("res://wayfinder.gd").RESOURCE_KINDS:
			destination_delta = offset
		caption = bearing(offset) + "   ·   Show on map"
		var turn: Dictionary = hud.info.get("guide_turn", {})
		if destination_delta != Vector2.ZERO and turn.get("site") == destination:
			var leg := Vector2(turn.x - leader.x, turn.z - leader.z)
			if leg.length_squared() > .0001:
				destination_delta = leg.normalized() * maxf(2., leg.length())
				caption = "Next turn  ·  " + bearing(leg) + "  ·  Map"
	_place_goal(hud, y)


static func bearing(offset: Vector2, precise := false) -> String:
	if offset.length_squared() < .01:
		return "Here  ·  0 m"
	var directions := ["E", "SE", "S", "SW", "W", "NW", "N", "NE"]
	var index := posmod(roundi(offset.angle() / (PI * .25)), 8)
	if precise:
		return "%s  ·  %.1f m" % [directions[index], offset.length()]
	return "%s  ·  %d m" % [directions[index], ceili(offset.length())]


func direction() -> Vector2:
	if not show_direction or destination_delta.length_squared() < 1.:
		return Vector2.ZERO
	return destination_delta.normalized().rotated(view_bearing)


func _draw_needle(sheet: Control, center: Vector2, axis: Vector2, radius: float) -> void:
	var tip := center + axis * radius
	var heel := center + axis * (radius - 9.)
	var wing := axis.orthogonal() * 5.
	var notch := heel + axis * 2.5
	var points := PackedVector2Array([tip, heel + wing, notch, heel - wing])
	sheet.draw_colored_polygon(points, Color("ffe18c"))
	sheet.draw_colored_polygon(PackedVector2Array([tip, notch, heel - wing]), Color("d38a37"))
	points.append(tip)
	sheet.draw_polyline(points, Color("161519"), 1.4, true)


func draw_goal(hud, objective: String) -> void:
	var box := get_rect()
	var hover := is_hovered() and not order.is_empty()
	var shade := Color("193b41") if hover else Color("0b1b26ed")
	hud._box(box, hud.GOLD if hover else hud.BRASS, shade)
	var badge_size := maxf(32., point * 2.)
	var badge := Rect2(box.position + Vector2(7, (box.size.y - badge_size) * .5), Vector2.ONE * badge_size)
	var axis := direction()
	var marked := true
	if hud.tracked.get("offer"):
		hud.sheet.draw_texture_rect(BADGE, badge, false)
	else:
		var c := badge.get_center()
		var ready: bool = hud.tracked.get("ready", false)
		var tint: Color = hud.GOLD if ready else Color("9bcfd4")
		hud.sheet.draw_circle(c, badge_size * .5 - 1., Color("0b141c"))
		hud.sheet.draw_arc(c, badge_size * .5 - 2., 0, TAU, 36, tint, 1.8, true)
		if ready:
			hud._text(badge, "?", 23, tint)
		elif hud.tracked.get("subtask", false) and hud.tracked.get("progress"):
			hud._text(badge, hud.tracked.progress.replace(" ", ""), point - 2, tint)
		elif axis:
			_draw_needle(hud.sheet, c, axis, 12.)
			marked = false
		else:
			hud.sheet.draw_arc(c, 9, 0, TAU, 4, tint, 1.8, true)
			hud.sheet.draw_circle(c, 3, tint)
	if axis and marked:
		_draw_needle(hud.sheet, badge.get_center(), axis, badge_size * .5 + 6.)
	var inset := badge_size + 13.
	var line := Rect2(box.position + Vector2(inset, 4), Vector2(box.size.x - inset - 6., 22))
	if tap > 39.:
		var wrapped: PackedStringArray = hud._lines(objective, line.size.x, point)
		var row := point + 5.
		line.size.y = row
		line.position.y = box.get_center().y - (1.5 if wrapped[1] else 1.) * row
		for part in wrapped:
			if part:
				hud._text(line, part, point, hud.LIGHT, HORIZONTAL_ALIGNMENT_LEFT)
				line.position.y += row
		hud._text(line, caption, point, hud.GOLD, HORIZONTAL_ALIGNMENT_LEFT)
		return
	var size := 15
	while size > 13 and hud.font.get_string_size(objective, HORIZONTAL_ALIGNMENT_LEFT, -1, size).x > line.size.x:
		size -= 1
	var lines: PackedStringArray = hud._lines(objective, line.size.x, size)
	if lines[1]:
		line.position.y = box.position.y + 2
		line.size.y = 16
	for text in lines:
		if text:
			hud._text(line, text, size, hud.LIGHT, HORIZONTAL_ALIGNMENT_LEFT)
			line.position.y += line.size.y
	hud._text(line, caption, 13, hud.GOLD, HORIZONTAL_ALIGNMENT_LEFT)


func _context_action(hud) -> String:
	if not visible or hud.info.combat or hud.collapsed or hud.info.get("hide_objective"):
		return ""
	if hud.tracked.get("optional_loot"):
		return "map:" + hud.tracked.optional_loot.id
	var choice: String = hud.tracked.get("choice_site", "")
	if choice and Journal.nearby(hud.info, choice):
		return "use:" + choice
	for option in hud.options:
		if option.id == hud.tracked.get("reminder_site") or "use:" + option.id == hud.tracked.get("instructor", ""):
			return "use:" + option.id
	if choice and hud.sites.has(choice):
		return "map:" + choice
	var party := Journal.party_alternative(hud.info.get("quests", []), hud.tracked)
	if party:
		return "chapter:" + party.id
	return ""


func context_button(hud, y: float) -> void:
	if not secondary:
		secondary = Button.new()
		hud._button(secondary, _visit.bind(hud))
		secondary.button_down.connect(func(): held_action = secondary_action)
	secondary_action = _context_action(hud)
	var height := maxf(tap, 44.)
	secondary.visible = (
		not secondary_action.is_empty()
		and not hud.steps.visible
		and (not hud.touch or y + height < hud.joystick.position.y)
	)
	if not secondary.visible:
		held_action = ""
		return
	secondary_detail = ""
	if secondary_action.begins_with("chapter:"):
		secondary_label = "View " + hud.tracked.alternate_quest.label
	elif hud.tracked.get("optional_loot") and secondary_action == "map:" + hud.tracked.optional_loot.id:
		var loot: Dictionary = hud.tracked.optional_loot
		var hero: Dictionary = hud.info.party[int(hud.info.leader)]
		var offset := Vector2(loot.x - hero.x, loot.z - hero.z)
		secondary_label = "Optional  ·  %s  +%dg" % [loot.name, loot.bonus]
		secondary_detail = bearing(offset) + "   ·   Show on map"
	elif hud.tracked.get("reminder_site") and secondary_action == "use:" + hud.tracked.reminder_site:
		var speaker: Dictionary = hud.sites.get(hud.tracked.reminder_site, {})
		secondary_label = "Talk to " + str(speaker.get("name", "your guide"))
		secondary_detail = "Story help"
		if secondary_action == hud.tracked.get("instructor", ""):
			var lesson: String = hud.tracked.get("lesson", "")
			secondary_detail += "   ·   " + ("Class trainer" if lesson.is_empty() else "Training: " + lesson)
	elif secondary_action == hud.tracked.get("instructor", ""):
		var lesson: String = hud.tracked.get("lesson", "")
		secondary_label = "Visit class trainer" if lesson.is_empty() else "Training   ·   " + lesson
	else:
		var hosts = hud.info.get("quest_hosts")
		var pledge: bool = hosts != null and hosts.get(hud.tracked.choice_site) == "pledge"
		secondary_label = "Optional pledge" if pledge else "Trial or combat"
		secondary_label += "   ·   Map" if secondary_action.begins_with("map:") else "   ·   Review"
		secondary_detail = hud.tracked.get("choice_name", "")
		if secondary_detail and secondary_action.begins_with("map:"):
			var site: Dictionary = hud.sites[hud.tracked.choice_site]
			var hero: Dictionary = hud.info.party[int(hud.info.leader)]
			secondary_detail += "   ·   " + bearing(Vector2(site.x - hero.x, site.z - hero.z))
	hud._place(secondary, 17, y, tracker_width, height, secondary_label)


func _visit(hud) -> void:
	var action := held_action
	held_action = ""
	if not secondary.visible or not action or action != _context_action(hud):
		return
	if action.begins_with("chapter:"):
		preview_quest.emit(action.trim_prefix("chapter:"))
	elif action.begins_with("map:"):
		hud.locate_choice.emit(action.trim_prefix("map:"))
	else:
		hud.ordered.emit(action)


func draw_context(hud) -> void:
	var r := secondary.get_rect()
	hud._box(r, hud.GOLD if secondary.is_hovered() else hud.BRASS)
	if secondary_detail:
		var line := Rect2(r.position + Vector2(8, 3), Vector2(r.size.x - 16, (r.size.y - 6.) * .5))
		hud._text(line, secondary_label, point, hud.GOLD)
		line.position.y += line.size.y
		hud._text(line, secondary_detail, point - 2, hud.LIGHT)
	else:
		hud._text(r, secondary_label + "   ›", point, hud.GOLD)
