extends SceneTree

const Frame := preload("res://party_frame.gd")
const Orders := preload("res://party_orders.gd")


class SoloGame extends Node:
	var state := {}
	var link := preload("res://field_link.gd").new()
	var hud := {"touch": true, "touch_width": 390.}
	var shelf:
		get:
			return self

	func _button(control: Button, title: String, parent: Node) -> void:
		control.text = title
		parent.add_child(control)


class HealthDisplay:
	const LIGHT := Color.WHITE
	var font := ThemeDB.fallback_font
	var touch := false
	var age := 0.
	var labels := {}
	var bands := {}
	var edges: Array[Vector2] = []
	var canvas:
		get:
			return self

	func _bar(rect: Rect2, _amount: float, _limit: float, fill: Color) -> void:
		bands[fill] = rect

	func draw_rect(rect: Rect2, color: Color, _filled := true, _width := -1.) -> void:
		bands[color] = rect

	func draw_line(start: Vector2, finish: Vector2, _color: Color, _width: float) -> void:
		edges.append(start)
		edges.append(finish)

	func _text(rect: Rect2, text: String, pt: int, _color: Color) -> void:
		assert(font.get_string_size(text, HORIZONTAL_ALIGNMENT_LEFT, -1, pt).x + 8. <= rect.size.x)
		for other in labels.values():
			assert(not rect.intersects(other))
		labels[text] = rect


func _check_profile_shortcuts() -> void:
	var host := SoloGame.new()
	var orders := Orders.new()
	orders.game = host
	host.state = {"leader": 0, "party": [{"hero_id": "alden"}, {"hero_id": "mira"}]}
	host.hud.touch = false
	host.hud.incoming_hero = ""
	host.link.intent = {}
	var event := InputEventKey.new()
	event.pressed = true
	event.shift_pressed = true
	var modes := {KEY_B: "boss", KEY_N: "normal", KEY_T: "auto"}
	for panel in [false, true]:
		orders.trigger.visible = not panel
		orders.curtain.visible = panel
		for key in modes:
			event.keycode = key
			assert(orders.handle_key(event))
			assert(orders.curtain.visible == panel)
			assert(host.link.intent.get("order") == {"hero": "alden", "mode": "party_profiles", "switch": modes[key]})
			host.link.intent.clear()
	orders.profiles.hero = "mira"
	orders.profiles.draft = {"heal": 67}
	for key in modes:
		event.keycode = key
		assert(orders.handle_key(event))
		assert(orders.profiles.hero == "mira" and orders.curtain.visible and host.link.intent.is_empty())
		assert(orders.profiles.draft == {"heal": 67})
	orders.profiles.hero = ""
	host.hud.incoming_hero = "mira"
	event.keycode = KEY_B
	assert(orders.handle_key(event) and host.link.intent.order.hero == "mira")
	event.keycode = KEY_T
	event.shift_pressed = false
	assert(orders.handle_key(event) and not orders.curtain.visible)
	for item in [orders.page, orders.trigger, orders.hint, orders.curtain, orders, host.link, host]:
		item.free()


