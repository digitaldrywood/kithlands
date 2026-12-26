extends RefCounted
## Fit independent gear to the imported character anchors. Keep the original
## limb meshes for swaps, while the skeleton retains control of every pivot.
const FINISH := preload("res://field_finish.gd")
const SMITH := preload("res://field_ornaments.gd")
const HEAD := preload("res://headwear.gd")
const ONE := Vector3.ONE
# Same palm scales and pivot as art/forge_kin.py and facial_motion.fingers.
const HAND_SIZE := {
	"mira": .85, "vara": .86, "brin": 1.03, "sol": 1.06, "kest": .9, "fenn": .84, "oren": 1.2,
}
const FOREARM := Vector3(.068, -.932, .36)
const PALM := Vector3(.036, -.323, .132)
const GRIP := Vector3(-.024, -.323, .132)
const LIMIT := 192

static var _library := {}
static var _buff_hide: StandardMaterial3D
var _paint: Material
var _root: MeshInstance3D
var _ordinary := {}
var _lining: Array[MeshInstance3D] = []
var _boots: Array[MeshInstance3D] = []
var _greaves: Dictionary[MeshInstance3D, int] = {}
var _gaiters := false
var _wrists := {}
var _sleeves: Array[MeshInstance3D] = []
var _anchors: Array[Dictionary] = []
var _left: MeshInstance3D
var _draw_hand: MeshInstance3D
var _rig: Skeleton3D
var _loop := Vector3.ZERO
var _tilt := Basis.IDENTITY
var _healer := false
var tank_shield := false
var _carried: Transform3D
var _offering := false
var helmet: MeshInstance3D
var _head: MeshInstance3D
var _wearer := ""
var _coat: Vector3
var _grip: Skeleton3D
var _fingers: Dictionary[Node3D, Transform3D] = {}


static func _palm_roots(points: PackedVector3Array, triangles: PackedInt32Array) -> Dictionary:
	var edges := {}
	var connected := {}
	var queue: Array[Vector3] = []
	for i in range(0, triangles.size(), 3):
		var a := points[triangles[i]]
		var b := points[triangles[i + 1]]
		var c := points[triangles[i + 2]]
		if maxf(a.y, maxf(b.y, c.y)) <= -.298 or minf(a.y, minf(b.y, c.y)) >= -.251:
			continue
		for p: Vector3 in [a, b, c]:
			if p.y <= -.298 and not connected.has(p):
				connected[p] = true
				queue.append(p)
			if p.y < -.251:
				if not edges.has(p):
					edges[p] = []
				edges[p].append_array([a, b, c])
	while not queue.is_empty():
		var point := queue.pop_back() as Vector3
		for neighbor: Vector3 in edges[point]:
			if neighbor.y < -.251 and not connected.has(neighbor):
				connected[neighbor] = true
				queue.append(neighbor)
	return connected


static func _weighted_grip(source: ArrayMesh) -> ArrayMesh:
	if source.has_meta(&"_weighted_grip"):
		var existing: ArrayMesh = source.get_meta(&"_weighted_grip").get_ref()
		if existing:
			return existing
	var mesh := ArrayMesh.new()
	mesh.blend_shape_mode = source.blend_shape_mode
	for i in source.get_blend_shape_count():
		mesh.add_blend_shape(source.get_blend_shape_name(i))
	for i in source.get_surface_count():
		var data := source.surface_get_arrays(i)
		var points: PackedVector3Array = data[Mesh.ARRAY_VERTEX]
		var roots := _palm_roots(points, data[Mesh.ARRAY_INDEX])
		var indices := PackedInt32Array()
		var weights := PackedFloat32Array()
		indices.resize(points.size() * 4)
		weights.resize(points.size() * 4)
		for j in points.size():
			var bend := float(points[j].y <= -.298)
			if roots.has(points[j]):
				bend = smoothstep(.251, .298, -points[j].y)
			indices[j * 4 + 1] = 1
			weights[j * 4] = 1. - bend
			weights[j * 4 + 1] = bend
		data[Mesh.ARRAY_BONES] = indices
		data[Mesh.ARRAY_WEIGHTS] = weights
		mesh.add_surface_from_arrays(Mesh.PRIMITIVE_TRIANGLES, data, source.surface_get_blend_shape_arrays(i))
		mesh.surface_set_material(i, source.surface_get_material(i))
	source.set_meta(&"_weighted_grip", weakref(mesh))
	return mesh


