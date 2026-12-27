extends RefCounted
## Preserve all joint transforms while swapping the mesh on each animated pivot.
const FINISH := preload("res://field_finish.gd")
const OUTFITS := preload("res://assets/wardrobe.glb")
const APPRENTICE := preload("res://assets/career_mantles.glb")
# UV2.y on a robe identifies the dyed stole and linen. Preserve the
# original creases, edge wear and occlusion when matching the skirt.
const BOLTS := {
	"Ashfall": [Color("682028"), Color("ad6043")],
	"Highland": [Color("493151"), Color("947891")],
	"Foundry": [Color("4f2d26"), Color("a4744e")],
	"Glade": [Color("386359"), Color("b4cdb6")],
}
const OATH_GUARDS := {"brin": "FoundryOath", "rook": "HearthOath", "sol": "CloisterOath"}
const WATCH_GUARDS := {"brin": "QuarryWatch", "mira": "GladeWatch", "oren": "RootWatch"}
const FROST_GUARDS := {"kest": "RimePinion", "fenn": "ReefIce", "vara": "LedgerIce"}
const CLOTH_HEMS := {"mira": "Glade", "rook": "Ashfall", "sol": "Highland", "brin": "Foundry"}
const KEST_HEMS := {"Pine Hunter": "Falconer", "Frostblade": "Icewing", "Fen Druid": "Reedwing"}
const FAULD := 16
static var shapes := {}
static var caps := {}
static var _fitted := {}
var trims: Array[MeshInstance3D] = []
var original := {}
var pieces := {}
var mantle: Node3D
var cut := 0
var origin := ""
var skirt := ""


static func _index(scene: PackedScene) -> void:
	var rack := scene.instantiate()
	for part in rack.find_children("*", "MeshInstance3D", true, false):
		var label := str(part.name)
		var cap := scene == APPRENTICE or label.begins_with("Cap_")
		for i in part.mesh.get_surface_count():
			var mat := part.mesh.surface_get_material(i) as StandardMaterial3D
			if mat:
				mat.vertex_color_use_as_albedo = true
				if cap:
					FINISH.detail(mat, mat.resource_name)
		if cap:
			caps[label.trim_prefix("Cap_")] = part.mesh
		else:
			shapes[label] = part.mesh
	rack.free()


static func fit_origin(id: String) -> void:
	if shapes.is_empty():
		_index(OUTFITS)
		_index(APPRENTICE)
	if OUTFITS.resource_path.ends_with("/tailor_body.scn") and not _fitted.has(id):
		var path := "res://assets/tailor_%s.scn" % id
		if FileAccess.file_exists(path):
			_index(load(path))
			_fitted[id] = true


func bind(root: MeshInstance3D) -> void:
	origin = root.get_parent().scene_file_path.get_file().get_basename()
	fit_origin(origin)
	mantle = root.get_node("Mantle")
	var shoulder: Vector3 = root.get_node("GloveR").position
	var width := clampf(absf(shoulder.x) / .26, .81, 1.32)
	var height := shoulder.y / 1.492
	_attach(root, "Coat", Vector3(width, height, sqrt(width)))
	for side in ["Left", "Right"]:
		var arm: MeshInstance3D = root.get_node("Glove" + side.left(1))
		_attach(arm, side, Vector3(sqrt(width), height, sqrt(width)))
		# A fitted shoulder replaces the complete sleeve, including its class trim.
		var trim := MeshInstance3D.new()
		trim.name = "ApprenticeMantle"
		pieces[side].add_child(trim)
		trims.append(trim)


func specialize(title: String, armor: String, replaced: bool) -> void:
	var style := title.replace(" ", "")
	if title == "Oathkeeper":
		style = OATH_GUARDS.get(origin, style)
	elif title == "Mill Warden":
		style = WATCH_GUARDS.get(origin, style)
	elif title == "Frostblade":
		style = FROST_GUARDS.get(origin, style)
	var cap: Mesh = null if replaced or armor.is_empty() else caps.get(style)
	for trim in trims:
		trim.mesh = FINISH.mirrored(cap) if cap and trim == trims[0] else cap
		trim.visible = trim.mesh != null


func _attach(part: MeshInstance3D, label: String, fit: Vector3) -> void:
	original[part] = part.mesh
	var garment := MeshInstance3D.new()
	garment.name = label
	part.add_child(garment)
	garment.scale = fit
	pieces[label] = garment


