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


func geometry(part: String, item: Dictionary, grade: int, career := "") -> int:
	var model := Smith.new().build(part, item, grade, Color.WHITE, Color.GRAY, career)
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
	if part == "hands":
		check(model.get_aabb().position.y >= -.332, item.id + " covers the signet band")
	if part == "slipper":
		var front := 0.
		var height := -1.
		for point in vertices:
			if point.z >= .185:
				front = maxf(front, point.z)
				height = maxf(height, point.y)
		check(front >= .215 and height > -.06 and height < -.031, item.id + " detached toe guard")
	if part == "cloak":
		var uvs: PackedVector2Array = surface[Mesh.ARRAY_TEX_UV2]
		check(uvs.size() == vertices.size(), item.id + " broken embroidery")
		var faces: PackedInt32Array = surface[Mesh.ARRAY_INDEX]
		var normals: PackedVector3Array = surface[Mesh.ARRAY_NORMAL]
		check(faces.size() > vertices.size()*4, item.id + " split pleats")
		check(normals.size() == vertices.size(), item.id + " missing normals")
		var collar := 0.
		var hem := 0.
		for i in vertices.size():
			if uvs[i].y == 0.:
				collar = maxf(collar, absf(vertices[i].x))
			if uvs[i].y == 1.:
				hem = maxf(hem, absf(vertices[i].x))
			if not normals[i].is_normalized() or normals[i].z >= 0.:
				check(false, item.id + " inverted normal at " + str(uvs[i]))
				break
		check(hem > collar * 1.5, item.id + " ungathered cloak")
		for i in range(0,faces.size(),3):
			var a := vertices[faces[i]]
			var b := vertices[faces[i+1]]
			var c := vertices[faces[i+2]]
			if (b-a).cross(c-a).z >= 0.:
				check(false, item.id + " reversed hem at " + str(uvs[faces[i]]))
				break
	count += 1
	return hash(vertices)


func test_keepsakes(root: String) -> void:
	var path := root.path_join("shared/field_memories.json")
	var stories: Array = JSON.parse_string(FileAccess.get_file_as_string(path))
	var relics := preload("res://field_relics.gd")
	var hud := preload("res://field_hud.gd")
	var shapes := {}
	var icons := {}
	for story in stories:
		var key: String = story.chapters.back().keepsake.icon
		var icon := relics.gear_icon({"slot": "charm", "role": "Tank", "icon": key}, null)
		check(icon != null and icon == hud.ART.get(key) and not icons.has(icon), key + " icon")
		icons[icon] = true
		var mesh := relics.KEEPSAKE_MESH.for_icon(key)
		if not mesh:
			check(false, key + " missing model")
			continue
		check(mesh == relics.KEEPSAKE_MESH.for_icon(key), key + " rebuilt on every fit")
		check(mesh.get_surface_count() == 1, key + " extra draw calls")
		var bounds := mesh.get_aabb()
		check(bounds.is_finite() and bounds.size.y < .36 and bounds.size.y > .14, key + " belt fit")
		var shape := hash(mesh.get_faces())
		check(not shapes.has(shape), key + " repeated model")
		shapes[shape] = true
	check(shapes.size() == relics.KEEPSAKES.size(), "unassigned keepsake")
	check(relics.KEEPSAKE_MESH.for_icon("charm") == null, "ordinary trinket replaced")
	print(shapes.size(), " companion keepsakes")


func test_supplies(materials: Array) -> void:
	var relics := preload("res://field_relics.gd")
	var distinct := {}
	var atlas := relics.SUPPLIES.get_image()
	for item in materials:
		var icon := relics.gear_icon(item, null) as AtlasTexture
		if not icon:
			check(false, "Missing art for " + item.id)
			continue
		check(relics.gear_icon(item, null) == icon, "Rebuilt " + item.id)
		var image := atlas.get_region(Rect2i(icon.region))
		image.resize(36, 36, Image.INTERPOLATE_LANCZOS)
		var pixels := hash(image.get_data())
		check(not image.is_invisible() and not distinct.has(pixels), "Repeated art for " + item.id)
		distinct[pixels] = true
	check(distinct.size() == relics.SUPPLY_ORDER.size(), "Unassigned supply art")
	check(relics.supply_icon("", relics.SUPPLIES) == relics.SUPPLIES, "Missing fallback")
	print(distinct.size(), " distinct material icons at bag size")


