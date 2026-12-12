extends SceneTree
## STUDIO_OUT=/absolute/new/path godot --path godot --script "$PWD/art/creature_studies.gd"
const ACTOR := preload("res://field_actor.gd")
const SIZE := {
	"wolf": [3.04, .62],
	"slime": [2.12, .48],
	"goblin": [2.02, .83],
	"bat": [3.21, 1.18],
	"boss": [4.84, 1.48],
	"archivist": [4.70, 1.58]
}
var stage := SubViewport.new()
var lens := Camera3D.new()


func _initialize() -> void:
	call_deferred("run")


func run() -> void:
	var out := OS.get_environment("STUDIO_OUT")
	assert(out.is_absolute_path())
	DirAccess.make_dir_recursive_absolute(out)
	stage.size = Vector2i(512, 512)
	stage.own_world_3d = true
	stage.msaa_3d = Viewport.MSAA_4X
	stage.render_target_update_mode = SubViewport.UPDATE_ALWAYS
	root.add_child(stage)
	stage.add_child(lens)
	lens.projection = Camera3D.PROJECTION_ORTHOGONAL
	var env := Environment.new()
	env.background_mode = Environment.BG_COLOR
	env.background_color = Color("343d47")
	env.ambient_light_source = Environment.AMBIENT_SOURCE_COLOR
	env.ambient_light_color = Color("c8ddff")
	env.ambient_light_energy = .59
	lens.environment = env
	for i in 3:
		var lamp := DirectionalLight3D.new()
		stage.add_child(lamp)
		lamp.rotation_degrees = [Vector3(-36, -37, 0), Vector3(-23, 138, 0), Vector3(-6, 56, 0)][i]
		lamp.light_color = [Color("fff2d6"), Color("ffd798"), Color("accfde")][i]
		lamp.light_energy = [1.35, 1.08, .43][i]
		lamp.shadow_enabled = i == 0
	for kind in SIZE:
		var actor := ACTOR.new()
		stage.add_child(actor)
		actor.spawn(
			{"kind": kind, "id": "study", "x": 0., "z": 0., "hp": 1, "cast": "", "level": 1}, true
		)
		actor.set_process(false)
		actor.rotation.y = 0
		actor.phase = 1.03
		for pose in ["idle", "run", "hit", "field"]:
			actor.motion = 1. if pose == "run" else 0.
			for i in 12:
				actor.phase += .016
				actor._creature.advance(
					actor,
					Vector3.BACK * .054 * actor.motion,
					.016,
					float(i) / 11 if pose == "hit" else 0.,
					0.
				)
			lens.size = SIZE[kind][0] if pose != "field" else 6.5
			var point := Vector3.UP * float(SIZE[kind][1])
			lens.position = (
				point
				+ {
					"idle": Vector3(2.4, 1.4, 5),
					"run": Vector3(6, 1.6, 1),
					"hit": Vector3(-2, 1.7, 6),
					"field": Vector3(-2.8, 6., 3.6)
				}[pose]
			)
			lens.look_at(point)
			await process_frame
			await RenderingServer.frame_post_draw
			var status := stage.get_texture().get_image().save_png(
				out.path_join(kind + "-" + pose + ".png")
			)
			assert(status == OK)
		actor.free()
	quit()
