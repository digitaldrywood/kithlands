extends Button
## The title opens the journal. The route below it acts on the displayed
## objective only. Keep deliveries, choices and claims inside their menus.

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
		hud.show_map.emit()
		if hud.info.get("first_steps"):
			hud.ordered.emit("guide:seen")


func refresh(hud, y: float) -> void:
	order = ""
	var quest: Dictionary = hud.tracked
	if hud.collapsed or hud.info.combat or hud.info.get("hide_objective") or not quest:
		hide()
		return
	var command: String = quest.get("action", "")
	var destination: String = command.substr(4) if command.begins_with("use:") else quest.get("next_site", "")
	var site: Dictionary = hud.sites.get(destination, {})
	if not site or site.get("resource"):
		hide()
		return
	var leader: Dictionary = hud.info.party[int(hud.info.leader)]
	var offset := Vector2(site.x - leader.x, site.z - leader.z)
	order = destination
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
	hud.sheet.draw_texture_rect(BADGE, Rect2(box.position + Vector2(7, 11), Vector2(32, 32)), false)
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
