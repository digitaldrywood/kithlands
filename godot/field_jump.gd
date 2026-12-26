extends RefCounted

signal contact(landing: bool)
signal hoof_landed(fore: bool, at: Vector3)

const TAKEOFF := .145
const TOUCHDOWN := .825
const SUPPORT_SPAN := .065
const HIND_TOUCHDOWN := .10
const ABSORPTION_TRAVEL := .46
const LANDING_DEPTH := .10
const PRELOAD_DEPTH := .82

var mounted := false
var fore_landed := false
var hind_landed := false
var flight := 0.
var pitch := 0.
var rider_rise := 0.
var neck_pitch := 0.
var head_pitch := 0.
var blend := 0.
var fore := Vector3.ZERO
var hind := Vector3.ZERO
var _launch := 0.
var airtime := 0.
var _flight_floor := INF
var _floor_speed := 0.
var _absorb := 0.
var _clearance := 0.
var lift := 0.
var tuck := 0.
var compression := 0.
var torso := Vector3.ZERO
var _height: float
var _duration: float
var _elapsed := 0.
var _amount: float
var _side := 1.
var _reach := .45
var _fold := .32
var _stride := .27
var _bank := .13
var _drive := .14
var _spread := .33
var _dip := .14
var _swing := .74
var _sweep := 0.
var _wing_angle := 0.
var _takeoff_speed := 1.
var _landing_speed := 1.
var _push_slope := 0.
var _brake_slope := 0.


func _init(profile: Dictionary, reduced: bool) -> void:
	_amount = .44 if reduced else 1.
	_height = profile.height * _amount
	_duration = profile.duration
	airtime = (TOUCHDOWN - TAKEOFF) * _duration
	match profile.style:
		"rook":
			_drive = .31
			_reach = .63
			_fold = .41
			_swing = 1.02
		"mira":
			_side = -1.
			_stride = .41
			_fold = .18
			_bank = .22
			_spread = .69
		"brin":
			_dip = .19
			_stride = .105
			_fold = .27
			_reach = .33
			_bank = .04
			_swing = .36
		"kest":
			_spread = 1.46
			_swing = .28
			_sweep = .47
			_stride = .12
			_fold = .49
		"fenn":
			_drive = .38
			_bank = .26
			_spread = .87
			_swing = .52
			_sweep = .33
		"vara":
			_bank = .31
			_drive = .24
			_reach = .57
			_stride = .22
			_swing = .4
		"oren":
			_side = -1.
			_spread = 1.08
			_swing = .26
			_drive = .06
			_dip = .18
			_stride = .14
		"sol":
			_drive = .34
			_bank = .07
			_dip = .215
			_stride = .19
			_fold = .39
			_spread = .54
			_swing = .46


func match_stride(vertical_scale: float) -> void:
	var travel := 4. * _height * SUPPORT_SPAN / (TOUCHDOWN - TAKEOFF)
	var depth := _amount * _dip * vertical_scale
	_landing_speed = minf(1., 2. * depth / travel)
	_takeoff_speed = minf(1., 2. * PRELOAD_DEPTH * depth / travel)
	if depth > 0.:
		_brake_slope = minf(2., travel / depth)
		_push_slope = minf(2., travel / (PRELOAD_DEPTH * depth))


func _support(distance: float, slope: float) -> float:
	var t := clampf(distance / SUPPORT_SPAN, 0., 1.)
	return (1. - t) * (1. - t) * (1. + (2. - slope) * t)


func saddle() -> void:
	mounted = true
	_clearance = .09 * _amount
	airtime = 2. * sqrt(2. * (_height - _clearance) / (9.81 * _amount))
	var speed := 4. * (_height - _clearance) / airtime
	_launch = .10 + 2. * (_clearance + .10 * _amount) / speed
	_absorb = ABSORPTION_TRAVEL * _amount / speed
	_duration = _launch + airtime + _absorb + .18


