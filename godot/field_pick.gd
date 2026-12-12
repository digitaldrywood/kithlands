extends RefCounted
## Project only the body, leaving nameplates free for inspection. With a
## slanted camera two enemies can share a screen position at different depths.


static func enemy(camera: Camera3D, actors: Array, mouse: Vector2, lens: float, touch: bool) -> String:
	var best := INF
	var front := INF
	var chosen := ""
	for actor in actors:
		if not actor.is_visible_in_tree() or actor.down or not actor.hostile:
			continue
		var feet: Vector3 = actor.global_position
		var height: Vector3 = Vector3.UP * actor.anchor_height
		var chest := feet + height * .5
		if camera.is_position_behind(chest):
			continue
		var low := camera.unproject_position(feet + height * .15)
		var high := camera.unproject_position(feet + height * .83)
		var on_body := Geometry2D.get_closest_point_to_segment(mouse, low, high)
		var gap := mouse.distance_to(on_body)
		var width := camera.unproject_position(chest).distance_to(
			camera.unproject_position(chest + camera.global_basis.x * height.y * .16)
		)
		# Forgive small misses on touch without capturing distant movement clicks.
		if gap > maxf(width, 38. if touch else 24.) + 9. / lens:
			continue
		var score := maxf(0., gap - width * .58)
		var depth := -camera.to_local(chest).z
		if score < best or (is_equal_approx(score, best) and depth < front):
			best = score
			front = depth
			chosen = actor.actor_id
	return chosen