func _check_solo_orders() -> void:
	var host := SoloGame.new()
	var orders := Orders.new()
	orders.game = host
	orders.column_width = 570.
	orders.tall = true
	root.add_child(orders.page)
	var member := {"name": "Rowan", "hero_id": "alden", "hp": 6, "tactic": {"normal": {}, "boss": {}}}
	for state in [{"visiting": true}, {"contract_id": "test"}, {"story": {"id": "alden"}}, {"can_swap": true}, {"combat": true}]:
		host.state = state.merged({"combat": false})
		orders._solo_portrait(member)
		var buttons := 0
		var occupied := []
		for item in orders.page.get_children():
			var bounds: Rect2 = item.get_rect()
			assert(Rect2(0, 172, 570, 764).encloses(bounds))
			for previous in occupied:
				assert(not bounds.intersects(previous))
			occupied.append(bounds)
			if item is Label:
				assert(item.get_line_count() == item.get_visible_line_count())
			else:
				assert(bounds.size.y * 360. / 610. >= 44.)
				buttons += 1
			item.free()
		assert(buttons == (4 if host.state.combat else 6))
	orders.page.size = Vector2(570, 936)
	var plan := {"mana": 25, "threat": 85, "heal": 70, "base": 0, "target": "protect", "damage": true, "avoid": true, "evade": true, "cooldowns": "burst", "moves": ["interrupt", "guard", "slash"]}
	member.tactic = {"normal": plan, "boss": plan, "options": plan.moves, "switch": "auto"}
	member.max_hp = 92
	host.state = {"party": [member, member, member], "skills": []}
	for role in ["Healer", "Tank", "DPS"]:
		member.role = role
		member.dispels = "Poison, Disease" if role == "Healer" else ""
		for skills in [false, true]:
			orders.profiles.edit(orders, "alden", "boss")
			orders.profiles._tab(skills)
			var occupied: Array[Rect2] = []
			for item in orders.page.get_children():
				var bounds: Rect2 = item.get_rect()
				assert(Rect2(Vector2.ZERO, orders.page.size).encloses(bounds), item.text)
				for previous in occupied:
					assert(not previous.intersects(bounds), item.text)
				occupied.append(bounds)
				if item is Label:
					assert(item.get_visible_line_count() == item.get_line_count(), item.text)
				else:
					assert(minf(bounds.size.x, bounds.size.y) * 360. / 610. >= 44., item.text)
	orders.profiles.edit(orders, "alden", "normal")
	assert(not orders.profiles.draft.rebuff)
	var toggles := orders.page.get_children().filter(func(node): return node is Button and node.text.begins_with("Rebuff"))
	assert(toggles.size() == 1)
	assert(toggles[0].accessibility_description.contains("leader"))
	toggles[0].pressed.emit()
	assert(orders.profiles.draft.rebuff and not plan.has("rebuff"))
	orders.profiles._copy(plan)
	assert(not orders.profiles.draft.rebuff)
	orders.profiles._copy(plan)
	assert(orders.profiles.draft.rebuff)
	orders.profiles.edit(orders, "alden", "boss")
	assert(not orders.profiles.draft.rebuff)
	assert(not orders.page.get_children().any(func(node): return node is Button and node.text.begins_with("Dispel")))
	member.role = "Healer"
	member.dispels = "Poison, Disease"
	orders.profiles.edit(orders, "alden", "normal")
	assert(not orders.profiles.draft.dispel)
	var dispels := orders.page.get_children().filter(func(node): return node is Button and node.text.begins_with("Dispel"))
	assert(dispels.size() == 1 and dispels[0].tooltip_text.contains(member.dispels))
	dispels[0].pressed.emit()
	assert(orders.profiles.draft.dispel and not plan.has("dispel"))
	orders.profiles.edit(orders, "alden", "boss")
	assert(not orders.profiles.draft.dispel)
	for item in [orders.page, orders.trigger, orders.hint, orders.curtain, orders, host.link, host]:
		item.free()


func _check_shift_walk() -> void:
	var walk := preload("res://expedition.gd").ShiftWalk.new()
	walk.press(false, 100)
	assert(walk.active(true, 100))
	assert(not walk.active(false, 101))
	walk.press(true, 200)
	assert(not walk.active(true, 210))
	walk.shortcut()
	assert(not walk.active(true, 500))
	assert(not walk.active(false, 510))
	walk.press(true, 600)
	assert(walk.active(true, 600 + walk.CHORD_MS))
	walk.shortcut()
	assert(walk.active(true, 800))
	assert(not walk.active(false, 810))
	walk.press(true, 900)
	walk.shortcut()
	walk.reset()
	assert(not walk.active(false, 990))
	walk.press(false, 1000)
	assert(walk.active(true, 1000))


