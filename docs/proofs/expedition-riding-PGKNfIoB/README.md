# Rider balance at speed

[Compare three matched positions](stride.webp). The upper row shows 58c27389. The lower row shows the new motion. Look at the shoulder relative to the belt and the forearm relative to the reins. Alden leans forward as the bay accelerates and bends his elbows as the horse pitches. The pelvis stays with the saddle.

Headless Chrome rendered the expedition actor and bay from the side in an isolated Godot Web scene. The actor received a 0.667 m target increment every six frames at 60 Hz. The columns show frames 66, 76 and 86. The camera crops the outer horses to keep the hands visible at this scale.

The headless field_jump_test.gd run covered nine pairs at 30, 60 and 120 Hz. At 6.67 m/s the saddle pitch spanned at least 0.1312 radians in every run. The torso spanned at most 0.0823 and the head at most 0.0850. The test samples a second of steady motion after a second of acceleration. It also checks the lean requested in both turns and the return to rest. The jump checks cover seat alignment, normal and reduced jumps, and staggered landing.

[Research on rider coordination](https://pubmed.ncbi.nlm.nih.gov/42155913/) informed the choice to let the upper body move independently of the saddle. The angles are animation settings. Exact grip and stirrup contact, jumps seen from behind, uneven ground, and native visual comparison still need review.
