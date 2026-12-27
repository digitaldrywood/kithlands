extends SceneTree

const CAREERS := preload("field_career_data.gd")
## Each wearer cycles through all legal starter sets. Check both the skirt
## shader and the attachment materials after every move between sets.
const ACTOR := preload("res://field_actor.gd")
const FINISH := preload("res://field_finish.gd")
var failed := false
var counts := {}
var hems := {}
var worst_neck := 0.
var rigid_neck := 0.
var neck_count := 0


func _upper_sleeve(arrays: Array, title: String) -> void:
	var vertices: PackedVector3Array = arrays[Mesh.ARRAY_VERTEX]
	var normals: PackedVector3Array = arrays[Mesh.ARRAY_NORMAL]
	var indices = arrays[Mesh.ARRAY_INDEX]
	if indices == null:
		indices = range(vertices.size())
	var faces := 0
	var rings := [{}, {}]
	for i in range(0, indices.size(), 3):
		var face := [indices[i], indices[i + 1], indices[i + 2]]
		var low := 0
		var high := 0
		for j in face:
			low += int(is_equal_approx(vertices[j].y, -.204))
			high += int(is_equal_approx(vertices[j].y, .034))
		if low + high != 3 or low == 0 or high == 0:
			continue
		faces += 1
		for j in face:
			var point := vertices[j]
			var normal := normals[j]
			var ring: Dictionary = rings[int(point.y > 0.)]
			var center := Vector3(.049, -.204, -.011) if point.y < 0. else Vector3.UP * .034
			if not normal.is_normalized() or normal.dot((point - center).normalized()) < .92:
				_fail("Upper sleeve normal faces away from its radius on " + title)
				return
			if ring.has(point) and not normal.is_equal_approx(ring[point]):
				_fail("Faceted upper sleeve on " + title)
				return
			ring[point] = normal
	if faces != 36 or rings[0].size() != 18 or rings[1].size() != 18:
		_fail("Missing fitted upper sleeve rings on " + title)


func _fitted_cuff(panel, title: String) -> ShaderMaterial:
	var arm: Node3D = panel.get_parent()
	var cuff: MeshInstance3D = arm.get_node("FittedShoulders")
	var material := cuff.material_override as ShaderMaterial
	if not cuff.visible or not material:
		_fail("Missing fitted shoulder on " + title)
		return null
	var fit: Vector3 = material.get_shader_parameter("sleeve_scale")
	if not Basis.from_scale(fit).is_equal_approx(cuff.basis):
		_fail("Incorrect sleeve handedness on " + title)
	var pivot: Vector3 = material.get_shader_parameter("elbow_pivot")
	if not pivot.is_equal_approx(panel._wrist.position):
		_fail("Fitted shoulder missed the elbow on " + title)
	var arrays := cuff.mesh.surface_get_arrays(0)
	_upper_sleeve(arrays, title)
	var colors: PackedColorArray = arrays[Mesh.ARRAY_COLOR]
	var vertices: PackedVector3Array = arrays[Mesh.ARRAY_VERTEX]
	var normals: PackedVector3Array = arrays[Mesh.ARRAY_NORMAL]
	var folds := {}
	var rigid := false
	for index in colors.size():
		if colors[index].a >= .5:
			rigid = true
		else:
			folds[snappedf(vertices[index].y, .001)] = true
			if not normals[index].is_normalized():
				_fail("Degenerate sleeve normal on " + title)
	if folds.size() < 8 or not rigid:
		_fail("Missing graduated cuff or rigid cap on " + title)
	var rest: Quaternion = panel._wrist.quaternion
	for angle in [.18, 1.24, 1.85]:
		panel._wrist.quaternion = Quaternion(Vector3.RIGHT, angle)
		panel._bend()
		var actual: Vector4 = material.get_shader_parameter("elbow_flex")
		var target: Quaternion = panel._wrist.quaternion * panel._axis
		if target.w < 0.:
			target = -target
		if not actual.is_equal_approx(Vector4(target.x, target.y, target.z, target.w)):
			_fail("Cuff stopped following the wrist on " + title)
	panel._wrist.quaternion = rest
	panel._bend()
	return material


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
	var left := _fitted_cuff(panels[0], card.title)
	var right := _fitted_cuff(panels[1], card.title)
	if left == right:
		_fail("Coupled left and right cuffs on " + card.title)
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