func _initialize() -> void:
	_check_shift_walk()
	_check_profile_shortcuts()
	_check_solo_orders()
	var plan := {"switch": "auto", "active": "normal", "threat": 74, "label": "Guard"}
	var member := {"name": "Tank", "role": "Tank", "tactic": plan, "hp": 6}
	member.id = "0"
	var basic := {"tactic": {"switch": "preset", "mode": 0, "label": "Manual"}, "hp": 6}
	basic.name = "Rook"
	var companion := {"hp": 15, "role": "DPS", "tactic": {"mode": 1, "active": "preset", "normal": {"evade": false}, "boss": {"evade": true}}}
	var plans := {"DPS": [{"evade": false}, {"evade": true}]}
	assert(Orders.Profiles.dodge_status(companion, plans) == "Dodge on")
	companion.post = Vector2.ZERO
	assert(Orders.Profiles.dodge_status(companion, plans) == "Dodge paused")
	companion.tactic.active = "normal"
	assert(Orders.Profiles.dodge_status(companion, plans) == "Dodge off")
	companion.erase("post")
	companion.tactic.active = "boss"
	assert(Orders.Profiles.dodge_status(companion, plans) == "Dodge on")
	companion.hp = 0
	assert(Orders.Profiles.dodge_status(companion, plans).is_empty())
	assert(Orders.order_status(basic, false) == "Basic attacks")
	assert(Orders.order_status(member, false) == "Auto · Normal")
	assert(Orders.order_status(member, true) == "Leader")
	assert(Frame.resumed_orders(basic) == "Rook  ·  Basic attacks only")
	assert(Frame.resumed_orders(member) == "Tank  ·  Auto · Normal")
	assert(Frame.resumed_orders(member.merged({"hp": 0}, true)).is_empty())
	assert(Frame.summary(basic, false, 3).contains("Auto basics · Manual skills"))
	var fight := {"party": [member, {}], "leader": 0, "enemies": [
		{"victim": "0", "name": "Wolf", "hp": 9},
		{"victim": "1", "name": "Bat", "hp": 8},
		{"victim": "0", "name": "Slime", "hp": 5},
		{"victim": "0", "name": "Wolf", "hp": 0},
		{"hp": 8}
	]}
	var threats := Frame.attackers(fight)
	assert(threats == {"0": ["Wolf", "Slime"], "1": ["Bat"]})
	assert(Frame.notice(fight, 0).contains("Targeted by Wolf, Slime"))
	assert(Frame.hint(member, true, 0, false, 2, threats["0"]).contains("Targeted by Wolf, Slime"))
	fight.enemies.append({"name": "Queen", "cast": "Peal", "impact_slots": 3, "remaining": 1.2, "hp": 4})
	fight.enemies.append({"name": "Wisp", "cast": "Burn", "impact_slots": 2, "remaining": .4, "hp": 8})
	threats = Frame.attackers(fight)
	assert(threats["0"] == ["Queen · Peal", "Wolf", "Slime"])
	assert(threats["1"] == ["Wisp · Burn", "Queen · Peal", "Bat"])
	var distant := {}
	fight.enemies = [{"victim": "0", "name": "Wolf", "hp": 9, "outside_reach": true}]
	assert(Frame.attackers(fight, distant).is_empty() and distant == {"0": ["Wolf"]})
	assert(Frame.notice(fight, 0).contains("Out of range   ·   Wolf"))
	fight.combat = false
	assert(Frame.attackers(fight, distant).is_empty() and distant.is_empty())
	fight.combat = true
	assert(Frame.attackers(fight, distant).is_empty() and distant == {"0": ["Wolf"]})
	var panel := Frame.new()
	assert(panel.configure_intercept(member.name, [], distant["0"]) == "Out of range   ·   Wolf")
	assert(panel.intercept.disabled and panel.intercept.mouse_default_cursor_shape == Control.CURSOR_ARROW)
	fight.enemies.append({"victim": "0", "name": "Bat", "hp": 8})
	assert(Frame.attackers(fight, distant) == {"0": ["Bat"]})
	assert(Frame.notice(fight, 0).contains("Targeted by Bat\nOut of range   ·   Wolf"))
	assert(panel.configure_intercept(member.name, ["Bat"], distant["0"]).begins_with("Target enemies attacking"))
	assert(not panel.intercept.disabled and panel.intercept.mouse_default_cursor_shape == Control.CURSOR_POINTING_HAND)
	panel.intercept.free()
	panel.mend.free()
	panel.free()
	fight.enemies[0].erase("outside_reach")
	assert(Frame.attackers(fight, distant) == {"0": ["Wolf", "Bat"]} and distant.is_empty())
	fight.enemies = null
	assert(Frame.attackers(fight).is_empty())
	assert(not Frame.hint(member, true, 0, false, 1).contains("handoff"))
	var tip := Frame.hint(member, true, 0, false, 3)
	assert(tip.contains("Auto · Normal") and tip.contains("Threat 74%"))
	plan.threats = [{"name": "Ink moth", "percent": 74}, {"name": "Iron Steward", "percent": 91}]
	for leading in [true, false]:
		var readings := Frame.summary(member, leading, 3)
		assert(readings.contains("Threat 74%   ·   Ink moth\nThreat 91%   ·   Iron Steward"))
		assert(readings.count("Threat ") == 2)
	plan.erase("threats")
	plan.active = "boss"
	assert(Frame.summary(member, true, 3).contains("Auto · Boss"))
	assert(Frame.resumed_orders(member) == "Tank  ·  Auto · Boss")
	assert(Orders.order_status(member, false) == "Auto · Boss")
	plan.switch = "boss"
	assert(Orders.order_status(member, false) == "Pinned · Boss")
	assert(Frame.resumed_orders(member) == "Tank  ·  Boss (pinned)")
	assert(Frame.summary(member, true, 3).contains("Boss (pinned)"))
	plan.switch = "preset"
	assert(Frame.summary(member, true, 3).contains("Guard"))
	assert(not Frame.summary(member, false, 3).contains("handoff"))
	assert(Frame.post_status(member).is_empty())
	member.x = 1.
	member.z = 0.
	member.post = {"x": 2., "z": 0.}
	assert(Frame.post_status(member) == "To post")
	assert(Frame.hint(member, false, 1, false, 3).contains("Moving to post"))
	member.x = 2.
	assert(Frame.post_status(member) == "Holding")
	assert(Frame.resumed_orders(member) == "Tank  ·  Holding · Dodge off")
	plan.detail = "Evade and heal"
	var posted := Frame.hint(member, false, 1, true, 3)
	assert(posted.contains("Follow to release") and posted.contains("Auto-dodge off"))
	assert(not posted.contains("Evade and heal"))
	assert(Frame.notice({"party": [{}, member], "leader": 0}, 1) == posted)
	plan.erase("detail")
	assert(Frame.notice({"party": [{}, member], "leader": 0}, 1).contains("Holding position"))
	assert(not Frame.summary(member, true, 3).contains("Holding position"))
	member.hp = 0
	assert(Frame.post_status(member).is_empty())
	member.hp = 6
	member.erase("post")
	var bar := Rect2(81., 41., 114., 15.)
	assert(Frame.aid_segment(bar, member) == Rect2())
	member.max_hp = 24
	assert(Frame.health_label(ThemeDB.fallback_font, 114., member) == "6 / 24")
	assert(Frame.health_label(ThemeDB.fallback_font, 18., member) == "6")
	assert(Frame.health_label(ThemeDB.fallback_font, 114., member, 20) == "6 / 24")
	assert(Frame.health_label(ThemeDB.fallback_font, 43., member, 20) == "6")
	member.impact_damage = 4
	member.impact = .75
	assert(Frame.impact_segment(bar, member, .2) == Rect2(90.5, 41., 19., 15.))
	assert(Frame.impact_segment(bar, member, .75) == Rect2())
	assert(Frame.hint(member, true, 0, false, 3).contains("If hit   ·   −4 HP"))
	member.impact_total = 7
	assert(Frame.hint(member, true, 0, false, 3).contains("−4 HP next   ·   −7 HP total"))
	member.chain_lethal = true
	assert(Frame.hint(member, true, 0, false, 3).contains("Fatal if all attacks land"))
	member.erase("impact_damage")
	var covered := Frame.hint(member, true, 0, false, 3)
	assert(covered.contains("Fatal if all attacks land"))
	assert(covered.contains("Next hit covered   ·   −7 HP total"))
	member.erase("chain_lethal")
	member.impact_damage = 0
	assert(Frame.hint(member, false, 1, true, 3).contains("Next hit covered   ·   −7 HP total"))
	member.impact_damage = 4
	member.erase("impact_total")
	member.incoming_heal = 3
	assert(Frame.impact_segment(bar, member, 0.).end.x == Frame.aid_segment(bar, member).position.x)
	var display := HealthDisplay.new()
	for touch in [false, true]:
		display.touch = touch
		for support in [{"incoming_heal": 12}, {"auto_heal_in": .25}]:
			var forecast := {"hp": 70, "max_hp": 91, "impact_damage": 18, "impact_total": 54, "impact": 1.2}
			forecast.merge(support)
			display.labels.clear()
			display.edges.clear()
			Frame.draw_health(display, bar, forecast)
			assert(not display.edges.is_empty())
			for edge in display.edges:
				assert(edge.y >= bar.end.y - 1. - bar.size.y * .2 and edge.y < bar.end.y)
				assert(edge.x >= bar.position.x and edge.x <= bar.end.x)
			assert(display.labels.has("−18"))
			assert(display.labels.has("+12" if support.has("incoming_heal") else "0.3s"))
			assert(display.labels.has("70") or display.labels.has("70 / 91"))
			display.age = 1.25
			display.labels.clear()
			Frame.draw_health(display, bar, forecast)
			assert(not display.labels.has("−18"))
			display.age = 0.
			forecast.erase("impact_damage")
			display.labels.clear()
			display.bands.clear()
			Frame.draw_health(display, bar, forecast)
			assert(display.labels.has("−54"))
			assert(not display.bands.has(Color("812112")))
			var later: Rect2 = display.bands[Color("9a551b")]
			assert(is_equal_approx(later.position.x, bar.position.x + bar.size.x * 16. / 91.))
			assert(is_equal_approx(later.end.x, bar.position.x + bar.size.x * 70. / 91.))
			display.age = 1.25
			display.labels.clear()
			display.bands.clear()
			Frame.draw_health(display, bar, forecast)
			assert(not display.labels.has("−54") and not display.bands.has(Color("9a551b")))
			display.age = 0.
		for support in [{"incoming_heal": 112}, {"auto_heal_in": 2.45}]:
			var forecast := {"hp": 107, "max_hp": 235, "impact_damage": 118, "impact": 1.2}
			forecast.merge(support)
			display.labels.clear()
			var health_bar := Rect2(81., 41., 114., 25. if touch else 15.)
			Frame.draw_health(display, health_bar, forecast)
			assert(display.labels.has("107") and display.labels.has("−118"))
			assert(display.labels.has("+112" if support.has("incoming_heal") else "2.5s"))
			for label in display.labels.values():
				assert(health_bar.encloses(label))
		var mana_bar := Rect2(81., 58., 114., 25. if touch else 15.)
		var caster := {"mana": 100, "max_mana": 100}
		for title in ["Springwell", "Veil before impact", "Bloom on safe targets"]:
			display.labels.clear()
			Frame.draw_channel(display, mana_bar, caster, {"duration": 1.5, "remaining": .75, "cast": title})
			assert(display.labels.has("100"))
			assert(display.labels.has("Springwell" if title == "Springwell" else "Cast 0.8s"))
		for mana in [0, 100]:
			display.labels.clear()
			caster.mana = mana
			Frame.draw_mana(display, mana_bar, caster, 23)
			assert(display.labels.has("Need 23 more" if mana == 0 else "100 → 77"))
	member.impact_damage = 99
	assert(Frame.impact_segment(bar, member, 0.).position == bar.position)
	member.erase("incoming_heal")
	member.erase("impact_damage")
	member.erase("impact")
	plan.order_name = "Iron Steward"
	plan.reason = "Waiting for tank"
	plan.channel = {"cast": "Bloom on safe targets"}
	assert(Frame.hint(member, false, 0, false, 3).contains(plan.channel.cast))
	plan.erase("channel")
	member.auto_heal_in = 1.75
	assert(Frame.auto_heal_label(member, .5) == "1.3s")
	assert(Frame.auto_heal_label(member, 2.) == "Now")
	var preview := Frame.hint(member, false, 0, false, 3, ["Ink moth"])
	assert(preview.contains("6/24 HP") and preview.contains("Targeted by Ink moth"))
	assert(preview.contains("automatic heal\nTarget   ·   Iron Steward\nWaiting for tank"))
	assert(Frame.aid_segment(bar, member) == Rect2())
	member.incoming_heal = 12
	assert(Frame.auto_heal_label(member, 0.).is_empty())
	member.erase("auto_heal_in")
	var area := Frame.aid_segment(bar, member)
	assert(area == Rect2(109.5, 41., 57., 15.))
	for leading in [true, false]:
		for touch in [true, false]:
			var text := Frame.hint(member, leading, 0, touch, 3)
			assert(text.contains("Incoming heal") and text.contains("+12 HP"))
	var data := {"party": [member], "leader": 0}
	assert(Frame.notice(data, 0).contains("+12 HP"))
	member.incoming_heal = 30
	assert(Frame.aid_segment(bar, member).end == bar.end)
	member.erase("incoming_heal")
	assert(not Frame.notice(data, 0).contains("Incoming heal"))
	assert(not Frame.aid_segment(bar, member).has_area())
	member.incoming_heal = 12
	member.hp = 0
	assert(Orders.order_status(member, true) == "Down")
	assert(not Frame.aid_segment(bar, member).has_area())
	assert(not Frame.summary(member, false, 3).contains("Incoming heal"))
	assert(not Frame.summary(member, true, 3).contains("handoff"))
	print("Handoff previews passed")
	quit()
