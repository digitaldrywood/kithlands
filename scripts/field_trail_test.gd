extends SceneTree

const Trail := preload("res://field_trail.gd")
const Tracks := preload("res://snow_tracks.gd")


class SnowBank:
	extends RefCounted
	var deck := Vector3.INF

	func sample(at: Vector3) -> float:
		return .085 if at.distance_to(deck) < .04 else 0.

	func height(at: Vector3) -> float:
		return .32 + .12 * at.x - .07 * at.z


func _initialize() -> void:
	var trail := Trail.new()
	root.add_child(trail)
	var origin := Vector3(-300., .47, 7.)
	trail.mark(origin, "alden", 1.)
	assert(not trail.visible and not trail.multimesh)
	for i in Trail.CAPACITY + 1:
		trail.mark(origin + Vector3.RIGHT * i, "fenn", .74)
		trail.advance(.05, "fenn", false)
	var batch := trail.multimesh
	assert(trail.visible and batch.visible_instance_count == Trail.CAPACITY)
	assert(trail._age[0] < trail._age[1] and trail._marks[0].g == 1.)
	assert(batch.mesh.get_faces().size() == Trail.MOTES * 6)
	trail.mark(origin, "rook", 1.48)
	assert(batch == trail.multimesh and batch.visible_instance_count == 1)
	assert(trail._marks[0].g == 0. and is_equal_approx(trail._marks[0].b, 1.48))
	trail.advance(.73, "rook", false)
	assert(not trail.visible and batch.visible_instance_count == 0)
	trail.mark(origin, "fenn", .62)
	trail.advance(.73, "fenn", false)
	assert(trail.visible)
	trail.advance(.01, "fenn", true)
	assert(not trail.visible)
	trail.mark(origin, "rook", .62)
	trail.advance(.1, "alden", false)
	assert(not trail.visible)
	trail.free()
	if not _snow_tracks():
		quit(1)
		return
	print("Trail capacity, region change, lifetime and reduced motion passed")
	quit()


func _snow_tracks() -> bool:
	var snow := Tracks.new()
	root.add_child(snow)
	var bank := SnowBank.new()
	var foot := Transform3D(Basis(Vector3.UP, .91).scaled_local(Vector3(1.16, 1., 1.27)), Vector3(3., 0., 1.))
	foot.origin.y = bank.height(foot.origin) + .112
	snow.mark(foot, 0, "rook", bank)
	assert(not snow.visible)
	for offset in [.06, .21, -.1]:
		bank.deck = foot.origin + foot.basis.z * offset
		snow.mark(foot, 1, "vara", bank)
		assert(not snow.visible)
	bank.deck = Vector3.INF
	snow.mark(foot, 0, "vara", bank)
	var batch := snow.multimesh
	assert(snow.visible and batch.visible_instance_count == 1)
	var pose := snow.last_pose
	if DisplayServer.get_name() != "headless":
		assert(batch.get_instance_transform(0).is_equal_approx(pose))
	var lift := pose.origin.y - bank.height(pose.origin)
	assert(lift > 0. and lift < .035)
	var normal := Vector3(-.12, 1., .07).normalized()
	assert(absf(normal.dot(pose.basis.x.normalized())) < .005)
	assert(absf(normal.dot(pose.basis.z.normalized())) < .005)
	var forward := Vector2(pose.basis.z.x, pose.basis.z.z)
	assert(is_equal_approx(forward.length(), 1.27))
	assert(is_equal_approx(Vector2(pose.basis.x.x, pose.basis.x.z).length(), 1.16))
	forward = forward.normalized()
	assert(forward.dot(Vector2(foot.basis.z.x, foot.basis.z.z).normalized()) > .999)
	for i in range(1, Tracks.CAPACITY + 2):
		foot.origin += Vector3(.6, .072, 0.)
		snow.advance(.05, "vara", false)
		snow.mark(foot, i % 2, "vara", bank)
		assert(snow._data[i % Tracks.CAPACITY].g == float(i % 2))
	assert(snow._elapsed[1] < snow._elapsed[0] and snow._elapsed[0] < snow._elapsed[2])
	assert(batch.instance_count == 24 and batch.visible_instance_count == 24)
	snow.advance(.01, "rime", false)
	assert(not snow.visible and batch.visible_instance_count == 0)
	snow.mark(foot, 1, "rime", bank)
	assert(snow.visible and batch.visible_instance_count == 1)
	snow.advance(4.5, "rime", false)
	assert(snow._data[0].g == 1. and snow._data[0].r > 0. and snow._data[0].r < 1.)
	snow.advance(1.4, "rime", false)
	assert(snow.visible)
	snow.advance(.11, "rime", false)
	assert(not snow.visible and batch.visible_instance_count == 0)
	snow.mark(foot, 0, "rime", bank)
	snow.advance(.01, "rime", true)
	assert(not snow.visible and batch.visible_instance_count == 0)
	snow.free()
	print("Snow tracks follow the slope, heading, deck, zone, capacity and lifetime rules")
	return true
