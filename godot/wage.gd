extends "res://job_props.gd"

const OAK := "773d2e"
const GILT := "f6c763"
const BRONZE := "c27e45"
const RUBY := "a5372f"
const BASALT := "453343"
const COPPER := "a45738"
const TEAL := "3c8182"
const IVORY := "edd3a4"
var proofs := {}
var bars: MeshInstance3D
var token: MeshInstance3D
var balance: MeshInstance3D
var watch: MeshInstance3D
var door: MeshInstance3D
var plate: MeshInstance3D
var bowls: MeshInstance3D
var forge: MeshInstance3D


func _init() -> void:
	hide()


func place(site: Dictionary, mat: Material) -> void:
	if site.get("prop","")=="npc":
		return
	var id: String = site.id
	var prop := _site(site)
	var c := Carving.new(id)
	if id in ["wage_board","wage_rota","wage_court"]:
		_roll(c,prop,mat,id)
	elif id=="wage_gate":
		for z in [-1.24,1.24]:
			for i in 6:
				c.slab(Vector3(0,.196+.391*i,z),Vector3(.52,.383,.47),BASALT if i%2 else OAK)
		c.slab(Vector3(0,2.452,0),Vector3(.671,.239,3.127),BRONZE)
		var grille := Carving.new(id)
		for i in 7:
			var foot := Vector3(0,.151,(i-3)*.299)
			grille.beam(foot,foot+Vector3.UP*2.153,.046,BASALT)
			grille.beam(foot,foot+Vector3.DOWN*.145,.068,GILT,.004)
		for h in [.353,1.961]:
			grille.slab(Vector3(0,h,0),Vector3(.113,.125,2.16),COPPER)
		bars = _part(prop,grille,mat)
	elif id=="wage_press":
		_plinth(c)
		for x in [-.51,.51]:
			c.beam(Vector3(x,.89,0),Vector3(x,1.869,0),.078,BASALT)
		c.slab(Vector3.UP*1.878,Vector3(1.292,.181,.436),BRONZE)
		c.beam(Vector3.UP*1.09,Vector3.UP*2.133,.097,BASALT)
		for i in 8:
			c.beam(Vector3.UP*(1.25+.069*i),Vector3.UP*(1.286+.069*i),.126,COPPER,.127,9)
		c.beam(Vector3(-.711,2.134,0),Vector3(.711,2.134,0),.056,GILT)
		c.beam(Vector3.UP*1.071,Vector3.UP*1.236,.257,BASALT,.14,10)
		var coin := Carving.new(id)
		coin.beam(Vector3.UP*.953,Vector3.UP*1.014,.192,GILT,.181,12)
		token = _part(prop,coin,mat)
	elif id=="wage_arm":
		_balance(c,prop,mat)
	elif id=="wage_door":
		var panel := Carving.new(id)
		for i in 7:
			panel.slab(Vector3((i-3)*.238,1.097,0),Vector3(.227,2.144,.106),OAK if i%2 else COPPER)
		for x in [-.91,.91]:
			c.beam(Vector3(x,0,0),Vector3(x,2.29,0),.108,BASALT)
		c.slab(Vector3.UP*2.312,Vector3(2.17,.162,.315),BRONZE)
		panel.slab(Vector3(-.494,.39,.088),Vector3(.779,.116,.114),BASALT)
		panel.arch(Vector3(.519,1.06,.13),.102,.036,.074,[GILT],11,TAU)
		door = _part(prop,panel,mat)
		var hinge := Carving.new(id)
		hinge.slab(Vector3(-.474,1.834,.087),Vector3(.871,.211,.103),GILT)
		for x in [-.749,-.213]:
			hinge.beam(Vector3(x,1.834,.13),Vector3(x,1.834,.19),.058,BASALT)
		plate = _part(prop,hinge,mat)
	elif id=="wage_counter":
		_service(c,prop,mat)
	else:
		prop.queue_free()
		return
	_commit(prop,c,mat)


func _plinth(c: Carving) -> void:
	c.slab(Vector3.UP*.399,Vector3(1.144,.798,.823),BASALT)
	c.slab(Vector3.UP*.869,Vector3(1.412,.148,.971),COPPER)


func _roll(c: Carving, prop: Node3D, mat: Material, id: String) -> void:
	_plinth(c)
	c.slab(Vector3.UP*.958,Vector3(1.03,.021,.732),IVORY)
	for i in 4:
		c.slab(Vector3(0,.981,.151*(i-1.5)),Vector3(.768,.017,.023),OAK)
	if id=="wage_rota":
		for i in 2:
			var seal := Carving.new("seal")
			seal.beam(Vector3.ZERO,Vector3.UP*.042,.101,RUBY if i==0 else TEAL,.106,9)
			proofs[1<<i] = _part(prop,seal,mat)
			proofs[1<<i].position = Vector3(.298,.989,.161 if i==0 else -.161)
	else:
		for x in [-.535,.535]:
			if id=="wage_board":
				c.beam(Vector3(x,.991,-.407),Vector3(x,.991,.407),.066,IVORY,.066,9)
			else:
				c.beam(Vector3(x,.941,-.317),Vector3(x,1.654,-.317),.053,GILT)
				c.beam(Vector3(x,1.607,-.317),Vector3(x,1.829,-.317),.116,RUBY,.021,8)


