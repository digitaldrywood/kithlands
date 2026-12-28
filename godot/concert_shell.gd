extends "res://job_props.gd"

const DOORS := {"conch_pearl": 1, "conch_fan": 2, "conch_spiral": 4}
const PEARL := "f7edd5"
const REEF := "417680"
const GOLD := "e8ac52"
const CORAL := "e37866"
const SIGNS := {"ring": [16, GOLD], "triangle": [3, "48b6ff"], "square": [4, "c986fc"]}
var reeds := {}
var patches := {}
var gauges := {}
var bubbles := []
var seal: MeshInstance3D
var shell: MeshInstance3D
var light: MeshInstance3D


func _ring(c: Carving, p: Vector3, size: float, n: int, tint: String) -> void:
	var d := Vector3.UP.rotated(Vector3.BACK,PI/4. if n == 4 else 0.)*size
	for i in n:
		var end := d.rotated(Vector3.BACK,TAU/n)
		c.beam(p+d,p+end,.029,tint)
		d = end


func place(site: Dictionary, mat: Material) -> void:
	var prop := _site(site)
	var id: String = site.id
	var c := Carving.new(id)
	if id in DOORS:
		var bit: int = DOORS[id]
		c.beam(Vector3.ZERO,Vector3.UP*.22,.78,REEF,.65,14)
		for i in 9:
			var x := .146*(i-4)
			var h := 1.44 + sqrt(.46-x*x)
			c.slab(Vector3(x,h*.5,0),Vector3(.14,h,.22),"3d5967" if i%2 else REEF)
			c.beam(Vector3(x,h,.02),Vector3(x,h+.12,.02),.097,PEARL)
		for y in [.49,1.43]:
			c.slab(Vector3(0,y,.14),Vector3(1.28,.075,.06),GOLD)
		if bit == 1:
			for i in 7:
				c.beam(Vector3(-.37,.71+.09*i,.19),Vector3(-.37,.785+.09*i,.19),.057,PEARL)
		elif bit == 2:
			for i in 7:
				var root := Vector3(-.33,.79,.17)
				c.beam(root,root+Vector3.UP.rotated(Vector3.BACK,.22*(i-3))*.39,.018,CORAL,.04)
		else:
			_spiral(c,Vector3(-.32,1.,.17),.22)
		var reed := Carving.new(id)
		reed.beam(Vector3.ZERO,Vector3.UP*.69,.035,"b9d972",.019)
		reed.beam(Vector3.UP*.68,Vector3.UP*.88,.055,GOLD)
		reeds[id] = _part(prop,reed,mat)
		reeds[id].position = Vector3(0,.55,.25)
		var patch := Carving.new(id)
		patch.slab(Vector3(.01,1.51,.19),Vector3(.28,.29,.035),CORAL,0.,.08)
		patch.beam(Vector3(0,1.51,.2),Vector3(0,1.51,.24),.068,PEARL)
		patches[id] = _part(prop,patch,mat)
		for key in SIGNS:
			var gauge := Carving.new(id)
			gauge.beam(Vector3(0,2.1,0),Vector3(0,2.68,0),.061,GOLD)
			gauge.beam(Vector3(0,2.66,-.12),Vector3(0,2.66,.09),.48,REEF,.48,16)
			_ring(gauge,Vector3(0,2.66,.13),.36,SIGNS[key][0],SIGNS[key][1])
			gauges[id+key] = _part(prop,gauge,mat)
	elif id == "conch_shell":
		shell = prop
		c.beam(Vector3.ZERO,Vector3.UP*.57,.94,REEF,.61,14)
		c.beam(Vector3.UP*.56,Vector3.UP*.69,.63,GOLD,.83,14)
		for i in 17:
			var ray := Vector3.UP.rotated(Vector3.BACK,(i-8)*.167)
			var base := Vector3(0,.72,-.12)
			var lip := base+ray*(1.52-absf(i-8)*.057)
			c.beam(base,lip,.075,CORAL if i%2 else "ffb48d",.138)
			c.beam(lip,lip+ray*.17,.145,PEARL,.08)
		_spiral(c,Vector3(0,1.25,.13),.62)
		var jewel := Carving.new(id)
		jewel.beam(Vector3(0,1.26,.17),Vector3(0,1.26,.43),.23,"79f4e0",.14,12)
		light = _part(prop,jewel,mat)
	elif id == "conch_grate":
		for x in [-.74,.74]:
			c.slab(Vector3(x,.13,0),Vector3(.09,.19,1.12),REEF)
		for i in 7:
			if i != 4:
				c.slab(Vector3(0,.15,.16*(i-3)),Vector3(1.48,.065,.08),GOLD)
		var bar := Carving.new(id)
		bar.slab(Vector3(0,.15,.16),Vector3(1.48,.08,.1),CORAL)
		seal = _part(prop,bar,mat)
	elif id in ["conch_eddy","conch_plume"]:
		c.beam(Vector3.ZERO,Vector3.UP*.09,.63,REEF,.55,13)
		c.beam(Vector3.UP*.09,Vector3.UP*.11,.49,"46bdcc",.49,13)
		for i in 8:
			var bubble := Carving.new(id)
			_ring(bubble, Vector3.ZERO,.053+.011*(i%4),8,"bbfaff")
			var bead := _part(prop,bubble,mat)
			bead.position = Vector3(.31*sin(i*4.),.22+i*.17,.24*cos(i*3.))
			bubbles.append(bead)
	elif id == "conch_tank":
		c.beam(Vector3.ZERO,Vector3.UP*.84,.55,REEF,.72,16)
		c.beam(Vector3.UP*.84,Vector3.UP*.95,.79,GOLD,.75,16)
		c.beam(Vector3.UP*.95,Vector3.UP*.97,.68,"51cddb",.68,16)
		for i in 3:
			var sign_data: Array = SIGNS[SIGNS.keys()[i]]
			_ring(c,Vector3(.39*(i-1),.59,.72),.151,sign_data[0],sign_data[1])
	else:
		for x in [-.51,.51]:
			c.beam(Vector3(x,0,0),Vector3(x,1.83,0),.086,REEF)
		c.slab(Vector3(0,1.18,0),Vector3(1.42,1.2,.18),"2c4651")
		for i in 3:
			_ring(c,Vector3(.42*(i-1),1.32,.15),.162,14,PEARL)
			c.beam(Vector3(.42*(i-1),1.32,.17), Vector3(.42*(i-1)+.087,1.4,.17),.023,CORAL)
			c.slab(Vector3(.42*(i-1),.92,.13),Vector3(.28,.11,.045),GOLD)
	_commit(prop,c,mat)


