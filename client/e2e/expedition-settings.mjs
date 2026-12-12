// Use the party harness' disposable profile and company. The field link
// pauses inside Settings, so observe saves at the preferences endpoint.
import assert from "node:assert/strict";
import { join } from "node:path";

export async function checkSettings(page, dir, snapshot) {
  const shot = async (name) => {
    await page.waitForTimeout(400);
    await page.screenshot({ path: join(dir, name + ".png") });
    console.log(name);
  };
  const key = async (k) => {
    await page.keyboard.press(k);
    await page.waitForTimeout(300);
  };
  const tap = async (x, y) => {
    if (page.viewportSize().width === 740) await page.touchscreen.tap(x, y);
    else await page.mouse.click(x, y);
    await page.waitForTimeout(200);
  };
  const save = async (x, y) => {
    const written = page.waitForResponse("**/preferences");
    await tap(x, y);
    const response = await written;
    assert.equal(response.status(), 200);
    return response.json();
  };

  await key("F9");
  await shot("desktop");
  await tap(974, 44); // Action keys
  await key("q");
  await shot("custom-key");
  await key("ArrowRight");
  await key("q"); // Bulwark and Crescent now exchange keys.
  await shot("keyboard-swap");
  await tap(993, 318); // Undo just the swap, preserving the first Q edit.
  await shot("keyboard-undo");
  await tap(974, 44);
  await tap(303, 670); // Reset settings must leave Q assigned
  await tap(835, 306); // Step back from 75% to 50%
  await tap(405, 179); // Wrap from Full to 70%
  await shot("preview");
  const first = await save(963, 669);
  assert.equal(first.action_0, 10);
  assert.equal(first.action_1, 1);
  assert.equal(first.map_opacity, 2);
  assert.equal(first.resolution, 2);
  await snapshot();

  await key("F9");
  await tap(700, 428); // Mute Music
  await key("Escape");
  await snapshot();
  await key("F9");
  await page.setViewportSize({ width: 740, height: 1120 });
  await shot("tablet");
  await tap(526, 715); // Forward to 75%
  await tap(511, 41);
  await tap(240, 1074); // Reset keys without resetting display
  await shot("key-reset");
  await tap(494, 126); // Wildfire
  await tap(237, 505); // The key assigned to Crescent
  await shot("touch-swap");
  await tap(511, 41);
  await shot("tablet-preview");
  const next = await save(483, 1075);
  assert.equal(next.Music, 100);
  assert.equal(next.map_opacity, 3);
  assert.equal(next.action_0, 2);
  assert.equal(next.action_2, 0);
  assert.equal(next.resolution, 2);
  await snapshot();

  // An unavailable server must still leave a touch exit. Invalid JSON
  // structure exercises the error path without raising a transport error.
  await key("F9");
  await tap(526, 165);
  await page.route(
    "**/preferences",
    (route) =>
      route.fulfill({
        status: 200,
        contentType: "application/json",
        body: "null",
      }),
    { times: 1 },
  );
  assert.equal(await save(483, 1075), null);
  await shot("failed-save");
  await tap(362, 1075); // Cancel
  await snapshot();
  await key("F9");
  await shot("restored");
  assert.deepEqual(await save(483, 1075), next);
  await snapshot();
}
