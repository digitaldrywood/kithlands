extends SceneTree
## godot --headless --path godot --script "$PWD/scripts/field_identity_test.gd"
## Audit the presentation lookups used for shared content before fallbacks hide drift.

const HUD := preload("res://field_hud.gd")
const Actor := preload("res://field_actor.gd")
const Headwear := preload("res://headwear.gd")
const Feedback := preload("res://feedback.gd")
const Armor := preload("res://field_armor.gd")

var failures := PackedStringArray()
var icons := 0


func _initialize() -> void:
	var shared := ProjectSettings.globalize_path("res://../shared")
	var heroes := 0
	var files := DirAccess.get_files_at(shared)
	for required in ["field_combat.json", "field_economy.json", "field_roster.json"]:
		_check(files.has(required), required)
	for file in files:
		if not file.begins_with("field_") or not file.ends_with(".json"):
			continue
		var data = JSON.parse_string(FileAccess.get_file_as_string(shared.path_join(file)))
		if data == null:
			failures.append(file)
			continue
		_icons(data, file, file == "field_combat.json")
		match file:
			"field_roster.json":
				for hero in data:
					_hero(hero)
					heroes += 1
			"field_economy.json":
				for icon in data.icons.values():
					_check(HUD.ART.has(icon), "Profession icon " + icon)
				for rarity in data.rarities:
					_check(HUD.RARITY.has(rarity), "Rarity " + rarity)
				for title in data.sets:
					_check(Armor.LIVERIES.has(title), "Livery " + title)
	_check(heroes == HUD.PORTRAITS.size() and heroes > 0, "Roster and portrait count")
	_check(icons > 0, "No icon references")
	if not failures.is_empty():
		push_error("Missing presentation for " + ", ".join(failures))
		quit(1)
		return
	print("Checked %d hero identities and %d icon references" % [heroes, icons])
	quit()


func _hero(hero: Dictionary) -> void:
	var id: String = hero.id
	var model := Actor.model({"hero_id": id})
	_check(HUD.PORTRAITS.has(id), "Portrait " + id)
	_check(Headwear.FIT.has(model), "Headwear " + model)
	_check(ResourceLoader.exists("res://assets/%s.glb" % model), "Rig " + model)
	_check(ResourceLoader.exists("res://gallery/%s.webp" % id), "Gallery " + id)
	for sound in [Feedback.ACCENTS.get(id, ""), Feedback.VOICES.get(hero.title, "")]:
		_check(ResourceLoader.exists("res://audio/sfx/%s.wav" % sound), "Audio for " + hero.title)


func _icons(data: Variant, path: String, combat: bool) -> void:
	if data is Array:
		for i in data.size():
			_icons(data[i], "%s[%d]" % [path, i], combat)
	elif data is Dictionary:
		for key in data:
			if key == "icon":
				icons += 1
				var icon: String = data[key]
				_check(HUD.ICONS.has(icon) or (not combat and HUD.ART.has(icon)), path + " " + icon)
			else:
				_icons(data[key], path + "." + key, combat)


func _check(ok: bool, label: String) -> void:
	if not ok:
		failures.append(label)
