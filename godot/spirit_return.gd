extends "res://satchel_theme.gd"

signal ordered(action: String)
const Cairn := preload("res://return_cairn.gd")
var cairn: Cairn
var shade := ColorRect.new()
var panel := Panel.new()
var title := Label.new()
var detail := Label.new()
var primary := Button.new()
var revive := Button.new()
var stage := ""
var action := ""
var destination := Vector2.ZERO
var previous_hud := true
var previous_sky := true


func _ready() -> void:
	layer = 44
	hide()
	resting = _plate(Color("1c3641"), Color("669b9f"))
	add_child(shade)
	shade.set_anchors_and_offsets_preset(Control.PRESET_FULL_RECT)
	shade.mouse_filter = Control.MOUSE_FILTER_IGNORE
	shade.draw.connect(_bearing)
	add_child(panel)
	panel.add_theme_stylebox_override("panel", _plate(Color("091724f5"), Color("b2d7ce"), 12))
	for line in [title, detail]:
		panel.add_child(line)
		line.horizontal_alignment = HORIZONTAL_ALIGNMENT_CENTER
		line.vertical_alignment = VERTICAL_ALIGNMENT_CENTER
	_label(title, 22, GOLD)
	_label(detail, 16, PAPER)
	detail.text_overrun_behavior = TextServer.OVERRUN_NO_TRIMMING
	detail.autowrap_mode = TextServer.AUTOWRAP_WORD_SMART
	for button in [primary, revive]:
		panel.add_child(button)
		button.focus_mode = Control.FOCUS_ALL
	_button(primary, "", advance)
	_button(revive, "Revive at graveyard", func(): ordered.emit("recovery:revive"))
	primary.add_theme_stylebox_override("normal", _plate(Color("195453"), Color("84d9c6")))
	primary.focus_mode = Control.FOCUS_ALL
	revive.focus_mode = Control.FOCUS_ALL
	get_viewport().size_changed.connect(_layout)


func advance() -> void:
	if departed():
		ordered.emit("recovery:" + action)


func departed() -> bool:
	return stage in ["fallen", "spirit"]


func _layout() -> void:
	var screen := get_viewport().get_visible_rect().size
	var factor := minf(1., (screen.x - 22.) / 510.)
	panel.scale = Vector2.ONE * factor
	var height := 160 if departed() else 38
	var y := 14. if stage == "spirit" else screen.y * .5 - height * factor * .5
	if stage in ["weak", "protected"]:
		y = screen.y - 165. * factor
	_place(panel, (screen.x - 510. * factor) * .5, y, 510, height)
	_place(title, 8, 0 if stage == "weak" else 10, 494, 38)
	_place(detail, 16, 45, 478, 46)
	_place(primary, 16, 98, 234, 46)
	_place(revive, 260, 98, 234, 46)


func refresh(data: Dictionary) -> void:
	var game = get_parent()
	var prior := departed()
	var info: Dictionary = data.get("recovery", {})
	stage = info.get("stage", "")
	if data.get("returning_grace", 0.) > 0.:
		stage = "protected"
	if stage != "spirit" and cairn:
		cairn.queue_free()
		cairn = null
	if prior != departed():
		if departed():
			previous_hud = game.hud.visible
			previous_sky = game.sky.visible
			game.bag.hide()
			game.spoils.dismiss()
			if game.atlas.expanded:
				game.atlas.toggle()
		game.hud.visible = not departed() and previous_hud
		game.sky.visible = not departed() and previous_sky
	visible = not stage.is_empty()
	if not visible:
		return
	_layout()
	shade.visible = departed()
	primary.visible = departed()
	revive.visible = departed()
	detail.visible = departed()
	panel.mouse_filter = Control.MOUSE_FILTER_STOP if departed() else Control.MOUSE_FILTER_IGNORE
	if stage == "protected":
		title.text = "Protected   ·   Move to safety   ·   %ds" % ceili(data.returning_grace)
		return
	if stage == "weak":
		title.text = "Graveyard weakness   ·   −20%% damage   ·   %ds" % ceili(info.remaining)
		return
	if stage == "fallen":
		shade.color = Color("07112388")
		title.text = "Your company has fallen"
		detail.text = "Return to your body without penalty.\nGraveyard revival costs 20% damage for 60 seconds."
		action = "release"
		primary.text = "Release spirit"
	else:
		shade.color = Color("427e9c42")
		var hero: Dictionary = data.party[int(data.leader)]
		destination = Vector2(info.x - hero.x, info.z - hero.z)
		if not cairn:
			cairn = Cairn.new()
			game.add_child(cairn)
			cairn.mark(info, game.region)
		cairn.follow(hero, game.actors[hero.id], info, game.region.footing, destination.length())
		title.text = "Spirit walk   ·   %d m to your body" % ceili(destination.length())
		if info.can_reclaim:
			detail.text = "Your company can rise here without penalty.\nGraveyard revival costs 20% damage for 60 seconds."
		else:
			detail.text = "Follow the arrow or choose Walk to body.\nGraveyard revival costs 20% damage for 60 seconds."
		action = "reclaim" if info.can_reclaim else "walk"
		primary.text = "Reclaim body" if info.can_reclaim else "Walk to body"
		shade.queue_redraw()


func _process(_delta: float) -> void:
	if stage == "spirit":
		shade.queue_redraw()


func _bearing() -> void:
	if stage != "spirit" or action == "reclaim":
		return
	var axis := destination.normalized().rotated(get_parent().atlas.bearing)
	var side := axis.orthogonal() * 11.
	var at := shade.size * .5 + axis * minf(104., shade.size.y * .14)
	var points := PackedVector2Array([at + axis * 18., at + side - axis * 9., at - axis * 4., at - side - axis * 9.])
	shade.draw_colored_polygon(points, Color("b9fff6"))
	points.append(points[0])
	shade.draw_polyline(points, Color("103f50"), 2., true)
