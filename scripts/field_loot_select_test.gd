extends SceneTree

var errors := 0


func _initialize() -> void:
	call_deferred("_run")


func _check(ok: bool, message: String) -> void:
	if not ok:
		push_error(message)
		errors += 1


func _run() -> void:
	var window := preload("res://loot_window.gd").new()
	root.add_child(window)
	var piles := []
	for id in ["blocked", "bat", "jelly", "rat"]:
		piles.append({"id": id, "near": id != "blocked", "name": id, "x": 1., "z": 0., "gold": 1})
	piles[0].x = .4
	piles[1].name = "bat, Keeper of the Orchard"
	window.refresh({"loot": piles})
	window.offer(Vector2.ZERO, false)
	_check(
		window.prompt.visible and window.prompt.text == "Y   Loot  bat\n1 gold"
		and window.prompt.tooltip_text.ends_with("Orchard"),
		"Missing loot shortcut"
	)
	_check(window._contents({"items": [{}]}) == "1 item", "Gear without quantity")
	_check(window._contents({"gold": 4, "items": [{}, {"quantity": 3}]}) == "4 gold   ·   4 items", "Stack count")
	_check(window._contents({"gold": 6, "items": [{"name": "Stonecut edge"}]}) == "6 gold · Stonecut edge", "Hidden single item")
	_check(window._contents({"items": [{"name": "Bell ash", "quantity": 3}]}) == "Bell ash ×3", "Missing stack size")
	_check(window._contents({"items": [{"name": "Stonecut edge of the Glasshouse Tidekeepers"}]}) == "1 item", "Long loot name clipped")
	window.inspect.connect(window.open)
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
	window.offer(Vector2(40., 40.), true)
	_check(not window.prompt.visible, "Remote shortcut remained active")
	window.refresh({"loot": []})
	window.offer(Vector2.ZERO, true)
	_check(not window.prompt.visible, "Empty field still offers loot")
	window.free()

	var lights := preload("res://loot_lights.gd").new()
	root.add_child(lights)
	var camera := Camera3D.new()
	root.add_child(camera)
	camera.position = Vector3(1, 4, 5)
	camera.look_at(Vector3.RIGHT)
	lights.refresh({"loot": piles, "enemies": []}, func(_at): return 0., {})
	var pixel := camera.unproject_position(Vector3(1, .5, 0))
	var current := ""
	for id in ["jelly", "rat", "jelly"]:
		current = lights.pick(camera, pixel, true, current)
		_check(current == id, "Overlapping drops skipped " + id)
	camera.free()
	lights.free()
	if not errors:
		print("Loot cycling, approach priority and overlapping markers passed")
	quit(int(errors > 0))
