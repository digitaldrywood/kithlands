extends SceneTree

const COSTUME := preload("res://field_costume.gd")
var groups := {}
var failures := 0


func _collect(source: PackedScene, common: String, owners: Dictionary) -> void:
	var rack := source.instantiate()
	for part in rack.find_children("*", "MeshInstance3D", true, false):
		var key := str(part.name)
		var group: String = owners.get(key, common)
		if group != common and source == COSTUME.APPRENTICE:
			key = "Cap_" + key
		if not groups.has(group):
			groups[group] = {}
		groups[group][key] = part.mesh
	rack.free()


func _properties(material: Material) -> Dictionary:
	var result := {}
	for property in material.get_property_list():
		if property.usage & PROPERTY_USAGE_STORAGE:
			result[property.name] = material.get(property.name)
	return result


func _matches(source: ArrayMesh, actual: ArrayMesh) -> bool:
	var before: Array = source.get("_surfaces")
	var after: Array = actual.get("_surfaces")
	if before.size() != after.size() or before.is_empty():
		return false
	for i in before.size():
		if _properties(before[i].material) != _properties(after[i].material):
			return false
		before[i].erase("material")
		after[i].erase("material")
	return before == after


func _export(group: String, meshes: Dictionary) -> bool:
	var path := "res://assets/tailor_%s.scn" % group
	var rack := Node3D.new()
	rack.name = "Tailor"
	for key in meshes:
		var part := MeshInstance3D.new()
		part.name = key
		part.mesh = meshes[key]
		rack.add_child(part)
		part.owner = rack
	var scene := PackedScene.new()
	var error := scene.pack(rack)
	rack.free()
	if error != OK:
		return false
	var data: Dictionary = scene._bundled
	data.node_ids = PackedInt32Array(range(1, data.node_count + 1))
	scene._bundled = data
	var flags := ResourceSaver.FLAG_COMPRESS | ResourceSaver.FLAG_OMIT_EDITOR_PROPERTIES
	if ResourceSaver.save(scene, path, flags) != OK:
		return false
	for dependency in ResourceLoader.get_dependencies(path):
		if ".glb" in dependency:
			push_error("External mesh " + dependency)
			return false
	var saved := ResourceLoader.load(path, "PackedScene", ResourceLoader.CACHE_MODE_IGNORE) as PackedScene
	var check := saved.instantiate()
	var valid := check.get_child_count() == meshes.size()
	for part in check.get_children():
		if not _matches(meshes[str(part.name)], part.mesh):
			push_error("Changed fitting " + str(part.name))
			valid = false
	check.free()
	return valid


func _initialize() -> void:
	var stage := ProjectSettings.globalize_path("res://").trim_suffix("/")
	if stage.get_file() != "game" or not stage.get_base_dir().get_file().begins_with("expedition-"):
		push_error("Expected disposable expedition stage")
		quit(1)
		return
	var hems := {"Winterhide": "vara", "Pinion": "kest"}
	for hem in COSTUME.KEST_HEMS.values():
		hems[hem] = "kest"
	for table in [COSTUME.CLOTH_HEMS, COSTUME.OATH_GUARDS]:
		for id in table:
			hems[table[id]] = id
	var caps := {}
	for table in [COSTUME.OATH_GUARDS, COSTUME.WATCH_GUARDS, COSTUME.FROST_GUARDS]:
		for id in table:
			caps[table[id]] = id
	_collect(COSTUME.OUTFITS, "body", hems)
	_collect(COSTUME.APPRENTICE, "caps", caps)
	var civic := {}
	for id in groups:
		if id not in ["body", "caps"]:
			for piece in ["Wrap", "InstructorJacket", "InstructorWork"]:
				civic[id + piece] = "civic_" + id
	_collect(preload("res://assets/civic.glb"), "civic", civic)
	for key in civic:
		if not groups.get(civic[key], {}).has(key):
			push_error("Missing civic fitting " + key)
			failures += 1
	for group in groups:
		if not _export(group, groups[group]):
			push_error("Invalid wardrobe scene " + group)
			failures += 1
	print("Wardrobe scenes ", groups.size(), ", failures ", failures)
	quit(int(failures > 0))
