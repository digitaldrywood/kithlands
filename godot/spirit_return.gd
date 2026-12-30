extends "res://satchel_theme.gd"

signal ordered(action: String)
const Cairn := preload("res://return_cairn.gd")
var cairn: Cairn
var shade := ColorRect.new()
var panel := Panel.new()
var title := Label.new()
var detail := Label.new()
var recap := Control.new()
var hits: Array = []
var recap_height := 0
var primary := Button.new()
var revive := Button.new()
var chart := Button.new()
var joystick := Control.new()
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
	add_child(joystick)
	joystick.hide()
	joystick.size = Vector2.ONE * 144
	var hud = get_parent().hud
	joystick.gui_input.connect(hud._move_stick)
	joystick.draw.connect(func(): hud.draw_stick(joystick, joystick.size * .5))
	joystick.visibility_changed.connect(hud._release_stick)
	add_child(panel)
	panel.add_theme_stylebox_override("panel", _plate(Color("091724f5"), Color("b2d7ce"), 12))
	for line in [title, detail]:
		panel.add_child(line)
		line.horizontal_alignment = HORIZONTAL_ALIGNMENT_CENTER
		line.vertical_alignment = VERTICAL_ALIGNMENT_CENTER
	panel.add_child(recap)
	recap.mouse_filter = Control.MOUSE_FILTER_IGNORE
	_label(title, 22, GOLD)
	_label(detail, 16, PAPER)
	detail.text_overrun_behavior = TextServer.OVERRUN_NO_TRIMMING
	detail.autowrap_mode = TextServer.AUTOWRAP_WORD_SMART
	for button in [primary, revive, chart]:
		panel.add_child(button)
		button.focus_mode = Control.FOCUS_ALL
	_button(primary, "", advance)
	_button(chart, "Map  M", func(): get_parent().atlas.toggle())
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


func _entry(parent: Control, text: String, x: int, y: int, width: int, pt: int, color: Color, right := false) -> void:
	var line := Label.new()
	parent.add_child(line)
	_label(line, pt, color)
	line.text = text
	line.horizontal_alignment = HORIZONTAL_ALIGNMENT_RIGHT if right else HORIZONTAL_ALIGNMENT_LEFT
	_place(line, x, y, width, 22)


func _impact(hit: Dictionary) -> String:
	var depth := float(hit.impact.inside)
	var distance := "At edge" if depth < .05 else "%.1f m inside" % depth
	return distance + ("  ·  Guarded" if hit.impact.guarded else "  ·  Unguarded")


