extends SceneTree

const CAREERS := preload("field_career_data.gd")
## Each wearer cycles through all legal starter sets. Check both the skirt
## shader and the attachment materials after every move between sets.
const ACTOR := preload("res://field_actor.gd")
const FINISH := preload("res://field_finish.gd")
var failed := false
var counts := {}
var hems := {}


func _elbows(actor, card: Dictionary) -> void:
	var panels: Array = actor.attire._gussets
	var expected: bool = card.starter_armor in ["Leather", "Mail", "Plate"]
	if panels.size() != 2:
		_fail("Missing elbow attachments on " + card.hero_id)
		return
	var shoulders := {
		"id": "test_shoulders", "slot": "shoulders", "role": card.role,
		"equipped": true, "rarity": "common", "armor_type": card.starter_armor,
	}
	for panel in panels:
		if panel.visible != expected:
			_fail("Incorrect elbow coverage on " + card.title)
		if panel.visible:
			var weights = panel.mesh.surface_get_arrays(0)[Mesh.ARRAY_TEX_UV2]
			if weights[0].x != 0. or weights[-1].x != 1.:
				_fail("Detached elbow edges on " + card.title)
	var shape: Mesh = panels[0]._sleeve.mesh
	actor.attire.refresh([shoulders], card.role, card.title, card)
	if panels[0].visible or panels[1].visible:
		_fail("Double sleeves on " + card.title)
	actor.attire.refresh([], card.role, card.title, card)
	for panel in panels:
		if panel.visible != expected or panels[0]._sleeve.mesh != shape:
			_fail("Shoulder swap changed the starter sleeve on " + card.title)


func _outlines(actor, card: Dictionary) -> void:
	var costume = actor.attire._costume
	if card.starter_armor != "Cloth" and card.hero_id != "kest" and card.title not in ["Oathkeeper", "Frostblade"]:
		return
	var name := "%s/%s" % [card.hero_id, card.title]
	var shape: Mesh = costume.pieces.Coat.mesh
	# Compare positions, ignoring colours, held items and shoulder accessories.
	var outline := hash(shape.get_faces())
	if hems.has(outline):
		_fail("Duplicate hem on " + name + " and " + hems[outline])
	hems[outline] = name
	if card.starter_armor == "Cloth" and card.hero_id != "fenn":
		actor.bones.robed = true
		for leg in actor.bones._legs:
			if leg.shoe.mesh.get_aabb().size.y < .32:
				_fail("Short shaft leaves a gap below " + name)
		var boots := {
			"id": "test_boot", "slot": "feet", "role": card.role,
			"equipped": true, "rarity": "common", "armor_type": card.starter_armor,
		}
		actor.attire.refresh([boots], card.role, card.title, card)
		for side in ["L", "R"]:
			var shaft = actor.bones.get_node("DressBoot" + side + "/FittedFeet")
			if not shaft.visible or not shaft.mesh or shaft.mesh.get_aabb().size.y < .29:
				_fail("Fitted shaft leaves a gap below " + name)
		actor.attire.refresh([], card.role, card.title, card)
		actor.bones.robed = false
	if card.hero_id in ["alden", "fenn"]:
		return
	if costume.skirt.is_empty():
		_fail("Missing regional garment on " + name)
	for slot in ["legs", "waist"]:
		var item := {
			"id": "tailor_" + slot, "slot": slot, "role": card.role,
			"equipped": true, "rarity": "common", "armor_type": card.starter_armor,
		}
		actor.attire.refresh([item], card.role, card.title, card)
		if costume.skirt.is_empty() != (slot == "legs"):
			_fail("Incorrect coverage on " + name + " " + slot)
		actor.attire.refresh([], card.role, card.title, card)
		if costume.pieces.Coat.mesh != shape:
			_fail("Changing " + slot + " failed to restore " + name)


func _fail(message: String) -> void:
	failed = true
	push_error(message)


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


func _check_stitches(label: String, mesh: Mesh) -> void:
	var links := {}
	var vertices := mesh.get_faces()
	for i in range(0, vertices.size(), 3):
		for j in 3:
			var at := vertices[i + j]
			if not links.has(at):
				links[at] = []
			links[at].append(vertices[i + (j + 1) % 3])
			links[at].append(vertices[i + (j + 2) % 3])
	var detached := 0
	for start in links.keys():
		if not links.has(start):
			continue
		var stack := [start]
		var size := 0
		while not stack.is_empty():
			var at: Vector3 = stack.pop_back()
			if links.has(at):
				stack.append_array(links[at])
				links.erase(at)
				size += 1
		if size <= 5:
			detached += 1
	if detached:
		_fail("%s has %d loose embroidery pieces" % [label, detached])


func _run() -> void:
	var roster := CAREERS.roster()
	var classes := CAREERS.classes(roster)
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
			_elbows(actor, card)
			_outlines(actor, card)
			kits += 1
		actor.free()
	var shapes: Dictionary = preload("res://field_costume.gd").shapes
	for label in ["Glade", "Ashfall", "Highland", "Foundry", "Falconer", "Icewing", "Reedwing", "Winterhide"]:
		_check_stitches(label, shapes[label])
	for kind in ["cloth", "leather", "steel", "ringmail", "skin", "Obsidian"]:
		if not counts.has(kind):
			failed = true
			push_error("No finished surfaces tested for " + kind)
	print("Distinct robe, Skyrill, Frostblade and Oathkeeper meshes: ", hems.size())
	print("Inspected %d starter outfits: %s" % [kits, counts])
	quit(1 if failed else 0)
