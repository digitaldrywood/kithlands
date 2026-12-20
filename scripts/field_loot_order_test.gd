extends SceneTree
## Simulate consecutive clicks before the next field request. Never attach
## HTTPRequest to the tree, so this test cannot touch a running expedition.
const Link := preload("res://field_link.gd")
var errors := 0


func _check(ok: bool, message: String) -> void:
	if not ok:
		push_error(message)
		errors += 1


func _initialize() -> void:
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