func _bind_grip(wrist: MeshInstance3D, center: Vector3) -> void:
	_grip = Skeleton3D.new()
	_grip.name = "Grip"
	wrist.add_child(_grip)
	_grip.add_bone("Forearm")
	_grip.add_bone("Palm")
	_grip.set_bone_parent(1, 0)
	_grip.set_bone_rest(1, Transform3D(Basis.IDENTITY, center))
	_grip.reset_bone_poses()
	wrist.mesh = _weighted_grip(wrist.mesh)
	wrist.skin = _grip.create_skin_from_rest_transforms()
	wrist.skeleton = wrist.get_path_to(_grip)


func align_grip(weapon: MeshInstance3D) -> void:
	var rotation := Quaternion.IDENTITY
	if weapon.visible and weapon.mesh:
		rotation = Quaternion(Vector3.BACK, weapon.basis.y.normalized())
	_grip.set_bone_pose_rotation(1, rotation)
	var basis := Basis(rotation)
	var pivot := weapon.position
	var correction := Transform3D(basis, pivot - basis * pivot)
	for piece in _fingers:
		piece.transform = correction * _fingers[piece]


func hand_size() -> float:
	return HAND_SIZE.get(_wearer, 1.)


func attach(root: MeshInstance3D, paint: Material, hand: Node3D, charm: Node3D) -> void:
	_root = root
	for n in _root.get_parent().get_children():
		if n is Skeleton3D:
			_rig = n
			break
	_paint = paint
	_coat = root.get_node("Coat").scale
	var mantle: MeshInstance3D = root.get_node("Mantle")
	_ordinary[mantle] = mantle.mesh
	var cape := _mount(mantle, "cloak", _coat)
	if root.has_node("Tail"):
		cape.scale.y *= .64
	var head: MeshInstance3D = root.get_node("Cowl")
	_head = head
	var kind := root.get_parent().scene_file_path.get_file().get_basename()
	_wearer = kind
	var fit: Vector3 = HEAD.FIT.get(kind, HEAD.FIT.hero)
	helmet = _mount(head, "head", Vector3(fit.y / .12, minf(1.29, fit.y / .12), fit.z / .12))
	helmet.position = Vector3.UP * (fit.x + (.019 if kind == "brin" else 0.))
	if kind == "oren":
		# The antler span is wider than the skull below it.
		helmet.scale *= Vector3(.84, .94, .86)
	# The chain rests on both the base fabric and the detachable yoke.
	_mount(root, "body", _coat)
	_mount(root, "neck", _coat)
	_mount(root, "waist", _coat)
	_mount(charm, "charm")
	_mount(hand, "main_hand")
	_mount(root, "legs", _coat, "apron")
	if root.has_node("Tail"):
		_mount(root.get_node("Tail"), "legs", ONE, "tail")
		_mount(root.get_node("Tail/Fluke"), "feet", ONE, "fluke")
	for side in ["L", "R"]:
		var sign_x := 1. if side == "R" else -1.
		var flip := Vector3(sign_x, 1, 1)
		var arm: MeshInstance3D = root.get_node("Glove" + side)
		var wrist: MeshInstance3D = arm.get_node("Wrist" + side)
		var sleeve: MeshInstance3D = arm.get_node("Right" if side == "R" else "Left")
		_sleeves.append(sleeve)
		_mount(arm, "shoulders", flip * sleeve.scale)
		if side == "R":
			_bind_grip(wrist, hand.position)
		_lining.append(wrist)
		_wrists[wrist] = wrist.mesh
		var size := hand_size()
		for slot in ["hands", "ring_1" if side == "L" else "ring_2"]:
			var piece := _mount(wrist, slot, flip * size)
			piece.position = PALM * flip * (1. - size)
			if side == "R":
				_fingers[piece] = piece.transform
		var bracer := _mount(wrist, "wrists", flip)
		var along := -FOREARM.normalized()
		var face := Vector3(1., 0., 1.).slide(along).normalized()
		bracer.basis = bracer.basis * Basis(along.cross(face) * size, along, face * size)
		if side == "L":
			_draw_hand = wrist
			_left = _mount(wrist, "off_hand")
		if not root.has_node("Tail"):
			_fit_boot(side)


