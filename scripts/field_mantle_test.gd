extends SceneTree
## Verify starter fittings with real class switches on the same animated rig.
const ACTOR := preload("res://field_actor.gd")


func _initialize() -> void:
	call_deferred("_run")


func _run() -> void:
	var data: String = get_script().resource_path.get_base_dir().get_base_dir().path_join("shared")
	var heroes: Array = JSON.parse_string(
		FileAccess.get_file_as_string(data + "/field_roster.json")
	)
	var economy: Dictionary = JSON.parse_string(
		FileAccess.get_file_as_string(data + "/field_economy.json")
	)
	var careers := {}
	for card in heroes:
		careers[card.trait] = card
	var count := 0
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
			var mesh: Mesh
			for items in [[], gear, []]:
				model.attire.refresh(items, c.role, c.title, c)
				for trim in model.attire._costume.trims:
					var bare: bool = items.is_empty()
					if (
						bare != trim.visible
						or bare != (trim.mesh != null)
						or bare != trim.get_parent().visible
						or (bare and mesh and trim.mesh != mesh)
					):
						push_error("Shoulder replacement failed " + h.id + " " + c.title)
						quit(1)
						return
					if bare:
						mesh = trim.mesh
			if not mesh or seen.has(mesh):
				push_error("Repeated cut " + h.id + " " + c.title)
				quit(1)
				return
			seen[mesh] = true
			count += 1
		model.free()
	print("Career fittings and shoulder replacements ", count)
	quit(0 if count == 27 else 1)
