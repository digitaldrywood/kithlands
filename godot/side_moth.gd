extends "res://job_props.gd"

const PETALS := {"bell":"fffada","cup":"679ff0","star":"ffefd6","shade":"c68bdd","meadow":"ffd56b"}
const ROUTES := {"arch":1,"bell":1,"cup":1,"roof":2,"star":2,"shade":2}
var beds := {}
var harvest := {}
var lanterns: Array[MeshInstance3D] = []
var wings: Array[MeshInstance3D] = []


func _lantern(mat: Material) -> void:
	var c := Carving.new("lantern moth")
	c.beam(Vector3(0,0,.24),Vector3(0,0,-.23),.046,"ffdb83",.086)
	for side in [-1.,1.]:
		c.beam(Vector3(0,0,-.18),Vector3(.123*side,.12,-.38),.019,"fff5be",.005)
	var body := _part(self,c,mat)
	lanterns.append(body)
	for side in [-1.,1.]:
		var wing := Carving.new("eyespots")
		for z in [-1.,1.]:
			var tip := Vector3(side*(.51-.08*z),0,z*.28)
			wing.beam(Vector3.ZERO,tip*.75,.062,"6d3568",.176,8)
			wing.beam(tip*.75,tip,.176,"ed9548",.014,8)
			var eye := tip*.68
			wing.beam(eye,eye+Vector3.UP*.18,.09,"ffd872",.092)
			wing.beam(eye+Vector3.UP*.18,eye+Vector3.UP*.19,.058,"3e2b50")
		wings.append(_part(body,wing,mat))


func _bed(c: Carving, kind: String) -> void:
	for j in 7:
		var foot := Vector3.RIGHT.rotated(Vector3.UP,j*2.4)*(.32+j*.102)
		var heart := foot+Vector3.UP*(.66+.17*(j%3))
		c.beam(foot,heart,.034,"397144",.018)
		c.beam(foot+Vector3.UP*.29,foot*1.39+Vector3.UP*.49,.087,"79aa4f",.012)
		for i in 5:
			var edge := Vector3.RIGHT.rotated(Vector3.UP,i*TAU/5.+j)*.241
			c.beam(heart,heart+edge+Vector3.UP*(.19 if kind=="cup" else .071),.031,PETALS[kind],.09,5)
		c.beam(heart,heart+Vector3.UP*.11,.079,"e59a28")


func place(site: Dictionary, mat: Material) -> void:
	var kind: String = site.id.get_slice("_",2)
	var p := _site(site)
	beds[kind] = p
	var c := Carving.new(kind)
	if kind in PETALS:
		_bed(c,kind)
	else:
		c.beam(Vector3.LEFT*.62,Vector3(-.62,1.91,0),.085,"73422c")
		c.beam(Vector3(-.62,1.84,0),Vector3(.42,1.9,0),.075,"745335",.031)
		c.beam(Vector3.UP*1.86,Vector3.UP*1.52,.024,"ffe9ac")
		c.crag(Vector3.UP*1.04,Vector3(.199,.51,.19),["eac468","fff2ca"])
	if kind=="meadow":
		_lantern(mat)
		_lantern(mat)
		var hive := Carving.new("school skep")
		var tree := Carving.new("russet apples")
		tree.beam(Vector3.ZERO,Vector3.UP*1.7,.135,"70432e",.088)
		tree.crag(Vector3.UP*1.25,Vector3(.76,1.2,.71),["417240","789847"])
		for i in 7:
			var pos := Vector3.UP*i*.164
			hive.beam(pos,pos+Vector3.UP*.159,.63-.009*i*i,"d69743",.61-.009*i*i,12)
			tree.crag(Vector3.RIGHT.rotated(Vector3.UP,i*TAU/7.)*.72+Vector3.UP*(1.46+.24*(i%2)),Vector3.ONE*.127,["c53926"])
		harvest[1] = _part(p,hive,mat)
		harvest[2] = _part(p,tree,mat)
		for item in harvest.values():
			item.position.x = 1.31
	_commit(p,c,mat)


func refresh(v: Dictionary, still: bool) -> void:
	var state: Dictionary = v.get("side_bloom",{})
	visible = not state.is_empty()
	if not visible or lanterns.is_empty():
		return
	var stage := int(state.stage)
	for kind in beds:
		beds[kind].visible = not kind in ROUTES or ROUTES[kind]==state.route
	for i in harvest:
		harvest[i].visible = state.brood==i
	var t := 0. if still else Time.get_ticks_msec()*.001
	for i in lanterns.size():
		var body := lanterns[i]
		body.visible = stage>0 if i==0 else stage>=3
		if not body.visible:
			continue
		var pos: Vector3 = Vector3(state.x,0,state.z) if i==0 else beds.meadow.position
		pos.y = ground.height(pos) if ground else 0.
		var flying: bool = state.flying and i==0
		var beat := sin(t*(23. if flying else 4.)+i*PI)
		body.position = pos+Vector3(.68 if i else -.46,(1.97 if flying else 1.32)+sin(t*4.+i)*.105,0)
		body.rotation.y = .48 if i else -.48
		var angle := .49+beat*(.86 if flying else .32)
		wings[2*i].rotation.z = -angle
		wings[2*i+1].rotation.z = angle