func _fit_boot(side: String) -> void:
	var thigh: MeshInstance3D = _root.get_node("Thigh" + side)
	_ordinary[thigh] = thigh.mesh
	var width := clampf(absf(thigh.position.x) / .114, .87, 1.13)
	_mount(thigh, "legs", Vector3(width, 1, width))
	var skeleton := _rig
	# The original boots are hidden after skinning. Use the active shin and
	# sole bones so the greave and toe move independently, even at foot plant.
	if not skeleton:
		return
	var stock := skeleton.get_node("ArticulatedBoot" + side) as MeshInstance3D
	_lining.append(stock)
	_boots.append(stock)
	for prefix in ["Boot", "Sole"]:
		var link := BoneAttachment3D.new()
		link.name = "Dress" + prefix + side
		skeleton.add_child(link)
		link.bone_idx = skeleton.find_bone(prefix + side)
		var shin: bool = prefix == "Boot"
		_mount(link, "feet", Vector3(width, 1., width), "feet" if shin else "slipper")
		if shin:
			_anchors.back().sole = skeleton.find_bone("Sole" + side)


func _bend_cuffs() -> void:
	for pin in _greaves:
		var fit := pin.basis
		var inverse := fit.inverse()
		var foot := _rig.get_bone_pose(_greaves[pin])
		var boot := pin.material_override as ShaderMaterial
		boot.set_shader_parameter("ankle_bend", inverse * foot.basis * fit)
		if not _gaiters:
			var bend := Basis(_rig.get_bone_pose_rotation(pin.get_parent().bone_idx).inverse())
			boot.set_shader_parameter("knee_bend", inverse * bend * fit)


func _mount(pivot: Node3D, slot: String, fit := ONE, part := "") -> MeshInstance3D:
	var pin := MeshInstance3D.new()
	pin.name = "Fitted" + slot.capitalize().replace(" ", "")
	pin.scale = fit
	pin.material_override = _paint
	if part == "apron":
		var overlay := _paint.duplicate() as ShaderMaterial
		overlay.set_shader_parameter("apron", true)
		pin.material_override = overlay
	pin.visible = false
	pivot.add_child(pin)
	_anchors.append({"part": part if part else slot, "slot": slot, "node": pin})
	return pin


func _cover(found: bool) -> void:
	var ornament := _head.get_node_or_null("Headwear")
	if ornament:
		ornament.visible = not found and ornament.mesh != null


