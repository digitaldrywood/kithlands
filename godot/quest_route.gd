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
		hud.ordered.emit(order)
		if hud.info.get("first_steps"):
			hud.ordered.emit("guide:seen")


func refresh(hud, y: float) -> void:
	order = ""
	var quest: Dictionary = hud.tracked
	if hud.collapsed or hud.info.combat or hud.info.get("hide_objective") or not quest:
		hide()
		return
	var command: String = quest.get("action", "")
	if not command.begins_with("use:"):
		hide()
		return
	var site: Dictionary = hud.sites.get(command.substr(4), {})
	if not site or site.get("resource"):
		hide()
		return
	var leader: Dictionary = hud.info.party[int(hud.info.leader)]
	var distance := Vector2(leader.x, leader.z).distance_to(Vector2(site.x, site.z))
	var prompt := "Follow" if distance > 1.9 else "Visit"
	var path: Array = hud.info.path if hud.info.get("path") else []
	if path:
		var end: Dictionary = path.back()
		if Vector2(end.x, end.z).distance_to(Vector2(site.x, site.z)) < 2:
			prompt = "En route"
	order = command
	caption = "%s   ·   %d m" % [prompt, ceili(distance)]
	hud._place(self, 17, y, 276, 54, "Follow this objective")


func draw_goal(hud, lines: PackedStringArray) -> void:
	var box := get_rect()
	var shade := Color("193b41") if is_hovered() else Color("0b1b26ed")
	hud._box(box, hud.GOLD if is_hovered() else hud.BRASS, shade)
	hud.sheet.draw_texture_rect(BADGE, Rect2(box.position + Vector2(7, 11), Vector2(32, 32)), false)
	var line := Rect2(box.position + Vector2(45, 4), Vector2(225, 22))
	hud._text(line, lines[0], 15, hud.LIGHT, HORIZONTAL_ALIGNMENT_LEFT)
	line.position.y += 22
	if lines[1]:
		hud._text(line, lines[1], 14, hud.LIGHT, HORIZONTAL_ALIGNMENT_LEFT)
	else:
		hud._text(line, caption, 13, hud.GOLD, HORIZONTAL_ALIGNMENT_LEFT)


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
		and hud.tracked.has("instructor")
		and (not hud.touch or y + 42 < hud.joystick.position.y)
	)
	if tutor.visible:
		hud._place(tutor, 17, y, 276, 41, "Meet the local instructor")


func _visit(hud) -> void:
	if tutor.visible and teacher and teacher == hud.tracked.get("instructor", ""):
		hud.ordered.emit(teacher)


func draw_tutor(hud) -> void:
	var r := tutor.get_rect()
	hud._box(r, hud.GOLD if tutor.is_hovered() else hud.BRASS)
	var lesson: String = hud.tracked.get("lesson", "")
	var label := "Visit class trainer" if lesson.is_empty() else "Training   ·   " + lesson
	hud._text(r, label + "   ›", 15, hud.GOLD)
