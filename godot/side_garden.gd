extends "res://job_props.gd"

const BOWLS := ["side_bowls_milk","side_bowls_roots","side_bowls_pears"]
const FORKS := ["side_wasps_west","side_wasps_east"]
const CEDAR := "905034"
const TWINE := "dea361"
var kitchen := {}
var thorns := {}
var leaves := {}
var fruit := {}
var swarm := {}
var bag: MeshInstance3D


func place(site: Dictionary, mat: Material) -> void:
	var id: String = site.id
	var prop := _site(site)
	var c := Carving.new(id)
	if id.begins_with("side_bowls_"):
		kitchen[id] = prop
		for x in [-.44,.44]:
			c.slab(Vector3(x,.42,0),Vector3(.116,.84,.54),CEDAR)
		c.slab(Vector3.UP*.88,Vector3(1.18,.1,.69),TWINE)
		if id in BOWLS:
			var i := BOWLS.find(id)
			c.beam(Vector3.UP*.93,Vector3.UP*1.17,.17,["4976b7","ba4539","53834a"][i],.345,16)
			c.beam(Vector3.UP*1.17,Vector3.UP*1.19,.3,["fcf5ce","db7748","dbc451"][i],.3,16)
			var herb := Carving.new("garnish")
			for j in 5:
				var at := Vector3.RIGHT.rotated(Vector3.UP,TAU*j/5)*.107
				herb.slab(at+Vector3.UP*1.206,Vector3(.167,.02,.064),["599f48","95a978","6e7734"][i],TAU*j/5)
			leaves[i] = _part(prop,herb,mat)
		else:
			for i in 3:
				var offset := Vector3((i-1)*.36,.963,0)
				c.slab(offset,Vector3(.31,.036,.511),"ffdfab")
				for j in 3:
					c.slab(offset+Vector3(0,.024,(j-1)*.117),Vector3(.16,.019,.082),"597b41",.43*j)
	else:
		thorns[id] = prop
		if id in FORKS:
			var k := FORKS.find(id)
			c.beam(Vector3.ZERO,Vector3.UP*.97,.099,CEDAR,.069)
			for x in [-.34,.34]:
				c.beam(Vector3.UP*.8,Vector3(x,1.47,0),.068,CEDAR,.029)
				c.beam(Vector3(x*.85,1.32,0),Vector3(x*1.4,1.38,0),.036,TWINE,.002)
			c.rope(Vector3(-.34,1.42,0),Vector3(.34,1.42,0),.28,.021,TWINE)
			var decoy := Carving.new("decoy")
			decoy.crag(Vector3.UP*1.13,Vector3(.17,.32,.17),["d14b33" if k==0 else "f2bf49"],9,.72)
			fruit[k] = _part(prop,decoy,mat)
			var wasp := Carving.new("thorn wasp")
			for i in 5:
				wasp.beam(Vector3(0,0,-.234+i*.102),Vector3(0,0,-.14+i*.102),.118,"34262a" if i%2==0 or k==1 else "eabe55")
			for x in [-1.,1.]:
				wasp.slab(Vector3(x*.185,.096,0),Vector3(.314,.019,.152),"a8d8da",x*.43)
				wasp.beam(Vector3(x*.051,0,.28),Vector3(x*.077,.064,.36),.018,TWINE,.009)
			wasp.beam(Vector3(0,0,-.22),Vector3(0,-.087,-.38),.064,"513d2b",.002)
			swarm[k] = _part(self,wasp,mat)
		else:
			c.crag(Vector3.DOWN*.11,Vector3(.65,.44,.45),["76776b","887864"])
			var case_mesh := Carving.new("satchel")
			case_mesh.slab(Vector3.UP*.59,Vector3(.84,.57,.41),CEDAR)
			case_mesh.slab(Vector3(0,.733,.214),Vector3(.842,.296,.033),"ad6235")
			case_mesh.slab(Vector3(0,.612,.253),Vector3(.102,.128,.058),TWINE)
			bag = _part(prop,case_mesh,mat)
	_commit(prop,c,mat)


func refresh(v: Dictionary, still: bool) -> void:
	if kitchen.is_empty() and thorns.is_empty():
		return
	var cook: Dictionary = v.get("side_bowls",{})
	var bait: Dictionary = v.get("side_wasps",{})
	for prop in kitchen.values():
		prop.visible = not cook.is_empty()
	for i in leaves:
		leaves[i].visible = int(cook.get("dressed",0)) & (1<<i) != 0
	for prop in thorns.values():
		prop.visible = not bait.is_empty()
	var saved: bool = bait.get("recovered",false)
	if bag:
		bag.visible = not saved
	var active: Array = bait.get("feeding",[])
	for i in swarm:
		var feeding: bool = i<active.size() and active[i]>0.
		fruit[i].visible = feeding
		swarm[i].visible = not saved and not bait.is_empty() and bag != null
		if swarm[i].visible:
			var t := float(i)*PI + (0. if still else Time.get_ticks_msec()*.0027)
			var anchor: Node3D = thorns[FORKS[i]] if feeding else thorns.side_wasps_case
			swarm[i].position = anchor.position + Vector3(.69*cos(t),1.62+.13*sin(t*3.),.69*sin(t))
			swarm[i].rotation.y = -t
