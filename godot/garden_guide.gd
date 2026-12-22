extends Control

# The field server supplies a single-use command for every board state.
# Drawing never predicts the next tile pattern or awards loot.
var text := Label.new()
var meter := Label.new()
var gates: Array[Button] = []
var prefix := ""
var tension := 0
var plate_wet: StyleBoxFlat
var plate_dry: StyleBoxFlat
var plate_hover: StyleBoxFlat
var rich: StyleBoxFlat
var locked: StyleBoxFlat
var active: StyleBoxFlat
var trace := PackedVector2Array()


func setup(bag) -> void:
	set_anchors_and_offsets_preset(Control.PRESET_FULL_RECT)
	offset_left = 22
	offset_top = 112
	offset_right = -22
	offset_bottom = -82
	mouse_filter = Control.MOUSE_FILTER_IGNORE
	plate_wet = bag._plate(Color("125572"), Color("6ddceb"), 6)
	plate_dry = bag._plate(Color("492f23"), Color("ac8055"), 6)
	plate_hover = bag._plate(Color("504a31"), Color("ffd584"), 6)
	rich = bag._plate(Color("594125"), Color("ffca73"), 8)
	active = bag._plate(Color("13545c"), Color("7ae6d9"), 8)
	locked = bag._plate(Color("202932"), Color("495766"), 8)
	for k in 9:
		var gate := preload("res://field_hint_button.gd").new()
		add_child(gate)
		bag._button(gate, "", _tap.bind(k, bag))
		gate.add_theme_font_size_override("font_size", 18)
		gate.add_theme_stylebox_override("hover", plate_hover)
		gates.append(gate)
	add_child(text)
	add_child(meter)
	bag._label(text, 18, Color("eee5d0"))
	bag._label(meter, 20, Color("ffcf89"))
	text.autowrap_mode = TextServer.AUTOWRAP_WORD_SMART
	text.text_overrun_behavior = TextServer.OVERRUN_NO_TRIMMING
	hide()


func _tap(index: int, bag) -> void:
	if prefix:
		bag.ordered.emit(prefix + str(index))


func describe(bag, e: Dictionary, lines: PackedStringArray) -> void:
	if bag.category >= 3:
		_display(bag, e)
		return
	if bag.category == 2:
		lines.append(e.description)
		bag._action(e.command, e.caption, e.enabled)
	elif bag.category == 0:
		var plot: String = bag.state.get("plot", "")
		var guide := PackedStringArray()
		guide.append("Growth    %d s     ·     Yield    %d" % [e.duration, e.yield])
		if plot:
			guide.append("Plot    " + str(bag.site_names.get(plot, plot.capitalize())))
			bag._action("seed:" + e.id, "Plant", e.can_plant)
		else:
			guide.append(bag.state.get("bed_hint", "Stand near an open plot to sow seeds."))
			var landmark: String = bag.state.get("bed_landmark", "")
			if landmark:
				guide.append("Walk to the soil, then choose Plant.")
				bag._action("locate:" + landmark, "Map landmark")
		if e.get("source"):
			guide.append(e.source)
		lines.append("\n".join(guide))
		if e.get("pair"):
			lines.append(e.pair.hint)
			if e.pair.get("command"):
				bag._alternate(e.pair.command, "Pair cutting")
		elif not e.get("source"):
			lines.append(e.description)
	else:
		var percent := clampf(1.0 - float(e.remaining) / maxf(0.01, e.duration), 0, 1)
		lines.append("Growth    %d%%\n%s" % [floori(100 * percent), e.get("forecast", "")])
		var watered: bool = e.get("watered", false)
		var fed: bool = e.get("fed", false)
		lines.append(
			(
				"Ready to gather."
				if e.ripe
				else ("Growing" if fed else "Watered" if watered else "Water for faster growth.")
			)
		)
		if e.get("hint"):
			lines.append(e.hint)
		if e.get("treatment"):
			lines.append(e.treatment)
		if e.get("can_feed"):
			bag._alternate("compost:" + e.plot, "Add compost")
		if e.get("landmark"):
			bag._action("locate:" + e.landmark, "Map landmark")
		elif e.get("tend"):
			bag._action(e.tend, "Harvest" if e.ripe else "Water crop")


