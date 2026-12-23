extends RefCounted
## The Go simulation remains XZ. Place floors, feet and effects on the same
## piecewise planar incline. Each grade is axis aligned with metre-grid edges.
## Crossings are 7–9 m long. Interior doors and the starting plaza stay at zero.
const SHELVES := {
	"alden": [Vector2.RIGHT, 8., 17., .79],
	"rook": [Vector2.DOWN, 8., 17., 1.17],
	"mira": [Vector2.UP, 8., 17., 1.23],
	"brin": [Vector2.RIGHT, 8., 17., 1.62],
	"kest": [Vector2.RIGHT, 8., 17., 1.69],
	"fenn": [Vector2.RIGHT, 8., 17., 1.12],
	"vara": [Vector2.DOWN, 32., 39., 1.02],
	"oren": [Vector2.UP, 8., 17., .96],
	"sol": [Vector2.LEFT, 8., 17., 1.28]
}
const BRIDGES := preload("res://homeland_trades.gd").SPANS
var center: Vector2
var gradient: Vector2
var offset: float
var rise: float
var span: String


func _init(id: String, focus: Vector2) -> void:
	center = focus
	var spec: Array = SHELVES[id]
	gradient = spec[0] * spec[3] / (spec[2] - spec[1])
	offset = spec[1] * gradient.length()
	rise = spec[3]
	span = BRIDGES[id]


func height(p: Vector2) -> float:
	return clampf((p - center).dot(gradient) - offset, 0., rise)


func span_edges(mid: Vector2, along: Vector2, count: int) -> PackedFloat32Array:
	var half := count * 1.5
	var joints := PackedFloat32Array([-half, half])
	var slope := gradient.dot(along)
	if not is_zero_approx(slope):
		var start := offset - (mid - center).dot(gradient)
		for boundary: float in [start / slope, (start + rise) / slope]:
			if absf(boundary) < half - .001:
				joints.append(boundary)
		joints.sort()
	var edges := PackedFloat32Array([-half])
	for i in range(1, joints.size()):
		var length := joints[i] - joints[i - 1]
		var sections := ceili((length - .001) / 3.)
		for step in range(1, sections + 1):
			edges.append(joints[i - 1] + length * step / sections)
	return edges


func surface(t: Transform3D, kind: String) -> Transform3D:
	var q := Vector2(t.origin.x, t.origin.z)
	t.origin.y += height(q)
	if kind == span:
		# Shear in Y, preserving the footprint. Each end still matches the
		# next deck and the bevels stay parallel to the ground.
		var extent := Vector2(t.basis.z.x, t.basis.z.z) * 1.5
		var low := height(q - extent)
		var high := height(q + extent)
		t.basis.z.y = (high - low) / 3.
		t.origin.y += (high + low) * .5 - height(q)
	return t


func parameters() -> Vector4:
	return Vector4(gradient.x, gradient.y, -offset - gradient.dot(center), rise)


func pick(origin: Vector3, ray: Vector3) -> Variant:
	# Intersect the two shelves and their joining grade, selecting the
	# nearest valid hit even under a shallow close camera.
	var n := Vector3(-gradient.x, 1., -gradient.y)
	var best: Variant
	for plane: Plane in [
		Plane(Vector3.UP),
		Plane(Vector3.UP, rise),
		Plane(n.normalized(), parameters().z / n.length())
	]:
		var p = plane.intersects_ray(origin, ray)
		if p == null or absf(height(Vector2(p.x, p.z)) - p.y) > .001:
			continue
		if best == null or p.distance_squared_to(origin) < best.distance_squared_to(origin):
			best = p
	return best
