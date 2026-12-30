extends Label3D

var crest: Sprite3D


func _ready() -> void:
	layers = get_parent().layers
	billboard = BaseMaterial3D.BILLBOARD_ENABLED
	font_size = 54
	outline_size = 12
	outline_modulate = Color("201516")
	no_depth_test = true


func stamp(status: String, px: float, touch: bool, tracked: bool) -> void:
	if tracked and status == "offer":
		if not crest:
			crest = Sprite3D.new()
			crest.texture = preload("res://compass/quest.svg")
			crest.billboard = BaseMaterial3D.BILLBOARD_ENABLED
			crest.layers = layers
			crest.no_depth_test = true
			add_child(crest)
		crest.pixel_size = px * (48. if touch else 42.) / crest.texture.get_width()
		crest.show()
		text = ""
		show()
		return
	if crest:
		crest.hide()
	text = "!" if status == "offer" else "?"
	modulate = Color("c1d0df" if status == "active" else "ffdb55")
	pixel_size = px * (48. if touch else 42.) / font_size
	show()


static func rescue_mark(id: String) -> bool:
	return id.begins_with("origin_") and id.ends_with("_2_guide")


static func cue(site: Dictionary, hosts: Variant, story := {}) -> Dictionary:
	if not hosts or not hosts.has(site.id):
		return {}
	var status: String = hosts[site.id]
	if status == "active" and site.get("kind") == "story" and story.get("beacon", {}).get("id") == site.id and story.get("objective"):
		return {"status": "approach", "review": story.objective, "local": true}
	if status == "ready" and site.get("kind") == "story" and site.get("prop") == "treasure":
		return {"status": status, "review": site.name, "local": true}
	if status in ["approach", "pledge"]:
		var label := "Review your approach" if status == "approach" else "Choose a pledge"
		return {"status": status, "review": label, "local": true}
	if status not in ["offer", "ready", "active"]:
		return {}
	return {"status": status, "speaker": site.name, "local": true}


static func align(marker: Label3D, id: String, residents: Array, camera: Camera3D) -> void:
	marker.host_bounds = AABB()
	for person in residents:
		if person.get("talk_site") != id:
			continue
		var rig: Node3D = person.rig
		var eyes: MeshInstance3D = person.eyes
		if not eyes.is_visible_in_tree() or not (eyes.layers & camera.cull_mask):
			marker.hide()
			return
		var head: MeshInstance3D = eyes.get_parent()
		var bounds := head.global_transform * head.get_aabb()
		for child in head.get_children():
			if child is MeshInstance3D and child.visible:
				bounds = bounds.merge(child.global_transform * child.get_aabb())
		marker.global_position = rig.global_position
		marker.global_position.y = bounds.end.y + .35
		marker.host_bounds = bounds
		return
