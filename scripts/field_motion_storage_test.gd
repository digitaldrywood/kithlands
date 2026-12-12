extends SceneTree
## Compare the field rig with a simultaneous inspection rig.
## godot --headless --path godot --script "$PWD/scripts/field_motion_storage_test.gd"
const ACTOR := preload("res://field_actor.gd")
const FOUNDERS := ["alden", "brin", "fenn", "kest", "mira", "oren", "rook", "sol", "vara"]
var failures := 0
var morph_bytes := 0
var boot_bytes := 0
var slim_bytes := 0


func _initialize() -> void:
	call_deferred("_run")


func _check(condition: bool, message: String) -> void:
	if not condition:
		failures += 1
		push_error(message)


func _run() -> void:
	for hero in FOUNDERS:
		_trial(hero, false)
	for kind in ACTOR.HEIGHTS:
		_trial(kind, true)
	print(
		"Motion buffers, bytes per roster: morph ", morph_bytes,
		", boots ", boot_bytes, ", robe cut ", slim_bytes, ", failures ", failures
	)
	quit(1 if failures else 0)


func _trial(kind: String, enemy: bool) -> void:
	var a := ACTOR.new()
	var b := ACTOR.new()
	var info := {"x": 0., "z": 0., "id": "live"}
	info["kind" if enemy else "hero_id"] = kind
	root.add_child(a)
	root.add_child(b)
	a.spawn(info, enemy)
	info.id = "inspection"
	b.spawn(info, enemy)
	if enemy:
		_check(a.body.mesh == b.body.mesh and a._creature != b._creature, kind + " body")
	else:
		_check(a.bones != b.bones, kind + " skeleton")
		for piece in ["Expression", "WristL", "WristR"]:
			var src := a.rig.find_child(piece, true, false) as MeshInstance3D
			var dst := b.rig.find_child(piece, true, false) as MeshInstance3D
			_check(src.mesh == dst.mesh, kind + " source " + piece)
			if src.get_blend_shape_count() > 0:
				src.set_blend_shape_value(0, .73)
				_check(dst.get_blend_shape_value(0) == 0., kind + " shared motion " + piece)
				morph_bytes += _bytes(src.mesh, true)
	var refs: Array[WeakRef] = []
	if not enemy and kind != "fenn":
		_boots(kind, a.bones, b.bones, refs)
	# Hold the imported scene through disposal to check that retaining
	# the original boot cannot keep the derived meshes alive.
	var held := a.rig.find_child("BootL", true, false) as MeshInstance3D
	var stock := held.mesh if held else null
	a.free()
	b.free()
	if not refs.is_empty():
		_check(stock != null, kind + " missing stock boot")
	for ref in refs:
		_check(ref.get_ref() == null, kind + " retained a derived boot")


func _boots(kind: String, live: Skeleton3D, preview: Skeleton3D, refs: Array[WeakRef]) -> void:
	_check(live._legs.size() == 2 and preview._legs.size() == 2, kind + " legs")
	for i in 2:
		var a: Dictionary = live._legs[i]
		var b: Dictionary = preview._legs[i]
		_check(a.full_boot == b.full_boot, kind + " repeated ankle weights")
		_check(a.shoe.skin != b.shoe.skin, kind + " shared bind")
		_check(a.slim_boot == null and b.slim_boot == null, kind + " eager robe")
		if i == 0:
			_check(a.full_boot != live._legs[1].full_boot, kind + " mirrored shoe")
			var stain := StandardMaterial3D.new()
			a.shoe.set_surface_override_material(0, stain)
			_check(b.shoe.get_active_material(0) != stain, kind + " preview dye")
			a.shoe.set_surface_override_material(0, null)
		boot_bytes += _bytes(a.full_boot)
		refs.append(weakref(a.full_boot))
	preview.robed = true
	for i in 2:
		_check(live._legs[i].shoe.mesh != preview._legs[i].shoe.mesh, kind + " garment isolation")
	live.robed = true
	for i in 2:
		var a: Dictionary = live._legs[i]
		var b: Dictionary = preview._legs[i]
		_check(a.slim_boot == b.slim_boot, kind + " repeated robe weights")
		slim_bytes += _bytes(a.slim_boot)
		refs.append(weakref(a.slim_boot))
	live.robed = false
	_check(live._legs[0].shoe.mesh == live._legs[0].full_boot, kind + " restore")


# Renderer payload only. Excludes driver padding, node overhead and per-instance pose state.
func _bytes(mesh: Mesh, morph_only := false) -> int:
	var bytes := 0
	for i in mesh.get_surface_count():
		var data := RenderingServer.mesh_get_surface(mesh.get_rid(), i)
		for key in data:
			if data[key] is PackedByteArray and (not morph_only or key == "blend_shape_data"):
				bytes += data[key].size()
	return bytes