func _cut(gate: Button, cut: Dictionary) -> void:
	var chosen := bool(cut.get("chosen", false))
	var ready := bool(cut.get("ready", false))
	var style := active if chosen else rich if ready else locked
	gate.add_theme_stylebox_override("normal", style)
	gate.add_theme_stylebox_override("disabled", style)
	gate.disabled = not prefix or not ready
	gate.text = ("[+%d]\n−%d" if chosen else "+%d\n−%d") % [cut.grade, cut.cost]
	gate.accessibility_description = "Grade +%d, strain %d" % [cut.grade, cut.cost]
	gate.tooltip_text = gate.accessibility_description
	gate.refresh_hint()
	if chosen:
		trace.append(gate.position + gate.size * .5)


func _display(bag, e: Dictionary) -> void:
	trace.clear()
	prefix = e.get("command", "")
	tension = int(e.get("tension", 0))
	var grid: bool = e.get("board", false)
	var gap := minf(80.0, minf(size.y / 3.0, size.x * 0.53 / 3.0))
	for i in gates.size():
		var gate := gates[i]
		gate.visible = grid
		if not grid:
			continue
		var wet := bool(int(e.get("wet", 0)) & (1 << i))
		gate.position = Vector2(i % 3, floori(i / 3.0)) * gap
		gate.size = Vector2.ONE * (gap - 5)
		if e.has("cuts"):
			_cut(gate, e.cuts[i])
			continue
		gate.text = "Wet" if wet else "Dry"
		gate.disabled = not prefix
		gate.add_theme_stylebox_override("normal", plate_wet if wet else plate_dry)
		gate.add_theme_stylebox_override("disabled", plate_wet if wet else plate_dry)
		gate.accessibility_description = "Open or close this gate and adjacent gates."
		gate.tooltip_text = ""
		gate.refresh_hint()
	text.position = Vector2(gap * 3 + 12 if grid else 0, 138 if tension else 0)
	text.size = size - text.position
	text.text = e.detail
	meter.visible = tension > 0
	if tension:
		meter.size = Vector2(size.x, 39)
		meter.text = "Tension   %d / 8     ·     Current   %+d" % [tension, int(e.get("pull", 0))]
	if e.get("first"):
		bag._action(prefix + "a", e.first, not prefix.is_empty())
	if e.get("second"):
		bag._alternate(prefix + "b", e.second)
		bag.secondary.disabled = prefix.is_empty()
	queue_redraw()


func _draw() -> void:
	if not trace.is_empty():
		var ordered := Array(trace)
		ordered.sort_custom(func(a, b): return a.x < b.x)
		for i in range(1, ordered.size()):
			draw_line(ordered[i - 1], ordered[i], Color("78edd2"), 5, true)
	if not tension:
		return
	var width := size.x / 9.0
	var font := get_theme_default_font()
	for i in 9:
		var fill := Color("29635d") if i >= 3 and i <= 5 else Color("394757")
		if i == 0 or i == 8:
			fill = Color("773e37")
		var r := Rect2(i * width, 54, width - 4, 52)
		draw_rect(r, fill)
		if i == tension:
			draw_rect(r, Color("ffda86"), false, 3.0)
			var p := r.get_center() + Vector2(0, 30)
			draw_colored_polygon(
				PackedVector2Array([p, p + Vector2(-7, 9), p + Vector2(7, 9)]), Color("ffda86")
			)
		draw_string(
			font,
			r.position + Vector2(0, 34),
			str(i),
			HORIZONTAL_ALIGNMENT_CENTER,
			r.size.x,
			21,
			Color("fff2ce")
		)
