extends SceneTree
## godot --headless --path godot --script "$PWD/scripts/field_gear_test.gd"
## Check wearable meshes from the real catalog, with no running server or save.

const Smith := preload("res://field_ornaments.gd")
var failed := false
var count := 0


func check(ok: bool, message: String) -> void:
	if not ok:
		failed = true
		push_error(message)


func geometry(part: String, item: Dictionary, grade: int) -> int:
	var model := Smith.new().build(part, item, grade, Color.WHITE, Color.GRAY)
	if not model or model.get_surface_count() != 1:
		check(false, item.id + " invalid surface count")
		return 0
	var surface := model.surface_get_arrays(0)
	var vertices: PackedVector3Array = surface[Mesh.ARRAY_VERTEX]
	for point in vertices:
		if not point.is_finite():
			check(false, item.id + " nonfinite point")
			break
	check(vertices.size() > 2, item.id + " empty model")
	if part == "cloak":
		var uvs: PackedVector2Array = surface[Mesh.ARRAY_TEX_UV2]
		check(uvs.size() == vertices.size(), item.id + " broken embroidery")
	count += 1
	return hash(vertices)


func _initialize() -> void:
	var path := ProjectSettings.globalize_path("res://../shared/field_economy.json")
	var rows: Array = JSON.parse_string(FileAccess.get_file_as_string(path)).equipment
	check(not rows.is_empty(), "empty equipment table")
	for row in rows:
		var part: String = row.slot
		if row.get("armor_type") == "Cloth" and part == "legs":
			part = "apron"
		var plain := geometry(part, row, 0)
		var upgraded: Dictionary = row.duplicate()
		upgraded.merge({"level": 8, "upgrade": 3, "gem": "test", "enchant": "test"}, true)
		var elite := geometry(part, upgraded, 5)
		check(plain != elite, row.id + " same upgraded geometry")
		var intermediate: Dictionary = row.duplicate()
		intermediate.level = 4
		var mid := geometry(part, intermediate, 1)
		check(mid != plain and mid != elite, row.id + " missing intermediate geometry")
	var shapes := {}
	for family in Smith.LIVERIES:
		var mantle := {"id": family, "set_name": family, "level": 8}
		var shape := geometry("cloak", mantle, 3)
		check(not shapes.has(shape), family + " repeated cloak cut")
		shapes[shape] = family
	print(count, " models from ", rows.size(), " items and ", shapes.size(), " mantle cuts")
	quit(int(failed))
