extends Button
## The title opens the journal. The route below it acts on the displayed
## objective only. Keep deliveries, choices and claims inside their menus.

const Journal := preload("res://field_journal.gd")
const BADGE := preload("res://compass/quest.svg")
var tutor: Button
var teacher := ""
var order := ""
var caption := ""
var pressed_order := ""


func _ready() -> void:
	button_down.connect(func(): pressed_order = order)


func follow(hud) -> void:
	if visible and order and pressed_order == order:
		if order.begins_with("talk:") or order.begins_with("use:"):
			hud.ordered.emit(order)
			return
		if order.begins_with("journal:"):
			hud.journal.emit()
			return
		hud.show_map.emit()
		if hud.info.get("first_steps"):
			hud.ordered.emit("guide:seen")


func refresh(hud, y: float) -> void:
	order = ""
	var quest: Dictionary = hud.tracked
	if hud.collapsed or hud.info.combat or hud.info.get("hide_objective") or not quest:
		hide()
		return
	if Journal.has_stations(hud.info, quest):
		order = "map:" + quest.id
		caption = "Map explored stations"
		hud._place(self, 17, y, 276, 54, caption)
		return
	var talk := Journal.conversation(quest)
	if talk:
		order = talk
		caption = "Discuss reward  ›" if quest.get("ready") else "Discuss quest  ›"
		hud._place(self, 17, y, 276, 54, caption)
		return
	var command: String = quest.get("action", "")
	var destination: String = command.substr(4) if command.begins_with("use:") else quest.get("next_site", "")
	var site: Dictionary = quest.get("beacon", quest.get("trophy_site", hud.sites.get(destination, {})))
	if quest.get("beacon"):
		destination = site.id
		command = ""
	if site.get("resource") and site.get("search_area"):
		order = "journal:" + quest.id
		caption = "Search %s  ›" % site.search_area
		hud._place(self, 17, y, 276, 54, caption)
		return
	if not site or site.get("resource"):
		hide()
		return
	var leader: Dictionary = hud.info.party[int(hud.info.leader)]
	var offset := Vector2(site.x - leader.x, site.z - leader.z)
	var nearby := Journal.nearby(hud.info, destination)
	var hosts = hud.info.get("quest_hosts")
	var errand = hud.info.get("detour")
	var can_use: bool = command.begins_with("use:") and not nearby.is_empty() and not nearby.get("missing_trade")
	if can_use and nearby.get("trial") and site.get("kind") == "story":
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
			caption = "Talk to %s  ›" % (errand.speaker if errand and errand.host == destination else site.name)
	elif can_use and site.get("kind") in ["detour_work", "detour"] and nearby.get("label"):
		order = command
		caption = nearby.label + "  ›"
	else:
		order = "map:" + destination
		caption = bearing(offset) + "   ·   Show on map"
	hud._place(self, 17, y, 276, 54, caption)


static func bearing(offset: Vector2) -> String:
	if offset.length_squared() < .01:
		return "Here  ·  0 m"
	var directions := ["E", "SE", "S", "SW", "W", "NW", "N", "NE"]
	var index := posmod(roundi(offset.angle() / (PI * .25)), 8)
	return "%s  ·  %d m" % [directions[index], ceili(offset.length())]


func draw_goal(hud, objective: String) -> void:
	var box := get_rect()
	var shade := Color("193b41") if is_hovered() else Color("0b1b26ed")
	hud._box(box, hud.GOLD if is_hovered() else hud.BRASS, shade)
	var badge := Rect2(box.position + Vector2(7, 11), Vector2(32, 32))
	if hud.tracked.get("offer"):
		hud.sheet.draw_texture_rect(BADGE, badge, false)
	else:
		var c := badge.get_center()
		var ready: bool = hud.tracked.get("ready", false)
		var tint: Color = hud.GOLD if ready else Color("9bcfd4")
		hud.sheet.draw_circle(c, 15, Color("0b141c"))
		hud.sheet.draw_arc(c, 14, 0, TAU, 36, tint, 1.8, true)
		if ready:
			hud._text(badge, "?", 23, tint)
		elif hud.tracked.get("subtask", false) and hud.tracked.get("progress"):
			hud._text(badge, hud.tracked.progress.replace(" ", ""), 13, tint)
		else:
			hud.sheet.draw_arc(c, 9, 0, TAU, 4, tint, 1.8, true)
			hud.sheet.draw_circle(c, 3, tint)
	var line := Rect2(box.position + Vector2(45, 4), Vector2(225, 22))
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


func _near_teacher(hud) -> bool:
	for option in hud.options:
		if "use:" + option.id == hud.tracked.get("instructor", ""):
			return true
	return false


func training(hud, y: float) -> void:
	# Creation can close before the first field snapshot. Create the
	# button only when the HUD can take ownership in the same call.
	if not tutor:
		tutor = Button.new()
		hud._button(tutor, _visit.bind(hud))
		tutor.button_down.connect(func(): teacher = hud.tracked.get("instructor", ""))
	tutor.visible = (
		visible
		and not hud.steps.visible
		and _near_teacher(hud)
		and (not hud.touch or y + 42 < hud.joystick.position.y)
	)
	if tutor.visible:
		hud._place(tutor, 17, y, 276, 41, "Meet the local instructor")


func _visit(hud) -> void:
	if tutor.visible and _near_teacher(hud) and teacher == hud.tracked.get("instructor", ""):
		hud.ordered.emit(teacher)


func draw_tutor(hud) -> void:
	var r := tutor.get_rect()
	hud._box(r, hud.GOLD if tutor.is_hovered() else hud.BRASS)
	var lesson: String = hud.tracked.get("lesson", "")
	var label := "Visit class trainer" if lesson.is_empty() else "Training   ·   " + lesson
	hud._text(r, label + "   ›", 15, hud.GOLD)
