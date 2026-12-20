extends RefCounted
## A guardian on friendly terms uses the same rig and gestures at the meeting
## and on a later rescue. Keep this instance outside target and combat lists.
const Sign := preload("res://field_sign.gd")
const Rig := preload("res://field_actor.gd")
var guide
var meeting := ""
var leaving := false
var show_name := false


func refresh(game, frame: Dictionary, leader: Vector3) -> void:
	show_name = false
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
	show_name = distance < 7.4 and not frame.combat
	guide.badge.visible = show_name


func caption(camera: Camera3D, reserved: Array[Rect2]) -> void:
	var badge: Label3D = guide.badge
	var at := badge.global_position
	if camera.is_position_behind(at):
		badge.hide()
		return
	var pixels := camera.unproject_position(at).distance_to(camera.unproject_position(at + camera.global_basis.x))
	badge.pixel_size = minf(.006, 20. / maxf(.001, pixels * badge.font_size))
	Sign.enemy_caption(camera, badge, reserved)


func pick(camera: Camera3D, mouse: Vector2, touch: bool) -> String:
	if not guide or not meeting or not guide.is_visible_in_tree():
		return ""
	var badge: Label3D = guide.badge
	if badge.is_visible_in_tree() and badge.layers & camera.cull_mask:
		if Sign.caption_bounds(camera, badge).has_point(mouse):
			return meeting
	if not guide.rig.visible:
		return ""
	var feet: Vector3 = guide.global_position
	var height: Vector3 = Vector3.UP * guide.anchor_height
	var gap := preload("res://field_pick.gd")._gap(
		camera, mouse, feet + height * .12, feet + height * .84, height.y * .19, touch
	)
	return meeting if gap < INF else ""
