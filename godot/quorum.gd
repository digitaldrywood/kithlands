extends "res://job_props.gd"

const SLATE := "526374"
const COPPER := "cf7946"
const BRASS := "edb864"
const OAK := "815438"
const VELVET := "763454"
const INK := "292433"
const CHALK := "f2dfbb"
const BENCHES := {"quorum_lamp":1,"quorum_rope":2,"quorum_pick":4}
var screens := {}
var tokens := {}
var hands := {}
var stool: MeshInstance3D
var seat: MeshInstance3D
var petition: MeshInstance3D
var weights := []
var balance: MeshInstance3D
var scope: MeshInstance3D
var boxes: MeshInstance3D
var impressions: MeshInstance3D
var casting: MeshInstance3D
var abutments := {}
var span: MeshInstance3D


func _init() -> void:
	hide()


func place(site: Dictionary, mat: Material) -> void:
	var id: String = site.id
	if id in ["quorum_apprentice","quorum_clerk"]:
		return
	var prop := _site(site)
	var c := Carving.new(id)
	if id in BENCHES:
		_ballot(c,prop,mat,BENCHES[id])
	elif id in ["quorum_near","quorum_far"]:
		for x in [-.912,.912]:
			c.beam(Vector3(x,0,0),Vector3(x,1.13,0),.157,SLATE,.132,8)
			c.beam(Vector3(x,1.13,0),Vector3(x,1.287,0),.171,COPPER,.094,8)
			c.beam(Vector3(x,1.287,0),Vector3(x,1.468,0),.088,BRASS,.013)
		abutments[id] = prop.position
		if abutments.size()==2:
			_bridge(mat)
	elif id=="quorum_stool" or id=="quorum_board":
		if id=="quorum_board":
			_counter(c)
			c.slab(Vector3.UP*.953,Vector3(.764,.021,.613),CHALK)
			for i in 4:
				c.slab(Vector3(0,.969,.097*(i-1.5)),Vector3(.524,.013,.023),INK)
			var seal := Carving.new(id)
			seal.beam(Vector3.ZERO,Vector3.UP*.053,.113,VELVET,.106,9)
			petition = _part(prop,seal,mat)
			petition.position = Vector3(.267,.979,.197)
			seat = _stool(prop,mat)
			seat.position.x = 1.34
		else:
			c.slab(Vector3.UP*.059,Vector3(1.084,.118,.951),SLATE)
			c.slab(Vector3(.48,.759,-.378),Vector3(.126,1.451,.128),OAK)
			for i in 4:
				c.slab(Vector3(.48,.653+i*.227,-.378),Vector3(.177,.049,.15),BRASS)
			stool = _stool(prop,mat)
			stool.position.y = .121
	elif id=="quorum_dais":
		for x in [-.81,.81]:
			c.beam(Vector3(x,0,0),Vector3(x,1.3,0),.103,SLATE)
		c.beam(Vector3(-.917,1.296,0),Vector3(.917,1.296,0),.072,COPPER)
		c.beam(Vector3(.381,0,.29),Vector3(.381,1.769,.29),.034,OAK)
		var sight := Carving.new("rail")
		sight.arch(Vector3.ZERO,.22,.046,.061,[BRASS],16,TAU)
		sight.slab(Vector3.ZERO,Vector3(.456,.024,.024),INK)
		sight.slab(Vector3(.311,0,0),Vector3(.174,.064,.052),BRASS)
		scope = _part(prop,sight,mat)
		scope.position.z = .29
	elif id=="quorum_die":
		_counter(c)
		for i in [-1,1]:
			c.slab(Vector3(.329*i,1.071,0),Vector3(.619,.245,.724),INK)
			c.beam(Vector3(.329*i,1.187,0),Vector3(.329*i,1.204,0),.224,SLATE,.224,12)
		var coin := Carving.new(id)
		coin.beam(Vector3.ZERO,Vector3.UP*.088,.206,BRASS,.196,12)
		coin.slab(Vector3.UP*.091,Vector3(.172,.022,.172),COPPER,PI*.25)
		casting = _part(prop,coin,mat)
		casting.position = Vector3(.329,1.208,0)
	elif id=="quorum_scale":
		_counter(c)
		c.beam(Vector3.UP*.924,Vector3.UP*1.971,.079,COPPER,.045)
		var arm := Carving.new(id)
		arm.beam(Vector3.LEFT*.758,Vector3.RIGHT*.758,.038,BRASS)
		for x in [-.661,.661]:
			var pan := Vector3(x,-.549,0)
			for i in 3:
				arm.beam(Vector3(x,0,0),pan+Vector3.RIGHT.rotated(Vector3.UP,i*TAU/3)*.223,.013,CHALK)
			arm.beam(pan-Vector3.UP*.071,pan,.142,BRASS,.229,11)
			if x<0:
				arm.beam(pan,pan+Vector3.UP*.093,.113,COPPER,.104,8)
		balance = _part(prop,arm,mat)
		balance.position = Vector3(0,1.925,.118)
		for i in 5:
			var weight := Carving.new("dram")
			weight.beam(Vector3.ZERO,Vector3.UP*.063,.107,BRASS if i%2 else SLATE,.107,9)
			var disc := _part(balance,weight,mat)
			disc.position = Vector3(.661,-.549+i*.071,0)
			weights.append(disc)
	else:
		prop.queue_free()
		return
	_commit(prop,c,mat)


