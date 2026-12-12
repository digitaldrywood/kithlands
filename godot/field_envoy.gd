extends RefCounted
## A guardian on friendly terms uses the same rig and gestures at the meeting
## and on a later rescue. Keep this instance outside target and combat lists.
const Sign := preload("res://field_sign.gd")
const Rig := preload("res://field_actor.gd")
var guide
var meeting := ""
var leaving := false


func refresh(game, frame: Dictionary, leader: Vector3) -> void:
	var contact: Dictionary = frame.get("envoy", {})
	var distance := INF
	if guide and contact.is_empty() and leader.distance_to(guide.position) < 16.0:
		# Leave the meeting circle on foot. All meetings sit in broad
		# clearings, so this short step stays on the hand-authored floor.
		if not leaving:
			leaving = true
			meeting = ""
			guide.badge.hide()
			guide.ring.hide()
			guide.facing_target = false
			guide.goal += Vector3(2.3, 0, -1.85)
		return
	if contact:
		leaving = false
		distance = Vector2(contact.x - leader.x, contact.z - leader.z).length()
	if guide and (distance > 25.0 or guide.actor_id != contact.id):
		guide.queue_free()
		guide = null
		meeting = ""
	if distance > 25.0:
		return
	if not guide:
		guide = Rig.new()
		game.add_child(guide)
		guide.ground = game.region.footing
		guide.spawn(contact, true)
		guide.rim.set_shader_parameter("hostile", false)
		guide.rim.set_shader_parameter("friendly", Color("66dcb3"))
		guide.badge.layers = Sign.HUD_MASK
		guide.ring.layers = Sign.HUD_MASK
	meeting = frame.story.action
	guide.update(contact, distance < 5.4 and not frame.combat, distance, leader)
	guide.badge.text = contact.name
	guide.badge.modulate = Color("a4ffe0")
	guide.badge.visible = distance < 7.4 and not frame.combat


func pick(camera: Camera3D, mouse: Vector2, radius: float) -> String:
	if guide and guide.visible and not camera.is_position_behind(guide.position):
		var middle: Vector3 = guide.position + Vector3.UP * guide.anchor_height * .54
		if camera.unproject_position(middle).distance_to(mouse) < radius:
			return meeting
	return ""
