extends SceneTree
## Replay confirmed snapshots. Equal spacing models variable response time,
## proportional spacing models variation in the server's own simulation step.
const Stride := preload("res://field_stride.gd")
var failures := 0


func _initialize() -> void:
	for hz in [30, 60, 120]:
		for prior in [0., .3]:
			for idle in [0, 1, 2, 10]:
				_departure(hz, prior, idle)
		for speed in [.48, 2.2, 4.6, 5.65]:
			for proportional in [false, true]:
				for gaps in [[3], [9], [2, 4], [3, 4, 2, 3, 2, 4], [3, 3, 4, 3, 2, 3]]:
					_run(hz, speed, proportional, gaps)
		for gaps in [[3, 4, 3, 3, 1], [3, 3, 1, 1, 4], [4, 3, 3, 1, 3, 3], [4, 1, 3, 1]]:
			for speed in [.48, 2.2, 4.6, 5.65]:
				_run(hz, speed, true, gaps)
			_bends(hz, true, gaps, 45, 3)
			_bends(hz, true, gaps, 90, 3)
			_bends(hz, true, gaps, 90, 1)
		for proportional in [false, true]:
			for gaps in [[3], [2, 4], [4, 2], [3, 4, 2, 3, 2, 4]]:
				_bends(hz, proportional, gaps, 45, 3)
				_bends(hz, proportional, gaps, 90, 3)
				_bends(hz, proportional, gaps, 90, 1)
		for gaps in [[3], [2, 4], [4, 2], [3, 4, 2, 3, 2, 4], [3, 4, 3, 3, 1], [4, 1, 3, 1]]:
			for proportional in [false, true]:
				for degrees in [135, 180]:
					for steady in [false, true]:
						_bends(hz, proportional, gaps, degrees, 5, steady)
	print("Timing failures ", failures)
	quit(int(failures > 0))


func _departure(hz: int, prior: float, idle: int) -> void:
	var stride := Stride.new()
	var origin := Vector3(12., 0., -7.)
	var step := Vector3(.46, 0., 0.)
	var frames := hz / 10
	if prior > 0.:
		for packet in 2:
			stride.advance(Vector3.ZERO, Vector3.ZERO, prior)
			stride.sample()
		stride.advance(Vector3.ZERO, step, 1. / hz)
	stride.reset(origin)
	for packet in idle:
		stride.sample()
		for tick in frames:
			stride.advance(origin, origin, 1. / hz)
	var at := origin
	var worst := 0.
	for packet in 2:
		stride.sample()
		var goal := origin + step * (packet + 1)
		for tick in frames:
			at = stride.advance(at, goal, 1. / hz)
			var u := float(tick + 1) / frames
			var progress := u * u * (2. - u) if packet == 0 else 1. + u
			worst = maxf(worst, at.distance_to(origin + step * progress))
	var label := "%d Hz prior %.1f idle %d error %.5f" % [hz, prior, idle, worst]
	print("DEPARTURE ", label)
	if worst > .00001:
		push_error(label)
		failures += 1


func _bends(hz: int, proportional: bool, gaps: Array, degrees: int, steps: int, steady := false) -> void:
	var stride := Stride.new()
	var at := Vector3.ZERO
	var goal := at
	var next := 0
	var interval: int = gaps.back()
	var packet := 0
	var stalled := 0
	var peak := 0.
	var lag := 0.
	var speed := 0.
	var mean_gap := 0.
	for gap in gaps:
		mean_gap += float(gap) / gaps.size()
	var reversing := false
	var invalid := false
	stride.reset(at)
	for tick in 9 * hz:
		if tick == next:
			stride.sample()
			if tick < 8 * hz:
				speed = 4.6 * (.22 if not steady and packet % 24 < 12 else 1.)
				reversing = degrees == 180 and packet % steps == 0
				var heading := deg_to_rad(degrees) if packet % (2 * steps) < steps else 0.
				goal += Vector3(sin(heading), 0., cos(heading)) * speed * (interval if proportional else mean_gap) / 30.
			interval = gaps[packet % gaps.size()]
			next += interval * hz / 30
			packet += 1
		var before := at
		at = stride.advance(at, goal, 1. / hz)
		if before != goal and not at.is_equal_approx(Geometry3D.get_closest_point_to_segment(at, before, goal)):
			invalid = true
		if tick >= hz and tick < 8 * hz:
			var pace := at.distance_to(before) * hz
			if not reversing or at == before or before.distance_to(goal) > .005:
				stalled += int(pace < speed * .05)
			peak = maxf(peak, pace)
			lag = maxf(lag, goal.distance_to(at))
		if tick >= 8 * hz + ceili(.21 * hz) and at != goal:
			invalid = true
	var label := "%d %d %d %s %s stalls %d peak %.3f lag %.3f" % [hz, degrees, steps, "server" if proportional else "arrival", str(gaps), stalled, peak, lag]
	print("BENDS ", label, " steady ", steady)
	if invalid or stalled or peak > 6.5 or lag > 1.:
		push_error(label)
		failures += 1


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