func _bound(dt: float) -> bool:
	var before := _elapsed
	_elapsed += dt
	var landing := _launch + airtime
	if before < _launch and _elapsed >= _launch:
		contact.emit(false)
	if before < landing and _elapsed >= landing:
		contact.emit(true)
	flight = (_elapsed - _launch) / airtime
	var recovery := smoothstep(landing + _absorb, _duration, _elapsed)
	blend = smoothstep(0., _launch, _elapsed) * (1. - recovery)
	if _elapsed < .10:
		lift = -.10 * _amount * smoothstep(0., .10, _elapsed)
	elif _elapsed < _launch:
		var thrust := inverse_lerp(.10, _launch, _elapsed)
		lift = _amount * (.19 * thrust * thrust - .10)
	elif _elapsed < landing:
		lift = _clearance + 4. * (_height - _clearance) * flight * (1. - flight)
	elif _elapsed < landing + _absorb:
		var progress := (_elapsed - landing) / _absorb
		var descent := _clearance - ABSORPTION_TRAVEL * _amount / 3.
		var bottom := -LANDING_DEPTH * _amount
		lift = bezier_interpolate(_clearance, descent, bottom, bottom, progress)
	else:
		lift = -LANDING_DEPTH * _amount * (1. - recovery)
	compression = maxf(0., -lift)
	var reach := smoothstep(.40, .83, flight)
	var push := smoothstep(.06, _launch + .15, _elapsed)
	tuck = _amount * push * (1. - smoothstep(.55, 1.12, flight))
	pitch = _amount * (-.16 * push + .29 * smoothstep(.24, .91, flight)) * (1. - recovery)
	var stretch := smoothstep(.04, .49, flight) * (1. - smoothstep(.54, .96, flight))
	var brace := smoothstep(.68, .98, flight) * (1. - smoothstep(landing, landing + _absorb, _elapsed))
	neck_pitch = _amount * (.065 * blend + .145 * stretch - .14 * brace + .055 * recovery * (1. - recovery))
	head_pitch = -.62 * pitch - .45 * neck_pitch + _amount * .055 * stretch
	var settle := smoothstep(.56, 1. + _absorb / airtime, flight)
	var support := 1. - .54 * settle - .46 * recovery
	rider_rise = _amount * smoothstep(.065, _launch + .12, _elapsed) * support
	var fold := push * (1. - reach)
	var front_y := maxf(0., lift - _clearance * reach) + .38 * _amount * fold
	var extension := .57 - .16 * smoothstep(.84, 1., flight)
	fore = Vector3(0., front_y, extension * reach - .20 * fold)
	hind = hind_pose(HIND_TOUCHDOWN)
	return _elapsed < _duration


func hind_pose(touchdown: float) -> Vector3:
	var trailing := smoothstep(.68, 1. + touchdown / airtime, flight)
	var gather := smoothstep(.03, .57, flight) * (1. - trailing)
	var rear_y := maxf(0., lift - _clearance * (1. - gather)) + .34 * _amount * gather
	return Vector3(0., rear_y, -.43 * (1. - trailing) + .23 * trailing)


func advance(dt: float) -> bool:
	if mounted:
		return _bound(dt)
	var previous := _elapsed / _duration
	_elapsed += dt
	var t := _elapsed / _duration
	if previous < TAKEOFF and t >= TAKEOFF:
		contact.emit(false)
	if previous < TOUCHDOWN and t >= TOUCHDOWN:
		contact.emit(true)
	flight = clampf(inverse_lerp(TAKEOFF, TOUCHDOWN, t), 0., 1.)
	var edge := minf(flight, 1. - flight)
	var speed := _takeoff_speed if flight < .5 else _landing_speed
	var blend_edge := maxf(0., 1. - edge / .16)
	lift = _height * 4. * edge * (1. - edge - (1. - speed) * blend_edge * blend_edge)
	tuck = _amount * smoothstep(0., .43, flight) * smoothstep(0., .49, 1. - flight)
	var load := smoothstep(0., TAKEOFF - SUPPORT_SPAN, t) * (1. - _support(TAKEOFF - t, _push_slope))
	var land := (1. - _support(t - TOUCHDOWN, _brake_slope)) * (1. - smoothstep(TOUCHDOWN + SUPPORT_SPAN, 1., t))
	compression = _amount * _dip * (PRELOAD_DEPTH * load + land)
	torso = Vector3(
		_drive * tuck + 1.4 * compression,
		_side * _bank * tuck * (1.65 - flight),
		_side * _bank * tuck * -.67
	)
	_wing_angle = _sweep * cos(PI * flight)
	return t < 1.