func _balance(c: Carving, prop: Node3D, mat: Material) -> void:
	c.beam(Vector3.ZERO,Vector3.UP*1.429,.179,BASALT,.083)
	c.beam(Vector3(0,1.372,-.132),Vector3(0,1.372,.21),.11,BRONZE)
	var arm := Carving.new("beam")
	arm.slab(Vector3.ZERO,Vector3(2.312,.137,.118),COPPER)
	for i in 11:
		arm.slab(Vector3((i-5)*.208,0,.062),Vector3(.036,.132,.019),IVORY)
	_pan(arm,-.624,COPPER)
	balance = _part(prop,arm,mat)
	balance.position = Vector3(0,1.372,.228)
	var right := Carving.new("watch")
	_pan(right,0.,GILT)
	watch = _part(balance,right,mat)


func _pan(c: Carving, x: float, tint: String) -> void:
	c.beam(Vector3(x,0,0),Vector3(x,-.457,0),.023,IVORY)
	c.beam(Vector3(x,-.514,0),Vector3(x,-.439,0),.165,BASALT,.228,9)
	c.beam(Vector3(x,-.438,0),Vector3(x,-.36,0),.144,tint,.138,9)


func _service(c: Carving, prop: Node3D, mat: Material) -> void:
	for x in [-.884,.884]:
		c.slab(Vector3(x,.416,0),Vector3(.16,.832,.804),OAK)
	c.slab(Vector3.UP*.887,Vector3(2.141,.132,.972),BRONZE)
	var meal := Carving.new("soup")
	for i in 3:
		var base := Vector3((i-1)*.663,.953,0)
		meal.beam(base,base+Vector3.UP*.241,.141,TEAL,.29,10)
		meal.beam(base+Vector3.UP*.231,base+Vector3.UP*.246,.257,"d47e21",.257,10)
		meal.beam(base+Vector3(.073,.234,0),base+Vector3(.276,.441,.091),.022,IVORY)
		for j in 2:
			meal.slab(base+Vector3(.079*j,.249,.089*j),Vector3(.079,.044,.078),"6c8639")
	for z in [-.922,.922]:
		for x in [-.693,.693]:
			meal.slab(Vector3(x,.244,z),Vector3(.216,.489,.364),OAK)
		meal.slab(Vector3(0,.525,z),Vector3(1.898,.089,.376),BRONZE)
	bowls = _part(prop,meal,mat)
	var kit := Carving.new("tools")
	kit.beam(Vector3(-.392,.948,0),Vector3(-.392,1.309,0),.326,BASALT,.153,8)
	kit.slab(Vector3(-.392,1.391,0),Vector3(.826,.187,.447),BASALT)
	kit.beam(Vector3(-.774,1.398,0),Vector3(-1.129,1.413,0),.103,BASALT,.021)
	kit.beam(Vector3(.328,.99,0),Vector3(.548,1.637,0),.049,OAK)
	kit.slab(Vector3(.551,1.641,0),Vector3(.556,.226,.222),COPPER,0.,-.32)
	kit.slab(Vector3(.548,1.641,0),Vector3(.146,.247,.243),GILT,0.,-.32)
	for i in 3:
		kit.slab(Vector3(.683,.998+.086*i,.193),Vector3(.428,.073,.148),GILT if i%2 else BASALT)
	forge = _part(prop,kit,mat)


func refresh(v: Dictionary, _still: bool) -> void:
	visible = not v.is_empty()
	if not visible:
		return
	for bit in proofs:
		proofs[bit].visible = bool(int(v.get("accounts",0))&bit)
	if bars:
		bars.position.y = 1.989 if v.get("raised",false) else 0.
	if token:
		token.visible = v.get("struck",false) and not v.get("verified",false)
	if balance:
		var notch := int(v.get("notch",1))
		balance.rotation.z = (3-notch)*.111 if v.get("struck",false) else 0.
		watch.position.x = notch*.208
	var crew := int(v.get("service",0))
	if plate:
		plate.visible = crew==2 and int(v.get("tasks",0))>0
		door.rotation.z = 0. if plate.visible else -.091
	if bowls:
		bowls.visible = crew==1 and v.get("open",false)
		forge.visible = crew==2 and v.get("open",false)