func _check_tiles() -> void:
	var checked := {}
	var maps := FINISH.TILES.values()
	maps.append(preload("res://surfaces/pelt.png"))
	maps.append(preload("res://surfaces/bark.png"))
	for tile: Texture2D in maps:
		if checked.has(tile):
			continue
		checked[tile] = true
		var image := tile.get_image()
		if not image or not image.has_mipmaps():
			_fail("Missing mapped surface or mipmaps " + tile.resource_path)
			continue
		if image.is_compressed():
			image.decompress()
		var low := Vector4.ONE
		var high := Vector4.ZERO
		for y in range(0, image.get_height(), 5):
			for x in range(0, image.get_width(), 5):
				var pixel := image.get_pixel(x, y)
				var value := Vector4(pixel.r, pixel.g, pixel.b, pixel.a)
				low = low.min(value)
				high = high.max(value)
		var span := high - low
		print(tile.resource_path, " channel spans ", span)
		if span[span.min_axis_index()] < .01:
			_fail("Lost packed normal, cavity or roughness data " + tile.resource_path)


func _check(part: MeshInstance3D, coat := false, bark := false) -> void:
	for index in part.mesh.get_surface_count():
		var source := part.mesh.surface_get_material(index) as StandardMaterial3D
		var kind := source.resource_name
		if bark and kind in ["skin", "locks"]:
			kind = "bark"
		if kind != "bark" and kind not in FINISH.TILES:
			continue
		var tile: Texture2D = preload("res://surfaces/bark.png") if kind == "bark" else FINISH.TILES[kind]
		var mat := part.get_active_material(index)
		var ok := false
		if coat and mat is ShaderMaterial:
			ok = mat.get_shader_parameter("relief") == tile
		elif mat is StandardMaterial3D:
			ok = (
				mat.ao_enabled
				and mat.normal_enabled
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
			elif kind in ["cloth", "leather", "skin", "bark"]:
				ok = ok and is_zero_approx(mat.metallic)
		var arrays := part.mesh.surface_get_arrays(index)
		for channel in [Mesh.ARRAY_TEX_UV, Mesh.ARRAY_TANGENT, Mesh.ARRAY_NORMAL]:
			if arrays[channel] == null:
				_fail("%s %s missing channel %d" % [part.name, kind, channel])
		if mat is StandardMaterial3D and not mat.albedo_texture:
			if not mat.vertex_color_use_as_albedo or arrays[Mesh.ARRAY_COLOR] == null:
				_fail("%s %s missing albedo" % [part.name, kind])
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


func _check_neck(actor) -> void:
	var neck: MeshInstance3D = actor.bones.get_node_or_null("Throat")
	if not neck:
		_fail("Missing weighted throat on " + actor.kind)
		return
	_check(neck, false, actor.kind == "oren")
	var data := neck.mesh.surface_get_arrays(0)
	var points: PackedVector3Array = data[Mesh.ARRAY_VERTEX]
	var weights: PackedFloat32Array = data[Mesh.ARRAY_WEIGHTS]
	var joints: PackedInt32Array = data[Mesh.ARRAY_BONES]
	var unique := {}
	var anchored := 0
	var blended := 0
	var max_slide := 0.
	var rigid_slide := 0.
	var skull := neck.skin.get_bind_bone(0)
	var chest := neck.skin.get_bind_bone(1)
	var bones: Skeleton3D = actor.bones
	var rest := bones.get_bone_pose_rotation(skull)
	var start := bones.get_bone_global_pose(skull)
	bones.set_bone_pose_rotation(skull, Quaternion.from_euler(Vector3(.32, .65, -.18)))
	var turn := bones.get_bone_global_pose(skull)
	var collar := bones.get_bone_global_pose(chest) * neck.skin.get_bind_pose(1)
	for i in points.size():
		var p := points[i]
		var w := weights[4 * i]
		if absf(w + weights[4 * i + 1] - 1.) > .0001 or joints[4*i] != 0 or joints[4*i+1] != 1:
			_fail("Invalid throat weights on " + actor.kind)
			break
		if unique.has(p):
			continue
		unique[p] = w
		if w < .001:
			anchored += 1
			max_slide = maxf(max_slide, (start * p).distance_to(collar * p))
			rigid_slide = maxf(rigid_slide, (start * p).distance_to(turn * p))
		elif w < .999:
			blended += 1
	bones.set_bone_pose_rotation(skull, rest)
	var triangles: PackedInt32Array = data[Mesh.ARRAY_INDEX]
	var posed := PackedVector3Array()
	for i in points.size():
		posed.append((collar * points[i]).lerp(turn * points[i], weights[4 * i]))
	for i in range(0, triangles.size(), 3):
		var a := triangles[i]
		var b := triangles[i+1]
		var c := triangles[i+2]
		var original := (points[b] - points[a]).cross(points[c] - points[a])
		var bent := (posed[b] - posed[a]).cross(posed[c] - posed[a])
		if bent.dot(original) <= 0. or bent.length() < .3 * original.length():
			_fail("Inverted or collapsed neck triangle on " + actor.kind)
			break
	neck_count += 1
	worst_neck = maxf(worst_neck, max_slide)
	rigid_neck = maxf(rigid_neck, rigid_slide)
	if unique.size() != 252 or anchored != 56 or blended != 140 or max_slide > .0001 or rigid_slide < .04:
		_fail("Broken neck binding on " + actor.kind)


func _check_head_turn(actor: Node3D) -> void:
	actor.set_process(false)
	actor.set_headwear("laurel")
	var head := actor.rig.find_child("Cowl", true, false) as MeshInstance3D
	var neck := actor.bones.get_node("Throat") as MeshInstance3D
	var bones: Skeleton3D = actor.bones
	var chest := bones.find_bone("Traveler")
	var skull := bones.find_bone("Cowl")
	var shapes := {}
	for step in [0., .5, 1., -.5, -1., 0.]:
		bones.set_bone_pose_rotation(chest, Quaternion.from_euler(Vector3(-.24, .13, -.08) * step))
		bones.set_bone_pose_rotation(skull, Quaternion.from_euler(Vector3(.27, .68, .15) * step))
		await process_frame
		var mount := bones.global_transform * bones.get_bone_global_pose(skull) * neck.skin.get_bind_pose(0)
		if not head.global_transform.is_equal_approx(mount):
			_fail(actor.kind + " detached from weighted throat")
		for piece: Node3D in [head, head.get_node("Headwear"), head.get_node_or_null("Expression")]:
			if not piece:
				continue
			var metric := piece.global_basis.transposed() * piece.global_basis
			if not shapes.has(piece):
				shapes[piece] = metric
			elif not metric.is_equal_approx(shapes[piece]):
				_fail(actor.kind + " deformed " + piece.name + " while turning")


func _run() -> void:
	_check_tiles()
	var roster := CAREERS.roster()
	var classes := CAREERS.classes(roster)
	var kits := 0
	for hero in roster:
		for appearance in ["000000", "100000", "210420", "333210"]:
			var sample := ACTOR.new()
			root.add_child(sample)
			sample.spawn({"hero_id": hero.id, "id": "trial", "appearance": appearance, "x": 0., "z": 0.}, false)
			_check_neck(sample)
			await _check_head_turn(sample)
			sample.free()
		var actor := ACTOR.new()
		root.add_child(actor)
		actor.spawn(
			{"hero_id": hero.id, "id": "test", "appearance": "121315", "x": 0., "z": 0.}, false
		)
		_check(actor.rig.find_child("Cowl", true, false), false, hero.id == "oren")
		_check_neck(actor)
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
	for kind in ["cloth", "leather", "steel", "ringmail", "skin", "bark", "Obsidian"]:
		if not counts.has(kind):
			failed = true
			push_error("No finished surfaces tested for " + kind)
	print("Checked %d necks, worst collar drift %.6f m vs %.6f m rigid" % [neck_count, worst_neck, rigid_neck])
	print("Distinct robe, Skyrill, Frostblade and Oathkeeper meshes: ", hems.size())
	print("Inspected %d starter outfits: %s" % [kits, counts])
	quit(1 if failed else 0)