func fluke_curl() -> float:
	return _amount * smoothstep(.105, .54, flight) * (1. - smoothstep(.6, 1., flight))


func flight_floor(at: Vector3, velocity: Vector3, dt: float, ground: RefCounted) -> float:
	var elapsed := flight * airtime
	var remaining := airtime - elapsed
	var end := at + velocity * remaining
	var landing: float = ground.height(end) + (ground.saddle_deck(end) if mounted else ground.sample(end))
	if _flight_floor == INF:
		var start := at - velocity * elapsed
		_flight_floor = ground.height(start) + (ground.saddle_deck(start) if mounted else ground.sample(start))
		_floor_speed = (landing - _flight_floor) / airtime
		_flight_floor += _floor_speed * elapsed
	else:
		var interval := remaining + dt
		var target_speed := (landing - _flight_floor) / interval
		var acceleration := 2. * (target_speed - _floor_speed) / interval
		_flight_floor += dt * (_floor_speed + .5 * acceleration * dt)
		_floor_speed += acceleration * dt
	return _flight_floor


func clearance_weight() -> float:
	return smoothstep(0., .18, flight) * (1. - smoothstep(.82, 1., flight))


func camera_lift() -> float:
	var progress := flight if mounted else inverse_lerp(TAKEOFF, TOUCHDOWN, _elapsed / _duration)
	var edge := minf(progress, 1. - progress)
	return _height * smoothstep(-.14 if mounted else -.095, .5, edge)


func reach_ground(t: float) -> float:
	var load := smoothstep(0., .07, _elapsed / _duration)
	return load * (1. - smoothstep(0., .12, flight)) * smoothstep(.83, .95, t)


func stride_step(phase: float, step: float, dt: float) -> float:
	var pushing := flight <= 0.
	var remaining := _duration * (TAKEOFF if pushing else TOUCHDOWN) - _elapsed
	if remaining <= -dt or dt <= 0. or step <= 0.:
		return step
	var frames := remaining / dt
	var projected := phase + step * (1. + frames)
	if pushing:
		var plant := fposmod(projected, .5)
		var target := clampf(plant, .095, .222) if plant < .32 else .565
		var grounded_frames := 1. + floorf(frames)
		return clampf(step + (target - plant) / grounded_frames, .15 * step, minf(.23, 2.45 * step))
	var adjustment := wrapf(.025 - projected, -.25, .25)
	var weight := smoothstep(.05, .43, flight)
	return clampf(step + weight * adjustment / maxf(1., 1. + frames), .25 * step, 1.85 * step)


func ankle(leg: Dictionary, side: float, goal: Vector3, robed: bool, armored: bool) -> Vector3:
	var front := side == _side
	var bend := _reach if front else _fold
	var stride := _stride if front else -_stride
	var target := Vector3(leg.hip.x + side * .045, .116 + bend, stride)
	if robed:
		target.z = -.115 + stride * .37
		target.y = .122 + bend * .27
	elif armored:
		target.z = -.085 + stride * .60
		target.y = .116 + minf(.235, bend * .58)
	return goal.lerp(target, tuck)


func arm(side: float, carrying: bool) -> Vector3:
	var back := side * _side
	var pose := Vector3(-.32 + back * _swing, -.68 + .37 * back, _spread + _wing_angle + .08 * back)
	if carrying and back < 0.:
		pose.y = -.58
		pose.z = maxf(.82, pose.z)
	return pose
