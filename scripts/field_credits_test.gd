extends SceneTree
## Assert the actual credits view reproduces the license distributed with Cinzel.

const Credits := preload("res://expedition_credits.gd")


func _initialize() -> void:
	call_deferred("_check")


func _check() -> void:
	var original := FileAccess.get_file_as_string("res://type/OFL.txt")
	var view := Credits.new()
	root.add_child(view)
	view.open()
	var ok := (
		not original.is_empty()
		and view.visible
		and view.text.contains(original)
		and view.text.contains(Engine.get_license_text())
	)
	view.queue_free()
	if not ok:
		push_error("Credits must include the unabridged font and engine notices")
		quit(1)
		return
	print("Credits include the complete Cinzel and Godot notices")
	quit()
