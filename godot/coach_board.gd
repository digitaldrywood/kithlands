extends RefCounted
## Map submenu. Commands and quoted prices are tied to the last drawn row.
const PanelStyle := preload("res://atlas_panel.gd")
var opened := false
var chosen := ""
var buttons := {}
var route := ""


func reset() -> void:
	opened = false
	chosen = ""
	route = ""
	buttons.clear()


func click(a, point: Vector2) -> void:
	for box: Rect2 in buttons:
		if not box.has_point(point):
			continue
		var key: String = buttons[box]
		if key == "close":
			reset()
		elif key == "back":
			chosen = ""
			route = ""
		elif key == "confirm":
			if chosen and route:
				a.options.ordered.emit("coach:" + chosen)
				a.toggle()
		elif key:
			chosen = key
			for row in a.frame.get("coaches", []):
				if key.get_slice(":", 0) == row.region:
					route = row.name
		a.queue_redraw()
		return
	reset()
	a.queue_redraw()


func _button(a, rect: Rect2, key: String, caption: String, paid := false) -> void:
	buttons[rect] = key
	var tint: Color = a.AQUA if paid else a.GOLD
	if not key:
		tint = Color("8a9290")
	var hover: bool = key != "" and rect.has_point(a.mouse)
	a.draw_rect(rect, Color("385359" if hover else "1c343c"))
	a.draw_rect(rect, tint, false, 1.5)
	PanelStyle._label(a, rect.get_center(), caption, 18, rect.size.x - 8, tint)


func draw(a) -> void:
	if not a.frame.get("coaches"):
		reset()
		return
	buttons.clear()
	a.draw_rect(Rect2(Vector2.ZERO, a.size), Color("020a10c2"))
	var width := minf(566, a.window.size.x - 24)
	var box := Rect2((a.size - Vector2(width, 510)) * .5, Vector2(width, 510))
	a.draw_rect(box, Color("0d1923"))
	a.draw_rect(box, a.GOLD, false, 1.5)
	var mid := box.get_center()
	var x := box.position.x + 22
	var top := box.position.y
	var balance: int = a.frame.gold
	PanelStyle._label(a, Vector2(mid.x, top + 36), "Far Roads coaches", 26, width, a.GOLD)
	var summary := "%d gold    ·    Fares cover the whole company" % balance
	PanelStyle._label(a, Vector2(mid.x, top + 72), summary, 16, width - 24, a.IVORY)
	if chosen:
		_review(a, box)
		return
	var y := top + 98
	for row in a.frame.coaches:
		var id: String = row.region
		PanelStyle.destination(a, Vector2(x + 92, y + 26), row.name, 184, a.IVORY, a._district_at(row.landing_z))
		var span := width - 244
		if row.get("paid"):
			var key := id + ":ride"
			_button(a, Rect2(x + 200, y, span, 52), key, "Ride with pass", true)
		else:
			var step := (span + 10.) / 2.
			for i in 2:
				var fare := int(row.pass if i else row.fare)
				var key := "%s:%s:%d" % [id, "pass" if i else "fare", fare]
				_button(
					a,
					Rect2(x + 200 + step * i, y, step - 10, 52),
					key if balance >= fare else "",
					("Pass" if i else "Ride") + "  %dg" % fare,
					i == 1
				)
		y += 62
	var tip := "New routes open when you finish a district’s story."
	for row in a.frame.coaches:
		if row.get("discount", 0) > 0:
			tip = "Single rides include your %d gold discount." % row.discount
			break
	PanelStyle._label(a, Vector2(mid.x, top + 420), tip, 16, width - 32, a.AQUA)
	_button(a, Rect2(x, top + 446, width - 44, 46), "close", "Back to map")


func _review(a, box: Rect2) -> void:
	var cost := int(chosen.get_slice(":", 2))
	var pass_offer := chosen.contains(":pass:")
	var text := "Permanent route pass including this trip" if pass_offer else "Single trip"
	if chosen.ends_with(":ride"):
		text = "Covered by your permanent pass"
	var at := box.get_center() - Vector2(0, 106)
	PanelStyle._label(a, at, route, 26, box.size.x - 28, a.IVORY)
	for row in a.frame.coaches:
		if row.region != chosen.get_slice(":", 0):
			continue
		var span := PanelStyle.district_range(a, a._district_at(row.landing_z))
		if span.y:
			var hero := int(a.frame.get("level", 1))
			var tint := preload("res://field_journal.gd").level_color(clampi(hero, span.x, span.y), hero)
			var levels := "Patrols %s    ·    You Lv %d" % [PanelStyle._range_text(span), hero]
			PanelStyle._label(a, at + Vector2(0, 40), levels, 18, box.size.x - 28, tint)
		break
	PanelStyle._label(a, at + Vector2(0, 88), text, 18, box.size.x - 28, a.AQUA)
	var remaining := "%d gold now    ·    %d left" % [cost, int(a.frame.gold) - cost]
	PanelStyle._label(a, at + Vector2(0, 134), remaining, 18, box.size.x - 28, a.GOLD)
	var confirm := "Buy pass and travel" if pass_offer else "Travel now"
	var rect := Rect2(box.position + Vector2(22, 356), Vector2(box.size.x - 44, 55))
	_button(a, rect, "confirm" if a.frame.gold >= cost else "", confirm, true)
	rect.position.y += 73
	_button(a, rect, "back", "Choose another route")