func fit(
	items: Dictionary, armor: String, role: String, tints: Dictionary, accent: Color, starter := "",
	quiver: MeshInstance3D = null, career := ""
) -> void:
	var buckler := starter == "Stonecut" and not items.has("off_hand")
	if buckler:
		items = items.duplicate()
		items.off_hand = {"role": role, "form": starter, "rarity": "common"}
	_cover(items.has("head"))
	var robed := armor == "Cloth"
	for sleeve in _sleeves:
		sleeve.visible = not items.has("shoulders")
	for pivot in _ordinary:
		if pivot.name == "Mantle":
			pivot.mesh = null if items.has("cloak") else _ordinary[pivot]
			pivot.visible = items.has("cloak") or armor in ["", "Plate", "Mail"]
		else:
			# Stock armored thighs penetrate every coat, even the plate fauld.
			if items.has("legs") and not robed:
				pivot.mesh = null
			elif armor:
				var shapes := preload("res://field_costume.gd").shapes
				pivot.mesh = shapes.PlateThigh if armor == "Plate" else shapes.TravelThigh
			else:
				pivot.mesh = _ordinary[pivot]
			FINISH.cover(pivot)
	for boot in _boots:
		boot.visible = not items.has("feet")
	for joint in _wrists:
		var original: ArrayMesh = _wrists[joint]
		var target := _hand_only(original) if items.has("wrists") else original
		if joint.mesh != target:
			joint.mesh = target
			for surface in target.get_surface_count():
				joint.set_surface_override_material(surface, null)
	_line_cuffs(armor in ["Cloth", "Leather"])
	var carried_on_back: bool = quiver != null and items.get("off_hand", {}).get("form", "") == "Longbow"
	tank_shield = role == "Tank" and items.has("off_hand")
	var support := quiver if carried_on_back else _draw_hand
	if _left.get_parent() != support:
		_left.reparent(support, false)
	var guard_offset := SMITH.GUARD_OFFSET
	_left.position = GRIP
	_left.rotation = Vector3(.4, .0, -.2)
	if role == "Tank" or items.get("off_hand", {}).get("form", "") == "Stonecut":
		if role == "Tank":
			guard_offset += Basis.from_euler(SMITH.SHIELD_TILT).z * .026 * maxf(0., hand_size() - 1.)
			_left.position += guard_offset + Vector3.RIGHT * (.024 * (hand_size() - 1.))
		else:
			_left.position += SMITH.SHIELD_OFFSET
		_left.rotation = SMITH.SHIELD_TILT
	_healer = role == "Healer"
	var book: bool = (
		_healer
		and items.get("off_hand", {}).get("form", "") not in ["Briarhook", "Tideflask", "Stonecut"]
	)
	_left.set_meta("cast_book", book)
	if book:
		_left.position += SMITH.BOOK_OFFSET
		_left.rotation = SMITH.BOOK_TILT
	if carried_on_back:
		_left.position = Vector3(-.15, .0, -.105 if career == "Skald" else -.077)
		_left.rotation = Vector3(0., PI, 0.) if career == "Skald" else Vector3(0., PI, 1.35)
	_carried = _left.transform
	_loop = _carried.affine_inverse() * GRIP
	_tilt = Basis.from_euler(Vector3(-1.23, -.45, .07) if book else Vector3(.11, .31, -.04))
	_offering = false
	_greaves.clear()
	_gaiters = robed
	for anchor in _anchors:
		var pin: MeshInstance3D = anchor.node
		var item: Dictionary = items.get(anchor.slot, {})
		pin.visible = false
		pin.mesh = null
		if item.is_empty():
			continue
		if anchor.slot == "charm" and item.get("icon", "").begins_with("keepsake_"):
			continue
		if (
			(anchor.part == "apron" and (not robed or _root.has_node("Tail")))
			or (robed and anchor.part == "legs")
		):
			continue
		var section: String = "gaiter" if robed and anchor.part == "feet" else anchor.part
		if buckler and section == "off_hand":
			section = "buckler"
		elif section == "off_hand" and career == "Ironbound" and item.get("form") == "Craghammer":
			section = "iron_bulwark"
		elif carried_on_back and section == "off_hand" and career == "Skald":
			section = "revel_horn"
		var rarity := maxi(0, tints.keys().find(item.rarity))
		var profile := _wearer if section in ["head", "buckler"] else ""
		if section == "main_hand" and career in ["Oathkeeper", "Skald", "Ironbound"]:
			profile = career
		var key := [
			section,
			profile,
			role,
			item.get("form", ""),
			item.get("set_name", ""),
			item.get("armor_type", ""),
			rarity,
			SMITH.level_tier(item),
			item.get("upgrade", 0),
			item.get("gem", ""),
			item.get("enchant", "")
		]
		if anchor.part == "off_hand" and role == "Tank":
			key.append(guard_offset)
		if anchor.part == "neck":
			var chest := _root.get_node("FittedBody") as MeshInstance3D
			key.append([armor, chest.mesh.get_instance_id() if chest.mesh else 0])
		if not _library.has(key):
			if _library.size() >= LIMIT:
				_library.erase(_library.keys()[0])
			var smith := SMITH.new()
			smith.guard_offset = guard_offset
			if anchor.part == "neck":
				smith.fit_chain(_root.get_node("Coat").mesh, _root.get_node("FittedBody").mesh)
			_library[key] = smith.build(
				section,
				item,
				rarity,
				Color(tints.get(item.rarity, tints.common)),
				accent,
				profile
			)
		if section == "shoulders" and pin.material_override == _paint:
			var sleeve := _paint.duplicate() as ShaderMaterial
			sleeve.set_shader_parameter("sleeve_scale", Vector3(pin.basis.x.x, pin.basis.y.y, pin.basis.z.z))
			pin.material_override = sleeve
			pin.extra_cull_margin = .11
		elif section in ["feet", "gaiter"]:
			if pin.material_override == _paint:
				var boot := _paint.duplicate() as ShaderMaterial
				boot.set_shader_parameter("fitted_boot", true)
				boot.set_shader_parameter("ankle_pivot", pin.transform.affine_inverse() * _rig.get_bone_rest(anchor.sole).origin)
				boot.set_shader_parameter("boot_scale_sq", pin.scale * pin.scale)
				pin.material_override = boot
				pin.extra_cull_margin = .1
			if robed:
				pin.material_override.set_shader_parameter("knee_bend", Basis.IDENTITY)
			_greaves[pin] = anchor.sole
		pin.mesh = _library[key]
		pin.visible = true
	if not _greaves.is_empty():
		if not _rig.skeleton_updated.is_connected(_bend_cuffs):
			_rig.skeleton_updated.connect(_bend_cuffs)
		_bend_cuffs()
	elif _rig and _rig.skeleton_updated.is_connected(_bend_cuffs):
		_rig.skeleton_updated.disconnect(_bend_cuffs)


