extends SceneTree

var errors := 0


func _initialize() -> void:
	call_deferred("_run")


func _check(ok: bool, message: String) -> void:
	if not ok:
		push_error(message)
		errors += 1


func _check_layout(prompt: Button) -> void:
	var hud := preload("res://field_hud.gd").new()
	root.add_child(hud)
	hud.loot_button = prompt
	hud.info = {"fellow": {"active": true}, "combat": false}
	for i in 3:
		var button := Button.new()
		hud.sheet.add_child(button)
		hud.nearby.append(button)
	for view in [Vector2(672, 1195), Vector2(860, 620), Vector2(1087, 843), Vector2(1280, 960)]:
		hud.sheet.size = view
		hud.sheet.scale = Vector2.ONE * (1.6 if view.x == 672 else 1.)
		for count in 4:
			for i in hud.nearby.size():
				var button := hud.nearby[i]
				button.visible = i < count
				button.size = Vector2(265, 45)
				button.position = view - Vector2(283, (226 if view.x == 672 else 18) + (i + 1) * 49)
			hud._layout_loot()
			var bounds := Rect2(prompt.position / hud.sheet.scale, prompt.size)
			_check(bounds.end.y <= view.y - 104., "Loot overlaps the action bar")
			var notice := preload("res://battle_focus.gd").notice_rect(
				hud, Vector2(340, 54), view.x >= 940, view.y - 162., 0.
			)
			_check(not notice.grow(8).intersects(bounds), "Loot covers the guide message")
			for button in hud.nearby:
				if button.visible:
					_check(not bounds.intersects(button.get_rect()), "Loot covers an interaction")
	hud.free()


func _check_prompt_press(window, piles: Array) -> void:
	var actions := []
	var record := func(id: String, _quick: bool): actions.append(id)
	window.inspect.connect(record)
	window.refresh({"loot": piles, "auto_loot": true})
	var prompt: Button = window.prompt
	for touch in [false, true]:
		window.offer(Vector2.ZERO, touch)
		prompt.button_down.emit()
		piles[2].x = .5
		window.offer(Vector2.ZERO, touch)
		_check(prompt.get_meta("pile") == "jelly", "Keyboard shortcut lost its current target")
		prompt.button_up.emit()
		prompt.pressed.emit()
		_check(actions.is_empty(), "Release looted a different corpse")
		actions.clear()
		prompt.button_down.emit()
		prompt.hide()
		window.offer(Vector2.ZERO, touch)
		prompt.button_up.emit()
		prompt.pressed.emit()
		_check(actions.is_empty(), "Hidden prompt kept an old click")
		actions.clear()
		prompt.button_down.emit()
		piles[2].x = 1.
		window.offer(Vector2.ZERO, touch)
		piles[2].x = .5
		window.offer(Vector2.ZERO, touch)
		prompt.button_up.emit()
		prompt.pressed.emit()
		_check(actions.is_empty(), "Restored pile accepted an interrupted click")
		actions.clear()
		prompt.button_down.emit()
		window.offer(Vector2.ZERO, touch)
		prompt.button_up.emit()
		prompt.pressed.emit()
		_check(actions == ["jelly"], "Fresh click lost its intended target")
		actions.clear()
		piles[2].x = 1.
	window.inspect.disconnect(record)
	window.refresh({"loot": piles})
	window.offer(Vector2.ZERO, false)


