extends RefCounted

const Carving := preload("res://wild_carving.gd")
const PLATE := "496057"
const IRON := "222c34"
const BRASS := "c59451"
const AMBER := "ff9955"
static var parts := {}
var belly := false
var shell: Node3D
var legs: Array[Node3D] = []
var horns: Array[Node3D] = []
var phase := 0.
var speed := 0.
var inversion := 0.
var collapse := 0.


static func carapace(c: Carving) -> void:
	for i in 6:
		var z := -.69+.2*i
		var r: float = .475-.028*pow(i-3.,2.)
		c.beam(Vector3.BACK*z,Vector3.BACK*(z+.199),r,PLATE if i%2 else "41534d",.475-.028*pow(i-2.,2.),12)
		c.beam(Vector3.BACK*z,Vector3.BACK*(z+.023),r+.013,BRASS,-1.,12)
		c.beam(Vector3(0,r,z),Vector3(0,.475-.028*pow(i-2.,2.),z+.199),.032,IRON)


func fit(rig: Node3D) -> void:
	if parts.is_empty():
		var mat := StandardMaterial3D.new()
		mat.vertex_color_use_as_albedo = true
		mat.roughness = .375
		mat.metallic = .26
		for id in ["Beast","Fronds","PalpL","PalpR","LegL","LegR"]:
			var c := Carving.new(id)
			var s := -1. if id.ends_with("L") else 1.
			if id=="Beast":
				carapace(c)
				for i in 5:
					var z := -.531+i*.183
					var y: float = -.423+.034*pow(i-2.,2.)
					c.beam(Vector3(-.198,y,z),Vector3(.198,y,z),.092,AMBER)
			elif id=="Fronds":
				c.beam(Vector3.BACK*.417,Vector3.BACK*.794,.375,IRON,.239,10)
				for x in [-.195,.195]:
					c.beam(Vector3(x,.149,.621),Vector3(x,.145,.743),.058,"ffcb54")
			elif id.begins_with("Palp"):
				c.beam(Vector3.ZERO,Vector3(.149*s,-.108,.234),.1,BRASS,.077)
				c.beam(Vector3(.149*s,-.108,.234),Vector3(.052*s,.115,.401),.084,IRON,.031)
				c.beam(Vector3(.052*s,.115,.401),Vector3(-.035*s,.234,.387),.039,BRASS,.005)
			else:
				var elbow := Vector3(.34*s,.205,.111)
				var foot := Vector3(.529*s,-.483,.018)
				c.beam(Vector3.ZERO,elbow,.084,IRON,.063)
				c.beam(elbow,foot,.069,PLATE,.039)
				c.beam(foot,foot+Vector3(.101*s,-.02,.101),.045,BRASS,.011)
			var mesh := c.finish()
			mesh.surface_set_material(0,mat)
			parts[id] = mesh
	shell = rig.find_child("Beast",true,false)
	for id in ["Beast","Fronds","PalpL","PalpR"]:
		var node := rig.find_child(id,true,false) as MeshInstance3D
		node.mesh = parts[id]
		node.position = Vector3.ZERO
		if id.begins_with("Palp"):
			node.position = Vector3(-.137 if id=="PalpL" else .137,-.029,.679)
			horns.append(node)
	for i in 6:
		var leg := MeshInstance3D.new()
		leg.mesh = parts.LegL if i%2==0 else parts.LegR
		leg.position = Vector3(-.304 if i%2==0 else .304,-.054,-.362+.348*floori(i*.5))
		shell.add_child(leg)
		legs.append(leg)
	_pose(0.,0.,0.)


func advance(travel: Vector3,dt: float,hit: float,flinch: float) -> void:
	collapse = 0.
	speed = move_toward(speed,minf(1.,travel.length()/maxf(.001,dt*3.)),dt*9.)
	phase += dt*(2.48+speed*9.8+inversion*5.)
	inversion = move_toward(inversion,float(belly),dt*2.53)
	_pose(hit,flinch,0.)


func _pose(hit: float,flinch: float,falling: float) -> void:
	var tilt := smoothstep(.0,1.,inversion)
	var lift := sin(tilt*PI)
	shell.position = Vector3(0,.562+.372*lift+.016*sin(phase*2)-.136*falling,.214*hit-.083*flinch)
	shell.rotation = Vector3(hit*.153,0,PI*tilt+.074*flinch+falling*.786)
	for i in 6:
		var beat := phase+PI*((i+floori(.5*i))%2)
		var s := -1. if i%2==0 else 1.
		var stride := .047+speed*.371+tilt*.262
		legs[i].rotation.y = -s*((floori(i*.5)-1)*.411+stride*sin(beat))
		legs[i].rotation.z = s*(maxf(.0,cos(beat))*stride*.75+.652*falling)
	for i in 2:
		horns[i].rotation.y = (-1. if i==0 else 1.)*(.129*sin(phase)+hit*.52)


func fall(actor: Node3D,dt: float) -> bool:
	collapse = minf(.77 if actor.loot_id!="" else 1.,collapse+dt)
	_pose(0.,0.,smoothstep(.018,.682,collapse))
	actor.loot_lift = .89
	return collapse>=1.