func _show_hits(recent: Array) -> void:
	if recent == hits:
		return
	hits = recent
	for child in recap.get_children():
		child.free()
	recap_height = 0
	var i := 0
	var blast := false
	var shared_blast := false
	while i < hits.size():
		var hit: Dictionary = hits[i]
		var end := i + 1
		while end < hits.size() and hits[end].get("same_cast", false):
			end += 1
		var final := end == hits.size()
		var row := Panel.new()
		recap.add_child(row)
		var fill := Color("452329") if final else Color("152736")
		row.add_theme_stylebox_override("panel", _plate(fill, fill, 6))
		var count := end - i
		var height := 52 if count == 1 else 56 + 24 * count
		if hit.has("impact"):
			blast = true
			shared_blast = shared_blast or count > 1
			if count == 1:
				height += 24
				_entry(row, _impact(hit), 12, 49, 454, 15, Color("a1e3db"))
		var remaining := int(hit.get("enemy_hp", 0))
		var maximum := int(hit.get("enemy_max_hp", 0))
		if final and remaining > 0 and remaining <= maximum:
			var ratio := float(remaining) / maximum
			var bar := Rect2(12, height + 7, 212, 8)
			row.draw.connect(func():
				row.draw_rect(bar, Color("160e16"))
				row.draw_rect(Rect2(bar.position, Vector2(maxf(1., bar.size.x * ratio), bar.size.y)), Color("ec9061"))
			)
			var percent := preload("res://field_reticle.gd").health_percent(remaining, maximum)
			_entry(row, "Enemy HP   %d / %d   (%d%%)" % [remaining, maximum, percent], 230, height, 236, 15, GOLD, true)
			height += 28
		_place(row, 0, recap_height, 478, height)
		var ago := float(hit.get("ago", 0.))
		var timing := "%.1fs before" % ago if ago >= .05 else "At defeat"
		if final:
			timing = "Final hit" if count == 1 else "Final cast"
		_entry(row, hit.enemy, 12, 4, 280, 16, PAPER)
		_entry(row, hit.get("cast", "Basic attack"), 12, 26, 180, 15, GOLD)
		_entry(row, timing, 194, 26, 105, 14, Color("c1cbd2"))
		if count == 1:
			_entry(row, hit.hero, 296, 4, 170, 16, PAPER, true)
			_entry(row, "−%d HP" % hit.damage, 299, 26, 167, 16, Color("ffa697"), true)
		else:
			_entry(row, "%d heroes hit" % count, 296, 4, 170, 16, PAPER, true)
			for j in range(i, end):
				var y := 52 + 24 * (j - i)
				if hits[j].has("impact"):
					_entry(row, hits[j].hero, 12, y, 152, 16, PAPER)
					_entry(row, _impact(hits[j]), 166, y, 205, 14, Color("a1e3db"))
				else:
					_entry(row, hits[j].hero, 12, y, 280, 16, PAPER)
				_entry(row, "−%d HP" % hits[j].damage, 371, y, 95, 16, Color("ffa697"), true)
		recap_height += height + 4
		i = end
	if blast:
		var tip := Panel.new()
		recap.add_child(tip)
		tip.add_theme_stylebox_override("panel", StyleBoxEmpty.new())
		_place(tip, 0, recap_height, 478, 32)
		var advice := "Spread out so one blast can’t hit the whole party." if shared_blast else "Move past the ring’s edge before the cast ends."
		_entry(tip, advice, 12, 4, 454, 16, GOLD)
		recap_height += 32