func _run() -> void:
	const Expedition = preload("res://expedition.gd")
	var window := preload("res://loot_window.gd").new()
	root.add_child(window)
	window.prompt.reparent(root, false)
	var piles := []
	for id in ["blocked", "bat", "jelly", "rat"]:
		piles.append({"id": id, "near": id != "blocked", "name": id, "x": 1., "z": 0., "gold": 1})
	piles[0].x = .4
	piles[1].name = "bat, Keeper of the Orchard"
	var interrupted := {"path": [], "loot": piles, "combat": true}
	_check(not Expedition.interrupted_loot_walk("blocked", interrupted, ["approach-loot:blocked"]), "Discarded queued approach")
	_check(Expedition.interrupted_loot_walk("blocked", interrupted, []), "Patrol left the original corpse selected")
	_check(not Expedition.interrupted_loot_walk("bat", interrupted, []), "Arrival cancelled a reachable pickup")
	interrupted.path = [Vector2.ONE]
	_check(not Expedition.interrupted_loot_walk("blocked", interrupted, []), "Cancelled an active route during combat")
	interrupted.path = []
	interrupted.combat = false
	_check(Expedition.interrupted_loot_walk("blocked", interrupted, []), "Lost cancellation after a short encounter")
	window.refresh({"loot": piles})
	window.offer(Vector2.ZERO, false)
	_check(
		window.prompt.visible and window.prompt.text == "Y   Loot  bat\n1 gold"
		and window.prompt.tooltip_text.contains("Keeper of the Orchard")
		and window.prompt.tooltip_text.contains("Shift+Y"),
		"Missing loot shortcut"
	)
	_check_layout(window.prompt)
	window.set_shortcut_key("0")
	window.offer(Vector2.ZERO, false)
	_check(window.prompt.text.begins_with("0   Loot") and "Shift+0" in window.prompt.tooltip_text, "stale prompt")
	_check("(0)" in window._next.tooltip_text and "Shift+0" in window._take.tooltip_text, "stale loot controls")
	window.set_shortcut_key("Y")
	window.offer(Vector2.ZERO, false)
	_check(window._contents({"items": [{}]}) == "1 item", "Gear without quantity")
	_check(window._contents({"gold": 4, "items": [{}, {"quantity": 3}]}) == "4 gold   ·   4 items", "Stack count")
	_check(window._contents({"gold": 6, "items": [{"name": "Stonecut edge"}]}) == "6 gold · Stonecut edge", "Hidden single item")
	_check(window._contents({"items": [{"name": "Bell ash", "quantity": 3}]}) == "Bell ash ×3", "Missing stack size")
	_check(window._contents({"items": [{"name": "Stonecut edge of the Glasshouse Tidekeepers"}]}) == "1 item", "Long loot name clipped")
	piles[3].quest_items = {"moss": "Lantern"}
	piles[3].x = 2.
	_check(window.choose(Vector2.ZERO).id == "rat", "Ignored reachable quest loot")
	_check(window.choose(Vector2.ZERO, "bat").id == "bat", "Quest loot stole explicit selection")
	window.open("rat")
	_check(window.choose(Vector2.ZERO).id == "bat", "Quest priority broke cycling")
	window.dismiss()
	piles[3].near = false
	_check(window.choose(Vector2.ZERO).id == "bat", "Distant quest loot caused travel")
	piles[3].near = true
	piles[3].x = 1.
	piles[3].erase("quest_items")
	window.offer(Vector2.ZERO, false)
	_check_prompt_press(window, piles)
	window.inspect.connect(func(id: String, quick: bool):
		_check(not quick, "Normal click took a pile")
		window.open(id)
	)
	window.prompt.pressed.emit()
	_check(window.selection() == "bat" and not window.prompt.visible, "Shortcut failed")
	window.dismiss()
	for id in ["bat", "jelly", "rat", "bat"]:
		var choice := window.choose(Vector2.ZERO)
		_check(choice.id == id, "Wrong pile while cycling to " + id)
		window.open(choice.id)
	_check(window._next.visible, "Missing touch control")
	window._next.pressed.emit()
	_check(window.selection() == "jelly", "Next did not cycle the panel")
	window._next.pressed.emit()
	_check(window.selection() == "rat", "Next skipped the last pile")
	window._next.pressed.emit()
	_check(window.selection() == "bat", "Next did not wrap")
	_check(window.choose(Vector2.ZERO, "blocked").id == "blocked", "Explicit target ignored")
	piles.remove_at(1)
	window.refresh({"loot": piles})
	_check(not window.visible and window.selection() == "", "Depleted pile still selected")
	piles[2].near = false
	window.open("jelly")
	_check(not window._next.visible, "Single pile still shows Next")
	window.dismiss()
	for pile in piles:
		pile.near = false
	_check(window.choose(Vector2.ZERO).id == "blocked", "Wrong remote target")
	window.offer(Vector2.ZERO, false)
	_check(window.prompt.text.contains("Walk 1 m to") and window.prompt.tooltip_text.contains("Esc"), "Missing walk warning")
	_check(not window.prompt.tooltip_text.contains("Shift+Y"), "Quick loot offered out of range")
	window.offer(Vector2(40., 40.), true)
	_check(not window.prompt.visible, "Remote shortcut remained active")
	window.refresh({"loot": []})
	window.offer(Vector2.ZERO, true)
	_check(not window.prompt.visible, "Empty field still offers loot")
	window.prompt.free()
	window.free()

	var lights := preload("res://loot_lights.gd").new()
	root.add_child(lights)
	var camera := Camera3D.new()
	root.add_child(camera)
	camera.position = Vector3(1, 4, 5)
	camera.look_at(Vector3.RIGHT)
	lights.refresh({"loot": piles, "enemies": []}, func(_at): return 0., {})
	var key := Button.new()
	root.add_child(key)
	key.set_meta("pile", "jelly")
	_check(lights.shortcut_marker(key) == lights._drops.jelly, "Cue missed the selected bag")
	key.hide()
	_check(not lights.shortcut_marker(key), "Hidden prompt retained a cue")
	key.show()
	key.set_meta("pile", "gone")
	_check(not lights.shortcut_marker(key), "Missing pile showed a cue")
	key.free()
	var pixel := camera.unproject_position(Vector3(1, .5, 0))
	var actor := preload("res://field_actor.gd").new()
	root.add_child(actor)
	actor.spawn({"id": "foe", "kind": "slime", "x": 1., "z": 0., "hp": 3, "name": "Jelly", "level": 1, "cast": ""}, true)
	actor.set_process(false)
	actor.badge.hide()
	const Pick := preload("res://field_pick.gd")
	for touch in [false, true]:
		actor.global_position = Vector3(1., .5 - actor.anchor_height * .5, 0.)
		var chest := actor.global_position + Vector3.UP * actor.anchor_height * .5
		var over_loot := not lights.pick(camera, pixel, touch).is_empty()
		_check(Pick.enemy(camera, [actor], pixel, 1., touch, over_loot) == "foe", "Loot blocked a direct enemy click")
		actor.global_position = camera.project_position(pixel + Vector2(27, 0), -camera.to_local(chest).z) - Vector3.UP * actor.anchor_height * .5
		_check(Pick.enemy(camera, [actor], pixel, 1., touch) == "foe", "Loose targeting missed a nearby enemy")
		_check(Pick.enemy(camera, [actor], pixel, 1., touch, over_loot) == "", "Enemy click padding stole a loot pickup")
	actor.free()
	var current := ""
	for id in ["jelly", "rat", "jelly"]:
		current = lights.pick(camera, pixel, true, current)
		_check(current == id, "Overlapping drops skipped " + id)
	piles[2].quest_items = {"moss": "Lantern"}
	lights.refresh({"loot": piles, "enemies": []}, func(_at): return 0., {})
	_check(lights.pick(camera, pixel, false) == "rat", "Quest marker lost an overlapping click")
	_check(lights.pick(camera, pixel, false, "rat") == "jelly", "Quest marker blocked cycling")
	piles[1].near = true
	lights.refresh({"loot": piles, "enemies": []}, func(_at): return 0., {})
	for touch in [false, true]:
		_check(lights.pick(camera, pixel, touch) == "jelly", "Remote quest bag stole a reachable drop")
		_check(lights.pick(camera, pixel, touch, "jelly") == "rat", "Could not cycle to remote bag")
	piles[2].near = true
	lights.refresh({"loot": piles, "enemies": []}, func(_at): return 0., {})
	_check(lights.pick(camera, pixel, false) == "rat", "Reachable quest bag lost priority")
	piles[2].erase("quest_items")
	lights.refresh({"loot": piles, "enemies": []}, func(_at): return 0., {})
	_check(not lights._drops.rat.badge.visible, "Badge lingered after quest pickup")
	camera.free()
	lights.free()
	if not errors:
		print("Loot cycling, approach priority and overlapping markers passed")
	quit(int(errors > 0))
