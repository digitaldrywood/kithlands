extends SceneTree
## Replay confirmed snapshots. Equal spacing models variable response time,
## proportional spacing models variation in the server's own simulation step.
const Stride := preload("res://field_stride.gd")
var failures := 0


func _initialize() -> void:
	for hz in [30, 60, 120]:
		for speed in [.48, 2.2, 4.6, 5.65]:
			for proportional in [false, true]:
				for gaps in [[3], [9], [2, 4], [3, 4, 2, 3, 2, 4], [3, 3, 4, 3, 2, 3]]:
					_run(hz, speed, proportional, gaps)
	print("Timing failures ", failures)
	quit(int(failures > 0))


func _run(hz: int, speed: float, proportional: bool, gaps: Array) -> void:
	var stride := Stride.new()
	var at := Vector3.ZERO
	var goal := at
	var interval: int = gaps.back()
	var next := 0
	var packet := 0
	var frames := 0
	var stalled := 0
	var squared := 0.
	var peak := 0.
	var last := 0
	var fixed := gaps.size() == 1
	var invalid := false
	stride.reset(at)
	for tick in 10 * hz:
		if tick == next:
			stride.sample()
			if tick < 9 * hz:
				goal.z += speed * (interval if proportional or fixed else 3) / 30.
				last = tick
			interval = gaps[packet % gaps.size()]
			next += interval * hz / 30
			packet += 1
		var before := at
		at = stride.advance(at, goal, 1. / hz)
		if at.z > goal.z + .00001 or at.z < before.z - .00001:
			invalid = true
		if tick >= 2 * hz and tick < 9 * hz:
			var relative := (at.z - before.z) * hz / speed
			frames += 1
			stalled += int(relative < .05)
			squared += (relative - 1.) ** 2
			peak = maxf(peak, relative)
		if tick >= 9 * hz and tick - last >= ceili(hz * (.32 if fixed else .21)) and at != goal:
			invalid = true
	var rms := sqrt(squared / frames)
	var label := "%d %.2f %s %s" % [hz, speed, "server" if proportional else "arrival", str(gaps)]
	print("TIMING %s stalls %d rms %.4f peak %.4f" % [label, stalled, rms, peak])
	if invalid or stalled or rms > (.005 if fixed else .15) or peak > 1.32:
		push_error(label + " speed or endpoint regression")
		failures += 1