func back_accessory() -> bool:
	return _left != null and _left.mesh != null and _left.get_parent() != _draw_hand


func animate(working: bool) -> void:
	_left.visible = _left.mesh != null and (not working or back_accessory())
	if not _healer or not _rig or not _left.visible or not _rig.support.mending():
		if _offering:
			_left.transform = _carried
			_offering = false
		return
	# Keep a lantern hanging from its ring. Present the book face-up
	# about its hand loop, rather than spinning around the cover centre.
	_offering = true
	var wrist := _rig.get_bone_global_pose(_rig.find_bone("WristL"))
	var target := wrist.basis.inverse() * _tilt
	var basis := _carried.basis.slerp(target, _rig.support.weight)
	_left.transform = Transform3D(basis, GRIP - basis * _loop)


# Keep animated fingers and ankle skinning intact. These surfaces use the same
# color masks on the original rigs, without steel reflections on light outfits.
func _line_cuffs(light: bool) -> void:
	if not _buff_hide:
		_buff_hide = StandardMaterial3D.new()
		_buff_hide.vertex_color_use_as_albedo = true
		_buff_hide.albedo_texture = preload("res://assets/hero_Handworked leather.png")
		_buff_hide.albedo_color = Color("b57546")
		FINISH.detail(_buff_hide, "leather")
		_buff_hide.cull_mode = BaseMaterial3D.CULL_DISABLED
	for joint in _lining:
		FINISH.cover(joint)
		for i in joint.mesh.get_surface_count():
			var m := joint.mesh.surface_get_material(i)
			if light and m and m.resource_name == "steel":
				joint.set_surface_override_material(i, _buff_hide)


# Cuffs are baked into the rig together with the hand. Keep the animated
# palm and phalanges, discarding the original wrist trim, gem and fins.
# Preserve the blend shape arrays and their vertex indices for grip motion.
static func _hand_only(source: ArrayMesh) -> ArrayMesh:
	if source.has_meta(&"_hand_only"):
		return source.get_meta(&"_hand_only")
	var palm := ArrayMesh.new()
	palm.blend_shape_mode = source.blend_shape_mode
	for i in source.get_blend_shape_count():
		palm.add_blend_shape(source.get_blend_shape_name(i))
	for i in source.get_surface_count():
		var attrs := source.surface_get_arrays(i)
		var verts: PackedVector3Array = attrs[Mesh.ARRAY_VERTEX]
		var indices: PackedInt32Array = attrs[Mesh.ARRAY_INDEX]
		var cut := PackedInt32Array()
		for j in range(0, indices.size(), 3):
			var a := verts[indices[j]]
			var b := verts[indices[j + 1]]
			var c := verts[indices[j + 2]]
			# Keep the elbow cap inside the replacement sleeve.
			if maxf(a.y, maxf(b.y, c.y)) < -.23 or minf(a.y, minf(b.y, c.y)) > -.066:
				cut.append_array(indices.slice(j, j + 3))
		if cut.is_empty():
			continue
		attrs[Mesh.ARRAY_INDEX] = cut
		palm.add_surface_from_arrays(
			Mesh.PRIMITIVE_TRIANGLES, attrs, source.surface_get_blend_shape_arrays(i)
		)
		palm.surface_set_material(palm.get_surface_count() - 1, source.surface_get_material(i))
	source.set_meta(&"_hand_only", palm)
	return palm