func _layout() -> void:
	var screen := get_viewport().get_visible_rect().size
	var extra := recap_height
	var touch: bool = get_parent().hud.touch or screen.y > screen.x
	var button_height := 60 if touch else 46
	var height := 114 + button_height + extra if departed() else 38
	var limit := 1.
	if touch:
		limit = maxf(1., 1. / get_viewport().get_final_transform().get_scale().x)
	var factor := minf(limit, minf((screen.x - 22.) / 510., (screen.y - 28.) / height))
	if not is_equal_approx(panel.scale.x, factor):
		panel.scale = Vector2.ONE * factor
		for row in recap.get_children():
			for line in row.get_children():
				line.oversampling_with_scale = Control.OVERSAMPLING_WITH_SCALE_DISABLED
				line.oversampling_with_scale = Control.OVERSAMPLING_WITH_SCALE_ENABLED
	var y := 14. if stage == "spirit" else screen.y * .5 - height * factor * .5
	if stage in ["weak", "protected"]:
		y = screen.y - 165. * factor
	_place(panel, (screen.x - 510. * factor) * .5, y, 510, height)
	_place(title, 8, 10 if departed() else 0, 494, 38)
	_place(recap, 16, 48, 478, extra)
	_place(detail, 16, 45 + extra, 478, 46)
	chart.visible = stage == "spirit"
	chart.text = "Map" if touch else "Map  M"
	joystick.visible = chart.visible and get_parent().hud.touch and get_parent()._field_open()
	joystick.scale = Vector2.ONE * factor
	var bottom := screen.y - 102. * factor
	var saves: Button = get_parent().shelf.trigger
	if saves.visible:
		bottom = minf(bottom, saves.position.y - 16. * factor)
	joystick.position = Vector2(34. * factor, bottom - joystick.size.y * factor)
	_place(chart, 16, 98 + extra, 82, button_height)
	_place(primary, 108 if chart.visible else 16, 98 + extra, 142 if chart.visible else 234, button_height)
	_place(revive, 260, 98 + extra, 234, button_height)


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
		if game.atlas.expanded:
			game.atlas.toggle()
		if departed():
			previous_hud = game.hud.visible
			previous_sky = game.sky.visible
			game.bag.hide()
			game.spoils.dismiss()
		game.hud.visible = not departed() and previous_hud
		game.sky.visible = not departed() and previous_sky
	if stage == "spirit":
		game.sky.visible = game.atlas.expanded
	visible = not stage.is_empty() and not game.atlas.expanded
	_show_hits(info.get("hits", []) if stage == "fallen" else [])
	if not visible:
		return
	_layout()
	shade.visible = departed() or (stage == "protected" and data.has("escape"))
	primary.visible = departed()
	revive.visible = departed()
	detail.visible = departed()
	panel.mouse_filter = Control.MOUSE_FILTER_STOP if departed() else Control.MOUSE_FILTER_IGNORE
	if stage == "protected":
		var prompt := "Protected"
		if data.has("escape"):
			var leader: Dictionary = data.party[int(data.leader)]
			destination = Vector2(data.escape.x - leader.x, data.escape.z - leader.z)
			shade.color = Color.TRANSPARENT
			shade.queue_redraw()
			prompt = "Retreat along the arrow"
		title.text = "%s   ·   %ds" % [prompt, ceili(data.returning_grace)]
		return
	if stage == "weak":
		title.text = "Graveyard weakness   ·   −20%% damage   ·   %ds" % ceili(info.remaining)
		return
	var touch: bool = game.hud.touch
	var cost := "\nGraveyard revival costs 20% damage for 60 seconds."
	if stage == "fallen":
		shade.color = Color("07112388")
		title.text = "Defeat   ·   Contract stage kept" if data.get("contract_id") else "Your company has fallen"
		detail.text = ("Return to your body without penalty." if touch else "Press F to release. Return to your body without penalty.") + cost
		action = "release"
		primary.text = "Release spirit"
	else:
		shade.color = Color("427e9c42")
		var hero: Dictionary = data.party[int(data.leader)]
		var body_distance := Vector2(info.x - hero.x, info.z - hero.z).length()
		var waypoint: Dictionary = info.get("next", info)
		destination = Vector2(waypoint.x - hero.x, waypoint.z - hero.z)
		if not cairn:
			cairn = Cairn.new()
			game.add_child(cairn)
			cairn.mark(info, game.region)
		cairn.follow(hero, game.actors[hero.id], info, game.region.footing, body_distance)
		title.text = "Spirit walk   ·   %d m to your body" % ceili(info.get("distance", body_distance))
		if info.can_reclaim:
			detail.text = ("Your company can rise here without penalty." if touch else "Press F to reclaim your body without penalty.") + cost
		elif not data.path.is_empty():
			detail.text = ("Walking. Drag the stick to steer." if touch else "Walking. Use the movement keys to steer.") + cost
		elif touch:
			detail.text = "Follow the arrow or tap Walk to body." + cost
		else:
			detail.text = "Follow the arrow or press F to walk to your body." + cost
		action = "reclaim" if info.can_reclaim else "walk"
		primary.text = "Reclaim body" if info.can_reclaim else "Walk to body"
		shade.queue_redraw()


func _process(_delta: float) -> void:
	if joystick.is_visible_in_tree():
		joystick.queue_redraw()
	if shade.visible and stage in ["spirit", "protected"]:
		shade.queue_redraw()


func _bearing() -> void:
	if stage != "protected" and (stage != "spirit" or action == "reclaim"):
		return
	var axis := destination.normalized().rotated(get_parent().atlas.bearing)
	var scale_factor := panel.scale.x
	var side := axis.orthogonal() * 11.
	var offset := minf(104. * scale_factor, minf(shade.size.x * .22, shade.size.y * .14))
	shade.draw_set_transform(shade.size * .5 + axis * offset, 0., Vector2.ONE * scale_factor)
	var tint := Color("ffce64") if stage == "protected" else Color("b9fff6")
	shade.draw_circle(Vector2.ZERO, 24., Color("081523ed"), true, -1., true)
	shade.draw_circle(Vector2.ZERO, 23., tint, false, 1.5, true)
	var points := PackedVector2Array([axis * 18., side - axis * 9., -axis * 4., -side - axis * 9.])
	shade.draw_colored_polygon(points, tint)
	points.append(points[0])
	shade.draw_polyline(points, Color("103f50"), 2., true)
