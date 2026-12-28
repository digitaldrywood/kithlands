extends SceneTree

const BATTLE := '{"party":[{"hp":11}],"combat":true,"enemies":[{"remaining":0.15}]}'


class Probe extends "res://field_link.gd":
	var focused := true
	var open := true
	var sent: Array[Dictionary] = []

	func _battle_focused() -> bool:
		return focused

	func _send(direction: Vector2) -> void:
		var payload := _take_intent()
		payload.direction = direction
		sent.append(payload)


func _initialize() -> void:
	_check.call_deferred()


func _load(body: String) -> Probe:
	var link := Probe.new()
	root.add_child(link)
	link.battle_open = func(): return link.open
	link._decode(HTTPRequest.RESULT_SUCCESS, 200, body)
	return link


func _check() -> void:
	for body in ['{"creating":true}', '{"party":[{}]}', '{"party":[{}],"combat":true,"drill_attempt":1}']:
		var plain := _load(body)
		plain._process(.1)
		assert(plain.sent.size() == 1 and not plain._resume_button)
		plain._decode(HTTPRequest.RESULT_SUCCESS, 200, BATTLE)
		assert(not plain._resume_button)
		plain.free()
	var link := _load(BATTLE)
	link._process(6.)
	assert(link.sent.is_empty() and link._resume_button.visible)
	assert(link._resume_button.get_rect().has_point(root.get_visible_rect().size * Vector2(.5, .67)))
	assert(link.frame_age({}, 0., 6.) == 0.)
	link.focused = false
	link.axis = Vector2.UP
	link._resume_button.pressed.emit()
	link._process(6.)
	assert(link.sent.is_empty() and link._resume_button)
	link.focused = true
	link.menu_open = true
	link._process(1.)
	assert(link.sent.is_empty())
	link.menu_open = false
	link.open = false
	link.axis = Vector2.ZERO
	link._process(.1)
	assert(link.sent.is_empty() and not link._resume_button.visible)
	link.intent.formation = "column"
	link._process(.1)
	assert(link.sent.size() == 1 and link.sent[0].resume_menu and link.sent[0].formation == "column")
	assert(not link._resume_button.visible)
	link.open = true
	link.intent.resume_menu = true
	link._process(1.)
	assert(link.sent.size() == 1 and link._resume_button.visible)
	link.axis = Vector2.UP
	link._process(.1)
	assert(link.sent.size() == 2 and link.sent[1].resume_menu and link.sent[1].direction == Vector2.UP)
	assert(not link._resume_button)
	link._decode(HTTPRequest.RESULT_SUCCESS, 200, BATTLE)
	link._process(.1)
	assert(link.sent.size() == 3 and not link.sent[2].has("resume_menu"))
	link.free()
	var click := _load(BATTLE)
	click._process(.1)
	click._resume_button.pressed.emit()
	click._process(.1)
	assert(click.sent.size() == 1 and click.sent[0].resume_menu and not click._resume_button)
	click.free()
	print("PASS · Initial combat waits for a focused movement or click")
	quit()
