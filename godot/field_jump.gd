extends RefCounted

signal contact(landing: bool)

const TAKEOFF := .145
const TOUCHDOWN := .825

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


func _init(profile: Dictionary, reduced: bool) -> void:
	_amount = .44 if reduced else 1.
	_height = profile.height * _amount
	_duration = profile.duration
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


func advance(dt: float) -> bool:
	var previous := _elapsed / _duration
	_elapsed += dt
	var t := _elapsed / _duration
	if previous < TAKEOFF and t >= TAKEOFF:
		contact.emit(false)
	if previous < TOUCHDOWN and t >= TOUCHDOWN:
		contact.emit(true)
	var flight := clampf(inverse_lerp(TAKEOFF, TOUCHDOWN, t), 0., 1.)
	lift = _height * 4. * flight * (1. - flight)
	tuck = _amount * smoothstep(0., .43, flight) * smoothstep(0., .49, 1. - flight)
	var load := smoothstep(0., .08, t) * (1. - smoothstep(.08, TAKEOFF, t))
	var land := smoothstep(TOUCHDOWN, .89, t) * (1. - smoothstep(.89, 1., t))
	compression = _amount * _dip * (.82 * load + land)
	torso = Vector3(
		_drive * tuck + 1.4 * compression,
		_side * _bank * tuck * (1.65 - flight),
		_side * _bank * tuck * -.67
	)
	_wing_angle = _sweep * cos(PI * flight)
	return t < 1.


func ankle(leg: Dictionary, side: float, goal: Vector3, robed: bool) -> Vector3:
	var front := side == _side
	var bend := _reach if front else _fold
	var stride := _stride if front else -_stride
	var target := Vector3(leg.hip.x + side * .045, .116 + bend, stride)
	if robed:
		target.z = -.115 + stride * .37
		target.y = .122 + bend * .27
	return goal.lerp(target, tuck)


func arm(side: float, carrying: bool) -> Vector3:
	var back := side * _side
	var pose := Vector3(-.32 + back * _swing, -.68 + .37 * back, _spread + _wing_angle + .08 * back)
	if carrying and back < 0.:
		pose.y = -.58
		pose.z = maxf(.82, pose.z)
	return pose
