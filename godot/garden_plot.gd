extends RefCounted
## Render only the current Go crop snapshot, including after a save reload.
const CONTACT := preload("res://harvest_contact.gd")
const PRODUCE := {
	"flax": "Flax",
	"sage": "Sage",
	"blossom": "Moon",
	"sunroot": "Sunroot"
}
var _young := {}
var _fruit := {}
var _flax: Mesh


func mount(region: Node3D, site: Dictionary) -> Dictionary:
	var bed: MeshInstance3D
	var plant: MeshInstance3D
	var camp: bool = site.id == "plot"
	if camp:
		# Preserve the original hand-built ridges and the detailed camp flax.
		var garden := preload("res://assets/plot.glb").instantiate()
		var stems := preload("res://assets/crop.glb").instantiate()
		region.add_child(garden)
		region.add_child(stems)
		garden.position = Vector3(site.x, 0., site.z - 1.2)
		stems.position = garden.position
		bed = garden.find_child("plot", true, false)
		plant = stems.find_child("crop", true, false)
		_flax = plant.mesh
	else:
		bed = region.prop("Seedbed", site.x, site.z - .76)
		plant = region.prop("Flax", site.x, site.z - .76)
	plant.hide()
	CONTACT.attach(bed)
	# Copy the actual soil surface so the shade conforms to each furrow.
	var soil := MeshInstance3D.new()
	soil.mesh = bed.mesh
	soil.name = "RootShade"
	soil.visibility_range_end = bed.visibility_range_end
	soil.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
	var shade := ShaderMaterial.new()
	shade.shader = preload("res://garden_soil.gdshader")
	shade.set_shader_parameter(&"camp", camp)
	soil.material_override = shade
	soil.hide()
	bed.add_child(soil)
	return {"bed": bed, "plant": plant, "soil": soil}


func refresh(beds: Dictionary, library: Dictionary, materials: Dictionary, frame: Dictionary) -> void:
	if beds.is_empty():
		return
	for id in beds:
		var current := {}
		for crop in frame.get("crops", []):
			if crop.plot == id:
				current = crop
				break
		if id == "plot" and current.is_empty() and (frame.get("planted") or frame.get("ripe")):
			# Introductory snapshots predating individual seed records.
			current = {"id": "flax", "ripe": frame.get("ripe", false), "remaining": 1., "duration": 2.}
		_present(beds[id], current, id == "plot", library, materials)


func _present(
	record: Dictionary, crop: Dictionary, camp: bool, library: Dictionary, materials: Dictionary
) -> void:
	var plant: MeshInstance3D = record.plant
	var bed: MeshInstance3D = record.bed
	var soil: MeshInstance3D = record.soil
	var wet: bool = crop.get("watered", false)
	if not camp:
		var base: Mesh = library["Irrigated" if wet else "Seedbed"]
		if bed.mesh != base:
			bed.mesh = base
			soil.mesh = base
	plant.visible = not crop.is_empty()
	soil.visible = plant.visible
	if not plant.visible:
		return
	var seed: String = crop.id
	var original: bool = camp and crop.ripe and seed == "flax"
	var model: Mesh
	if not crop.ripe:
		if not _young.has(seed):
			_young[seed] = preload("res://crop_sprouts.gd").new(seed).build(seed)
		model = _young[seed]
	elif original:
		model = _flax
	elif seed in ["apple", "pumpkin"]:
		if not _fruit.has(seed):
			_fruit[seed] = (
				preload("res://crop_sprouts.gd").new(seed).orchard() if seed == "apple"
				else preload("res://ripe_squash.gd").new(seed).harvest()
			)
		model = _fruit[seed]
	else:
		model = library[PRODUCE.get(seed, "Flax")]
	var shade := soil.material_override as ShaderMaterial
	var changed: bool = record.get("model") != model
	if changed:
		record.model = model
		plant.mesh = model
		plant.material_override = null if original else materials.Craft
		shade.set_shader_parameter(&"footprint", CONTACT.footprint(model))
	var growth := clampf(1. - crop.remaining / maxf(.1, crop.duration), 0., 1.)
	var size := Vector3.ONE
	if not crop.ripe:
		size = Vector3(.66, .33, .66).lerp(Vector3.ONE, growth)
	if camp and not original:
		size *= Vector3(.79, .86, .68)
	if not changed and record.get("size") == size and record.get("wet") == wet:
		return
	record.size = size
	record.wet = wet
	var box := model.get_aabb()
	var floor_y := .126 if camp else .11
	plant.position.y = 0. if original else floor_y - maxf(0., box.position.y) * size.y
	plant.scale = size
	var width := maxf(box.size.x, box.size.z) + 2. * CONTACT.BORDER
	var center := box.get_center()
	shade.set_shader_parameter(&"area", Vector4(center.x, center.z, size.x, size.z))
	shade.set_shader_parameter(&"width", width)
	shade.set_shader_parameter(&"wet", wet)