func _spiral(c: Carving, base: Vector3, r: float) -> void:
	var prev := base
	for i in range(1,29):
		var next := base+Vector3.UP.rotated(Vector3.BACK,i*.44)*r*i/28.
		c.beam(prev,next,r*.095,PEARL)
		prev = next


func refresh(v: Dictionary, still: bool) -> void:
	if not shell:
		return
	for id in reeds:
		var bit: int = DOORS[id]
		var testing: bool = id == v.get("holding","")
		reeds[id].visible = testing or bool(int(v.get("tested",0)) & bit)
		reeds[id].rotation.z = 0. if testing else (-.46 if int(v.get("inward",0)) & bit else .46)
		patches[id].visible = bool(int(v.get("marked",0)) & bit)
	var selected: String = v.get("sample","")+v.get("shape","")
	for key in gauges:
		gauges[key].visible = key == selected
	seal.visible = v.get("sealed",false)
	light.visible = v.get("singing",false) or v.get("sounded",false)
	var flowing: bool = not seal.visible and v.get("sample","") != ""
	for bead in bubbles:
		bead.visible = flowing
	set_process(flowing and not still)


func _process(_delta: float) -> void:
	var t := Time.get_ticks_msec()*.00069
	for i in bubbles.size():
		bubbles[i].position.y = .17+fmod(t+.17*i,1.36)
