extends SceneTree
## Each wearer cycles through all legal starter sets. Check both the skirt
## shader and the attachment materials after every move between sets.
const ACTOR := preload("res://field_actor.gd")
const FINISH := preload("res://field_finish.gd")
var failed := false
var counts := {}


func _initialize() -> void:
	call_deferred("_run")


func _check(part: MeshInstance3D, coat := false) -> void:
	for index in part.mesh.get_surface_count():
		var source := part.mesh.surface_get_material(index) as StandardMaterial3D
		var kind := source.resource_name
		if kind not in FINISH.TILES:
			continue
		var tile: Texture2D = FINISH.TILES[kind]
		var mat := part.get_active_material(index)
		var ok := false
		if coat and mat is ShaderMaterial:
			ok = mat.get_shader_parameter("relief") == tile
		elif mat is StandardMaterial3D:
			ok = (
				mat.normal_enabled
				and mat.normal_texture == tile
				and mat.ao_texture == tile
				and mat.roughness_texture == tile
			)
			ok = (
				ok
				and mat.ao_texture_channel == BaseMaterial3D.TEXTURE_CHANNEL_BLUE
				and mat.roughness_texture_channel == BaseMaterial3D.TEXTURE_CHANNEL_ALPHA
			)
			if kind in ["steel", "ringmail"]:
				ok = ok and mat.metallic > .55
			elif kind in ["cloth", "leather", "skin"]:
				ok = ok and is_zero_approx(mat.metallic)
		if not ok:
			failed = true
			push_error("%s surface %d lost %s relief" % [part.name, index, kind])
		counts[kind] = counts.get(kind, 0) + 1


func _run() -> void:
	var shared: String = get_script().resource_path.get_base_dir().get_base_dir().path_join(
		"shared"
	)
	var roster: Array = JSON.parse_string(
		FileAccess.get_file_as_string(shared.path_join("field_roster.json"))
	)
	var classes := {}
	for row in roster:
		classes[row.trait] = row
	var kits := 0
	for hero in roster:
		var actor := ACTOR.new()
		root.add_child(actor)
		actor.spawn(
			{"hero_id": hero.id, "id": "test", "appearance": "121315", "x": 0., "z": 0.}, false
		)
		_check(actor.rig.find_child("Cowl", true, false))
		for path in hero.paths:
			var card: Dictionary = classes[path].duplicate()
			card.hero_id = hero.id
			card.starter_armor = card.get("starter_armor", card.armor_type)
			actor.attire.refresh([], card.role, card.title, card)
			for part in actor.attire._costume.pieces.values():
				_check(part, part.name == "Coat")
			kits += 1
		actor.free()
	for kind in ["cloth", "leather", "steel", "ringmail", "skin", "Obsidian"]:
		if not counts.has(kind):
			failed = true
			push_error("No finished surfaces tested for " + kind)
	print("Inspected %d starter outfits: %s" % [kits, counts])
	quit(1 if failed else 0)
