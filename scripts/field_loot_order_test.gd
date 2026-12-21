extends SceneTree
## Simulate consecutive clicks before the next field request. Never attach
## HTTPRequest to the tree, so this test cannot touch a running expedition.
const Link := preload("res://field_link.gd")
var errors := 0


class MovementProbe extends Link:
	var samples: Array[Vector2] = []

	func _send(direction: Vector2) -> void:
		_sent_axis = direction
		samples.append(direction)
		delay = POLL_INTERVAL


func _movement() -> void:
	var probe := MovementProbe.new()
	probe.delay = .09
	probe.axis = Vector2.UP
	probe._process(.01)
	_check(probe.samples.is_empty(), "Input bypassed connection backoff")
	probe.initialized = true
	probe.in_flight = true
	probe._process(.01)
	probe.in_flight = false
	probe.menu_open = true
	probe._process(.01)
	probe.menu_open = false
	_check(probe.samples.is_empty(), "Movement escaped menu or overlapped a request")
	probe._process(.01)
	probe._process(.01)
	probe.axis = Vector2(.04, -.99)
	probe._process(.01)
	_check(probe.samples == [Vector2.UP], "Held direction or small stick changes caused extra sends")
	probe.axis = Vector2.DOWN
	probe._process(.01)
	probe.axis = Vector2.ZERO
	probe._process(.01)
	probe.axis = Vector2.RIGHT * .22
	probe._process(.01)
	probe.axis = Vector2.ZERO
	probe._process(.01)
	_check(probe.samples == [Vector2.UP, Vector2.DOWN, Vector2.ZERO, Vector2.RIGHT * .22, Vector2.ZERO], "Missed a turn, walk or stop")
	probe.free()


func _check(ok: bool, message: String) -> void:
	if not ok:
		push_error(message)
		errors += 1


func _initialize() -> void:
	_movement()
	var link := Link.new()
	link.enqueue("approach-loot:far")
	link.navigate(Vector2(7., 9.))
	_check(link.orders.is_empty(), "Stale loot route would override the ground click")
	_check(link.intent == {"go": true, "x": 7., "z": 9.}, "Lost ground destination")

	link.enqueue("approach-loot:first")
	_check(not link.intent.has("go"), "Loot approach kept an earlier ground click")
	link.enqueue("loot:near:gold")
	link.enqueue("approach-loot:second")
	_check(link.orders == ["loot:near:gold", "approach-loot:second"], "Wrong pile or lost pickup")

	for action in ["engage:mill_bat", "use:bench"]:
		link.enqueue(action)
		_check(link.orders == ["loot:near:gold", action], "Stale approach before " + action)
		link.enqueue("approach-loot:second")
		_check(link.orders == ["loot:near:gold", "approach-loot:second"], "Stale " + action)

	link.stop_loot("second")
	_check(link.orders == ["loot:near:gold"] and link.intent.stop_loot == "second", "Escape kept the queued walk or lost a pickup")
	link.navigate(Vector2(5., 2.))
	link.inspect_loot("near")
	_check(not link.intent.has("go") and link.intent.inspect_loot == "near", "Walk outlasted inspection")
	link.enqueue("use:bench")
	_check(not link.intent.has("inspect_loot"), "Inspection outlasted a newer order")
	link.inspect_loot("near")
	_check(link.orders == ["loot:near:gold"], "Inspection kept an old route or lost a pickup")
	link.navigate(Vector2(4., 5.))
	_check(not link.intent.has("inspect_loot"), "Inspection overrode a new ground click")
	link.talk_to_resident("vale")
	_check(not link.intent.has("go") and link.intent.talk_place == "vale", "Conversation kept the ground route")
	link.enqueue("use:bench")
	_check(not link.intent.has("talk_place"), "Conversation overrode a new station")
	link.talk_to_resident("vale")
	_check(link.orders == ["loot:near:gold"], "Conversation kept a station or lost a pickup")
	link.navigate(Vector2(4., 5.))
	_check(not link.intent.has("talk_place"), "Conversation overrode a new ground click")
	link.free()
	if not errors:
		print("Loot navigation orders passed")
	quit(int(errors > 0))
