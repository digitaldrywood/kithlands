extends SceneTree
## Exercise menu suspension and transport failure without a player save.
class Probe extends "res://field_link.gd":
	var sent: Array = []
	var fail_at := 0

	func _send(direction: Vector2) -> void:
		assert(direction == Vector2.ZERO)
		sent.append([intent.get("leader", -1), orders.pop_front()])
		intent.clear()
		in_flight = true
		call_deferred("_complete_step")

	func _complete_step() -> void:
		if sent.size() == fail_at:
			retry()
		else:
			in_flight = false


func _initialize() -> void:
	call_deferred("_test")


func _test() -> void:
	var link := Probe.new()
	root.add_child(link)
	var frame := {"step_limit": .4}
	assert(link.frame_age(frame, .1, 3.) == .1)  # Disconnected.
	link.initialized = true
	assert(link.frame_age(frame, .1, 3.) == .4)
	link.set_process(false)
	assert(link.frame_age(frame, .1, 3.) == .1)
	link.set_process(true)
	link.axis = Vector2.RIGHT
	link.intent.leader = 1
	link.enqueue("loot:a:gold")
	link.enqueue("loot:a:gear-1")
	link.enqueue("loot:b:all")
	link._warming = true
	assert(link.frame_age(frame, .1, 3.) == .1)
	link._process(15.)
	assert(link.sent.is_empty() and not link.in_flight)
	assert(link.orders.size() == 3 and link.intent.leader == 1)
	link._warming = false
	assert(await link.prepare_save())
	assert(link.frame_age(frame, .1, 3.) == .1)  # Ordinary adventure menu.
	assert(link.frame_age({"drill_attempt": 1}, .1, 3.) == 0.)
	assert(link.sent == [[1, "loot:a:gold"], [-1, "loot:a:gear-1"], [-1, "loot:b:all"]])
	await process_frame
	assert(link.sent.size() == 3)
	link.menu_open = false
	link.intent.leader = 2
	assert(await link.prepare_save())
	assert(link.sent.back() == [2, null])
	link.menu_open = false
	link.initialized = false
	link.fail_at = 5
	link.enqueue("loot:c:gold")
	link.enqueue("loot:c:all")
	assert(not await link.prepare_save())
	assert(link.sent.size() == 5 and link.orders.is_empty())
	assert(await link.prepare_save())
	assert(link.sent.size() == 5)
	print("PASS · Pending commands, idle menu, handoff and failed pickup")
	quit()