func test_portraits() -> void:
	var relics := preload("res://field_relics.gd")
	var careers := preload("field_career_data.gd")
	var cards := careers.classes(careers.roster())
	var atlas := relics.fitted.get_image()
	var sizes := {}
	for id in cards:
		var card: Dictionary = cards[id]
		for slot in ["main_hand", "off_hand"]:
			var item := {"slot": slot, "form": card.starter_prop}
			if id in relics.REGALIA:
				item.regalia = id
			var label: String = card.title + " " + slot
			var icon := relics.gear_icon(item, null) as AtlasTexture
			check(icon != null and icon == relics.gear_icon(item, null), label + " missing or uncached")
			if not icon:
				continue
			var region := atlas.get_region(Rect2i(icon.region))
			region.resize(36, 36, Image.INTERPOLATE_LANCZOS)
			var pixels := hash(region.get_data())
			check(not region.is_invisible() and not sizes.has(pixels), label + " repeated portrait")
			sizes[pixels] = label
	check(sizes.size() == 2 * relics.REGALIA.size(), "missing hand portraits")
	check(relics.gear_icon({"slot": "off_hand"}, relics.SUPPLIES) == relics.SUPPLIES, "unassigned hand fallback")
	for model in relics.STARTERS:
		var icon := relics.starter_icon(model, null) as AtlasTexture
		check(icon != null and icon == relics.starter_icon(model, null), model + " missing starter")
		var region := atlas.get_region(Rect2i(icon.region))
		region.resize(36, 36, Image.INTERPOLATE_LANCZOS)
		var pixels := hash(region.get_data())
		check(not region.is_invisible() and not sizes.has(pixels), model + " duplicate starter")
		sizes[pixels] = model
	print(sizes.size(), " distinct weapon and off-hand portraits at bag size")


func test_regalia(grades: int) -> void:
	var careers := preload("field_career_data.gd")
	var cards := careers.classes(careers.roster())
	for level in [1, 4, 8]:
		for grade in grades:
			var shapes := {}
			for card in cards.values():
				var form: String = card.starter_prop
				if form not in ["Linden", "Starfall", "Briarhook", "Craghammer", "Stonecut", "Longbow"]:
					continue
				var row := {"id": card.title, "form": form, "level": level, "role": card.role}
				var shape := geometry("main_hand", row, grade, card.title)
				check(not shapes.has(shape), "%s and %s share fittings at %d/%d" % [card.title, shapes.get(shape, ""), level, grade])
				shapes[shape] = card.title


func _initialize() -> void:
	var root: String = get_script().resource_path.get_base_dir().get_base_dir()
	test_keepsakes(root)
	test_portraits()
	var path := root.path_join("shared/field_economy.json")
	var library: Dictionary = JSON.parse_string(FileAccess.get_file_as_string(path))
	test_supplies(library.materials)
	test_regalia(library.rarities.size())
	var gloves := {}
	for fabric in Smith.FABRIC:
		var sample := {"id": fabric, "role": "Tank", "armor_type": fabric}
		var shape := geometry("hands", sample, 0)
		check(not gloves.has(shape), fabric + " repeated glove shape")
		gloves[shape] = fabric
	var rows: Array = library.equipment
	check(not rows.is_empty(), "empty equipment table")
	for row in rows:
		var parts := [row.slot]
		match row.slot:
			"feet":
				parts = ["feet", "slipper", "fluke"]
			"legs":
				parts = ["apron" if row.get("armor_type") == "Cloth" else "legs", "tail"]
		for part in parts:
			test_part(row, part, library.rarities.size())
	var shapes := {}
	for family in Smith.LIVERIES:
		var mantle := {"id": family, "set_name": family, "level": 8}
		var shape := geometry("cloak", mantle, 3)
		check(not shapes.has(shape), family + " repeated cloak cut")
		shapes[shape] = family
	print(count, " models from ", rows.size(), " items and ", shapes.size(), " mantle cuts")
	quit(int(failed))


func test_part(row: Dictionary, part: String, grades: int) -> void:
	# Hash positions only. A color, shader, UV or stat change cannot pass.
	var forms := {}
	for level in [1, 4, 8]:
		for grade in grades:
			var sample: Dictionary = row.duplicate()
			sample.level = level
			var shape := geometry(part, sample, grade)
			check(
				not forms.has(shape),
				"%s: repeated geometry at level %d, %s" % [row.id + "/" + part, level, grade]
			)
			forms[shape] = true
	var upgraded: Dictionary = row.duplicate()
	upgraded.merge({"level": 8, "upgrade": 3, "gem": "test", "enchant": "test"}, true)
	var elite := geometry(part, upgraded, 5)
	if part != "cloak":
		check(not forms.has(elite), row.id + "/" + part + " missing upgraded setting")