# The three independent cuts match art/wardrobe.py. A cut removes complete
# triangles, including hidden buckles, tabs and piping, never the skin lining.
static func coverage(equipped: Dictionary) -> int:
	return (
		int(equipped.has("body")) + 2 * int(equipped.has("waist")) + 4 * int(equipped.has("legs"))
	)


# A real leg piece supplies its own silhouette and an apron needs its
# standard, matching lining. Shoulders, chest and belt remain independent.
func hemline(title: String, fabric: String, cuts: int) -> String:
	if cuts & 4:
		return ""
	if fabric == "Leather" and origin == "vara" and title == "Frostblade":
		return "Winterhide"
	if fabric == "Plate" and title == "Oathkeeper":
		return OATH_GUARDS.get(origin, "")
	if fabric == "Plate" and origin == "kest" and title == "Ironbound":
		return "Pinion"
	if fabric == "Leather" and origin == "kest":
		return KEST_HEMS.get(title, "")
	if fabric == "Cloth":
		return CLOTH_HEMS.get(origin, "")
	return ""


func dress(fabric: String, swimmer: bool, cuts := 0, hem := "") -> void:
	skirt = hem
	cut = cuts
	var active := shapes.has(fabric + "Coat")
	for joint in original:
		joint.mesh = null if active else original[joint]
	mantle.visible = not active or fabric in ["Plate", "Mail"]
	for label in pieces:
		var piece: MeshInstance3D = pieces[label]
		piece.mesh = shapes.get(fabric + label)
		if label == "Coat" and active and (swimmer or cut or skirt):
			piece.mesh = _pattern(fabric, piece.mesh, swimmer, cut, skirt)


# Only shorten the fabric below the sash. A whole-coat scale moves the
# neckline, squeezes clasps and leaves the crest hovering above the chest.
static func _pattern(fabric: String, source: Mesh, swimmer: bool, mask: int, hem := "") -> Mesh:
	var key := "%s/%d/%d/%s" % [fabric, int(swimmer), mask, hem]
	if hem and fabric == "Cloth":
		mask |= 4 | 8  # Replace both the stole ends and pleated lining.
	if fabric == "Plate" and OATH_GUARDS.find_key(hem) != null:
		mask |= FAULD
	if shapes.has(key):
		return shapes[key]
	var result := ArrayMesh.new()
	var taper := .38 if fabric == "Cloth" else .68
	for i in source.get_surface_count():
		var surface := source.surface_get_arrays(i)
		if mask and surface[Mesh.ARRAY_TEX_UV2] != null:
			var tags: PackedVector2Array = surface[Mesh.ARRAY_TEX_UV2]
			if BOLTS.has(hem) and source.surface_get_material(i).resource_name == "cloth":
				var fibers: PackedColorArray = surface[Mesh.ARRAY_COLOR]
				for v in tags.size():
					var dye := roundi(tags[v].y)
					if dye in [1, 2]:
						var cloth: Color = BOLTS[hem][dye - 1]
						var value := fibers[v].g / (.154 if dye == 1 else .69)
						fibers[v] = Color(cloth.srgb_to_linear() * value, 1.)
				surface[Mesh.ARRAY_COLOR] = fibers
			var indices: PackedInt32Array = surface[Mesh.ARRAY_INDEX]
			var keep := PackedInt32Array()
			for j in range(0, indices.size(), 3):
				if (roundi(tags[indices[j]].x) & mask) == 0:
					keep.append(indices[j])
					keep.append(indices[j + 1])
					keep.append(indices[j + 2])
			if keep.is_empty():
				continue
			surface[Mesh.ARRAY_INDEX] = keep
		var points: PackedVector3Array = surface[Mesh.ARRAY_VERTEX]
		var normals: PackedVector3Array = surface[Mesh.ARRAY_NORMAL]
		for j in points.size() if swimmer else 0:
			if points[j].y < .97:
				points[j].y = .97 + (points[j].y - .97) * taper
				normals[j].y /= taper
				normals[j] = normals[j].normalized()
		surface[Mesh.ARRAY_VERTEX] = points
		surface[Mesh.ARRAY_NORMAL] = normals
		result.add_surface_from_arrays(Mesh.PRIMITIVE_TRIANGLES, surface)
		result.surface_set_material(result.get_surface_count() - 1, source.surface_get_material(i))
	if hem:
		var panels: Mesh = shapes[hem]
		for i in panels.get_surface_count():
			result.add_surface_from_arrays(Mesh.PRIMITIVE_TRIANGLES, panels.surface_get_arrays(i))
			result.surface_set_material(result.get_surface_count() - 1, panels.surface_get_material(i))
	shapes[key] = result
	return result
