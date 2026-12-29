extends SceneTree

class Bank extends Node3D:
	var materials := {"Craft": StandardMaterial3D.new()}

	func _scenery(node: Node3D) -> void:
		add_child(node)


func _initialize() -> void:
	var bank := Bank.new()
	var wood := preload("res://wild_wood.gd").new()
	for side in [-1, 1]:
		wood._house(bank, side)
	for side in [-1, 1]:
		for route in [1, 2]:
			var other: int = side if route == 2 else -side
			var state := {"side":side, "route":route, "stage":3, "open":true}
			wood.refresh(state)
			assert(wood._rides[-other].visible and not wood._rides[other].visible)
			assert(not wood._pulls[other].visible and not wood._coil.visible)
			for house in wood._cottages:
				assert(absf(house.position.x) == (35. if route == 2 else 28.))
			state.pull = 1
			for x in [8, 14]:
				state.tug = {"x":x * other, "z":1804}
				wood.refresh(state)
				assert(wood._pulls[other].visible and not wood._pulls[-other].visible)
				assert(wood._coil.visible and wood._coil.position.x == x * other)
				assert(not wood._rides[other].visible)
			state.erase("tug")
			state.pull = 2
			wood.refresh(state)
			assert(wood._rides[other].visible and wood._rides[-other].visible and not wood._coil.visible)
	bank.free()
	print("Both banks, both routes, tug markers and permanent crossing passed")
	quit()
