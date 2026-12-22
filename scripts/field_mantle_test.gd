extends SceneTree
const CAREERS := preload("field_career_data.gd")
## Verify starter fittings with real class switches on the same animated rig.
const ACTOR := preload("res://field_actor.gd")


func _initialize() -> void:
	call_deferred("_run")


func _run() -> void:
	var data: String = get_script().resource_path.get_base_dir().get_base_dir().path_join("shared")
	var heroes := CAREERS.roster()
	var economy: Dictionary = JSON.parse_string(
		FileAccess.get_file_as_string(data + "/field_economy.json")
	)
	var careers := CAREERS.classes(heroes)
	var count := 0
	var profiles := {}
	for h in heroes:
		var model := ACTOR.new()
		root.add_child(model)
		model.spawn({"id": "actor", "hero_id": h.id, "x": 0., "z": 0.}, false)
		var seen := {}
		for path in h.paths:
			var c: Dictionary = careers[path].duplicate()
			c.hero_id = h.id
			c.starter_armor = c.get("starter_armor", c.armor_type)
			var gear: Array = []
			for item in economy.equipment:
				if item.slot != "shoulders" or item.role != c.role:
					continue
				if (
					economy.armor_types.find(item.armor_type)
					<= economy.armor_types.find(c.armor_type)
				):
					gear.append(item.merged({"equipped": true, "rarity": "rare", "level": 4}))
					break
			if not gear:
				push_error("No fitting for " + c.title)
				quit(1)
				return
			var pair := {}
			for items in [[], gear, []]:
				model.attire.refresh(items, c.role, c.title, c)
				for trim in model.attire._costume.trims:
					var bare: bool = items.is_empty()
					if (
						bare != trim.visible
						or bare != (trim.mesh != null)
						or bare != trim.get_parent().visible
						or trim.basis.determinant() <= 0.
						or (bare and pair.has(trim) and trim.mesh != pair[trim])
					):
						push_error("Shoulder replacement failed " + h.id + " " + c.title)
						quit(1)
						return
					if bare:
						pair[trim] = trim.mesh
			var trims = model.attire._costume.trims
			var left: Mesh = trims[0].mesh
			var mesh: Mesh = trims[1].mesh
			if not left or not mesh or left == mesh or seen.has(mesh):
				push_error("Repeated cut " + h.id + " " + c.title)
				quit(1)
				return
			for surface in mesh.get_surface_count():
				var a := left.surface_get_arrays(surface)
				var b := mesh.surface_get_arrays(surface)
				var indices: PackedInt32Array = b[Mesh.ARRAY_INDEX]
				indices.reverse()
				if indices != a[Mesh.ARRAY_INDEX] or left.surface_get_material(surface) != mesh.surface_get_material(surface):
					push_error("Mirrored surface mismatch " + c.title)
					quit(1)
					return
				for channel in [Mesh.ARRAY_VERTEX, Mesh.ARRAY_NORMAL]:
					for i in b[channel].size():
						var mirror: Vector3 = b[channel][i] * Vector3(-1., 1., 1.)
						if mirror.distance_to(a[channel][i]) > .001:
							push_error("Mirrored geometry mismatch " + c.title)
							quit(1)
							return
			if c.title == "Frostblade":
				var bounds := mesh.get_aabb()
				var hanging := bounds.position.y < -.24
				var raised := bounds.end.y > .23
				if hanging != (h.id == "kest") or raised != (h.id == "vara") or (h.id == "fenn" and bounds.size.y > .34):
					push_error("Wrong Frostblade shoulder profile " + h.id + " " + str(bounds))
					quit(1)
					return
			if c.title in ["Mill Warden", "Oathkeeper", "Frostblade"]:
				var outline := hash(mesh.get_faces())
				if profiles.has(outline):
					push_error("Duplicate guard shoulder " + h.id + " and " + profiles[outline])
					quit(1)
					return
				profiles[outline] = h.id
			seen[mesh] = true
			count += 1
		model.free()
	print("Career fittings and shoulder replacements ", count)
	quit(0 if count == 38 and profiles.size() == 11 else 1)
