extends SceneTree

class Rail extends Node3D:
	var still_apparatus := false
	var materials := {"Craft": StandardMaterial3D.new()}
	var footing := self

	func _scenery(mesh: MeshInstance3D) -> void:
		add_child(mesh)

	func height(_at: Vector3) -> float:
		return .2


func _initialize() -> void:
	call_deferred("_run")


func _run() -> void:
	var rail := Rail.new()
	root.add_child(rail)
	var shelf := preload("res://wild_shelf.gd").new()
	shelf.mail(rail, {})
	assert(rail.get_child_count() == 0)
	var west := {"x":-60., "z":2036.}
	var east := {"x":60., "z":2036.}
	var post := {"letter":west, "bird":west, "wax":{"x":-38., "z":2048.}}
	shelf.mail(rail, post)
	var courier := shelf._post
	assert(courier.bird.position.is_equal_approx(Vector3(-59.07, .42, 2036.)))
	assert(courier.props.letter.visible and courier.props.wax.visible and not courier.props.relay.visible)
	post.bird = post.wax
	post.relay = east
	shelf.mail(rail, post)
	for i in 15:
		courier._process(1. / 60.)
	assert(courier.props.relay.visible and courier.bird.position.y > 1.)
	rail.still_apparatus = true
	shelf.mail(rail, post)
	assert(not courier.is_processing() and courier.bird.position.is_equal_approx(Vector3(-37.07, .42, 2048.)))
	shelf.mail(rail, {})
	assert(not courier.visible)
	rail.still_apparatus = false
	for side in [west, east]:
		shelf.mail(rail, {"office":side})
		assert(courier.visible and courier.props.office.visible and not courier.bird.visible)
		assert(not courier.is_processing() and is_equal_approx(courier.props.office.position.x, side.x + 1.18))
		assert(not courier.props.letter.visible and not courier.props.relay.visible and not courier.props.wax.visible)
	assert(rail.get_child_count() == 1)
	for key in ["tapw", "tape", "yawl", "dory", "baitboat"]:
		shelf.place(rail, {"id":"toll_pier_shelf_" + key, "x":1., "z":2.})
	assert(rail.get_child_count() == 8)
	for mask in [0, 1, 2, 3, 0]:
		shelf.refresh(0, 0, 0, mask)
		assert(shelf._launches[1].visible == (mask in [1, 3]))
		assert(shelf._launches[2].visible == (mask in [2, 3]))
	for key in ["quaypump", "hutpump", "valve", "casement"]:
		shelf.place(rail, {"id":"toll_pier_shelf_" + key, "x":1., "z":2.})
	for side in [0, 1, 2, 0]:
		shelf.refresh(0, 0, 0, 0, side)
		assert(shelf._pumps[1].visible == (side == 1))
		assert(shelf._pumps[2].visible == (side == 2))
	rail.free()
	print("Shelf letter, relay, flight, reduced motion and both mailbox sites passed")
	quit()
