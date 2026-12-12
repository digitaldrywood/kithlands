extends SceneTree
## Compare placements against the actual exported triangle split, including distant hills.
## Pass a path to an init frame via -- "$frame". Use a disposable field process:
## curl -s -d '{"init":true}' "http://127.0.0.1:$FIELD_PORT/step" > "$frame"
## godot --headless --path godot --script "$PWD/scripts/field_terrain_test.gd" -- "$frame"
const LAND := preload("res://homeland_terrain.gd")
const REGION := preload("res://region.gd")
var failed := false
var tested := 0


func _initialize() -> void:
	call_deferred("run")


func _verify(point: Vector3, heights: PackedVector2Array) -> void:
	tested += 1
	var sample := LAND.height_at(Vector2(point.x, point.z), heights)
	if absf(sample - point.y) > .0004 and not failed:
		failed = true
		push_error("Surface at %s returned %.5f" % [point, sample])


func run() -> void:
	var args := OS.get_cmdline_user_args()
	if args.is_empty():
		push_error("Supply an init frame with the nine full origin layouts")
		quit(1)
		return
	var frame: Dictionary = JSON.parse_string(FileAccess.get_file_as_string(args[0]))
	var world: Dictionary = frame.get("world", {})
	if world.get("origins", []).size() != 9:
		push_error("Expected all nine homelands")
		quit(1)
		return
	for origin in world.origins:
		var region := REGION.new()
		region.add_child(region.residents)
		root.add_child(region)
		var focus := Vector2(origin.x, origin.z)
		var rooms := []
		for area in world.areas:
			if area.get("story", "") == origin.id:
				var extent := Vector2(area.w, area.d)
				var rect := Rect2(Vector2(area.x, area.z) - extent * .5, extent)
				rooms.append({"key": area.id.trim_prefix(origin.id + "_"), "rect": rect})
		region.materials = {"Pool": null, "Lava": null}
		region.materials[origin.id] = null
		region.rng.seed = origin.id.hash()
		var chapter := {"rooms": rooms, "center": focus}
		var water: bool = origin.id in ["alden", "oren", "sol", "rook"]
		var heights := LAND.build(region, origin.id, chapter, water)
		var mesh: Mesh = region.find_children("*", "MeshInstance3D", false, false)[0].mesh
		var surface := mesh.surface_get_arrays(0)
		var triangles: PackedInt32Array = surface[Mesh.ARRAY_INDEX]
		var points: PackedVector3Array = surface[Mesh.ARRAY_VERTEX]
		for i in range(0, triangles.size(), 3):
			var a := points[triangles[i]]
			var b := points[triangles[i + 1]]
			var c := points[triangles[i + 2]]
			var p := a * .27 + b * .32 + c * .41 - Vector3(focus.x, 0., focus.y)
			_verify(p, heights)
		for room in rooms:
			var middle: Vector2 = room.rect.get_center() - focus
			_verify(Vector3(middle.x, -.018, middle.y), heights)
		region.free()
	print("Inspected %d floor and slope positions in %d homelands" % [tested, world.origins.size()])
	quit(int(failed))