func _counter(c: Carving) -> void:
	c.slab(Vector3.UP*.431,Vector3(1.32,.862,.742),SLATE)
	c.slab(Vector3.UP*.894,Vector3(1.578,.09,.867),COPPER)


func _stool(prop: Node3D, mat: Material) -> MeshInstance3D:
	var s := Carving.new("seat")
	for x in [-.246,.246]:
		for z in [-.22,.22]:
			s.beam(Vector3(x,0,z),Vector3(x*.74,.471,z*.74),.052,OAK)
	for i in 2:
		s.slab(Vector3(0,.161*(i+1),.644-i*.235),Vector3(.584,.084,.261),OAK)
		for x in [-.21,.21]:
			s.beam(Vector3(x,0,.644-i*.235),Vector3(x,.161*(i+1),.644-i*.235),.033,COPPER)
	s.beam(Vector3.UP*.461,Vector3.UP*.552,.394,COPPER,.398,12)
	s.beam(Vector3.UP*.552,Vector3.UP*.597,.35,OAK,.35,12)
	return _part(prop,s,mat)


func _ballot(c: Carving, prop: Node3D, mat: Material, bit: int) -> void:
	c.beam(Vector3.ZERO,Vector3.UP*.853,.31,SLATE,.246,8)
	c.beam(Vector3.UP*.853,Vector3.UP*.935,.532,COPPER,.532,8)
	if bit==1:
		c.beam(Vector3.UP*.293,Vector3.UP*.49,.329,BRASS,.316,8)
	elif bit==2:
		for i in 3:
			var h := .307+i*.088
			c.beam(Vector3.UP*h,Vector3.UP*(h+.069),.336,CHALK,.328,8)
	else:
		c.slab(Vector3(0,.384,.308),Vector3(.067,.49,.069),OAK,0.,-.38)
		c.slab(Vector3(.078,.583,.308),Vector3(.451,.091,.074),CHALK,0.,-.38)
	var veil := Carving.new("curtain")
	for i in 8:
		var a := (i-3.5)*.361
		veil.slab(Vector3(.49*sin(a),1.318,-.49*cos(a)),Vector3(.19,.846,.062),VELVET if i%2 else "903752",-a)
	screens[bit] = _part(prop,veil,mat)
	var ballot := Carving.new("token")
	ballot.beam(Vector3.UP*.935,Vector3.UP*1.047,.159,BRASS,.176,10)
	tokens[bit] = _part(prop,ballot,mat)
	var palm := Carving.new("hands")
	palm.slab(Vector3.UP*1.283,Vector3(.269,.269,.104),BRASS)
	for i in 4:
		palm.slab(Vector3((i-1.5)*.069,1.506,0),Vector3(.056,.214 if i in [1,2] else .183,.086),BRASS)
	palm.slab(Vector3(.164,1.337,0),Vector3(.086,.216,.082),BRASS,0.,-.64)
	hands[bit] = _part(prop,palm,mat)


func _bridge(mat: Material) -> void:
	var start: Vector3 = abutments.quorum_near
	var finish: Vector3 = abutments.quorum_far
	var c := Carving.new("walkway")
	var locks := Carving.new("boxes")
	var marks := Carving.new("carvings")
	for i in 40:
		c.slab(start.lerp(finish,(i+.5)/40.),Vector3(1.8,.108,.39),OAK if i%2 else "975e3b")
	for side in [-1,1]:
		var shift := Vector3(side*.884,.916,0)
		c.beam(start+shift,finish+shift,.079,OAK)
		c.beam(start+shift-Vector3.UP*.91,finish+shift-Vector3.UP*.91,.11,SLATE)
		for i in 9:
			var post := start.lerp(finish,i/8.)+shift
			c.beam(post-Vector3.UP*.92,post,.067,COPPER)
	for end in [start,finish]:
		locks.slab(end+Vector3(.898,1.307,0),Vector3(.529,.409,.443),COPPER)
		locks.slab(end+Vector3(.898,1.468,0),Vector3(.559,.051,.472),BRASS)
		locks.slab(end+Vector3(.898,1.329,.232),Vector3(.094,.102,.024),INK)
	for i in 11:
		var mark := start.lerp(finish,(i+1)/12.)+Vector3(-.884,.991,0)
		marks.slab(mark,Vector3(.102,.013,.116),BRASS)
		for j in 4:
			marks.slab(mark+Vector3(.069,.006,.028*(j-1.5)),Vector3(.056,.012,.019),BRASS)
	span = _part(self,c,mat)
	boxes = _part(span,locks,mat)
	impressions = _part(span,marks,mat)


func refresh(v: Dictionary, _still: bool) -> void:
	visible = not v.is_empty()
	if not visible:
		return
	var rule := int(v.get("rule",0))
	for bit in screens:
		screens[bit].visible = rule==2
		hands[bit].visible = rule==1
		tokens[bit].visible = bool(int(v.get("counted",0)) & bit)
	if scope:
		scope.position.y = 1.21+.225*int(v.get("height",0))
	if stool:
		stool.visible = not v.get("carrying",false) and not v.get("stool",false)
	if seat:
		seat.visible = v.get("stool",false)
		petition.visible = rule>0
	if balance:
		balance.rotation.z = .211*int(v.get("tilt",0))
		for i in weights.size():
			weights[i].visible = i<int(v.get("weight",0))
	if casting:
		casting.visible = v.get("cast",false) and not v.get("weighed",false)
	if span:
		span.visible = v.get("bridge",false)
		boxes.visible = rule==2
		impressions.visible = rule==1
