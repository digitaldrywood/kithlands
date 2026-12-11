import { test, expect } from "@playwright/test";
import { mkdirSync } from "node:fs";
import path from "node:path";

const proof = path.join("tmp", `review-builds-failure-${Date.now()}`);
mkdirSync(proof, { recursive: true });
async function game(page) {
  const result = await page.evaluate(async () => {
    const { getGame } = await import("/src/api.js");
    return getGame(window.__kithlandsTest.gameState("World").id);
  });
  // Gem-operation preview tokens are refreshed on reads, not saved equipment.
  return JSON.parse(
    JSON.stringify(result, (key, value) =>
      key === "token" ? undefined : value,
    ),
  );
}
for (const width of [800, 390]) {
  test(`overwrite failure and focus recovery ${width}`, async ({ page }) => {
    test.setTimeout(100_000);
    page.on("pageerror", (error) => console.log("PAGE ERROR", error.message));
    page.on("requestfailed", (request) =>
      console.log(
        "REQUEST FAILED",
        request.url(),
        request.failure()?.errorText,
      ),
    );
    await page.setViewportSize({ width, height: width === 390 ? 844 : 600 });
    await page.goto("/?noEncounters=1");
    await page.waitForFunction(
      () => window.__kithlandsTest?.sceneIsActive("Title"),
      null,
      { timeout: 60_000 },
    );
    await page.evaluate(() =>
      window.__kithlandsTest.startQuickGame(
        `review-builds-${Date.now()}@test.dev`,
      ),
    );
    await page.waitForFunction(() =>
      window.__kithlandsTest.sceneIsActive("World"),
    );
    await page.evaluate(() =>
      window.__kithlandsTest.waitForSceneReady("World"),
    );
    await page.keyboard.press("m");
    await page.evaluate(() =>
      window.__kithlandsTest.clickMenuButton("CHARACTER", "World"),
    );
    await page
      .getByRole("button", { name: "Saved Builds", exact: true })
      .click();
    const panel = page.locator(".equipment-build-dialog");
    const travel = page
      .locator(".equipment-build-row")
      .filter({ has: page.locator("strong", { hasText: /^Travel$/ }) });
    for (const name of ["Travel", "Spare", "Third"]) {
      await page.getByLabel("Build name", { exact: true }).fill(name);
      await page.getByRole("button", { name: "Save current build" }).click();
      await expect(page.locator(".equipment-build-status")).toContainText(
        "Current gear saved",
      );
    }
    const original = await game(page);
    await page.getByRole("button", { name: "Back to character" }).click();
    await page.locator('[data-slot-id="main_hand"]').click();
    await page.getByRole("button", { name: "Unequip", exact: true }).click();
    await expect(page.locator(".equipment-status")).toContainText(
      "returned to owned gear",
    );
    const current = await game(page);
    await page
      .getByRole("button", { name: "Close gear drawer", exact: true })
      .click();
    await page
      .getByRole("button", { name: "Saved Builds", exact: true })
      .click();
    await expect(
      page.getByRole("button", { name: "Save current build" }),
    ).toBeDisabled();
    await travel
      .getByRole("button", { name: "Overwrite", exact: true })
      .click();
    await expect(
      page.getByRole("button", { name: "Confirm overwrite", exact: true }),
    ).toBeFocused();
    await page.screenshot({
      path: path.join(proof, `${width}-overwrite-confirm.png`),
    });
    await page.getByRole("button", { name: "Keep build", exact: true }).click();
    await expect(
      travel.getByRole("button", { name: "Overwrite", exact: true }),
    ).toBeFocused();
    expect((await game(page)).equipment_builds).toEqual(
      original.equipment_builds,
    );

    let release, requested;
    const held = new Promise((r) => {
      release = r;
    });
    const arrived = new Promise((r) => {
      requested = r;
    });
    await page.route(
      "**/equipment/builds/save",
      async (route) => {
        requested();
        await held;
        await route.abort("failed");
      },
      { times: 1 },
    );
    await travel
      .getByRole("button", { name: "Overwrite", exact: true })
      .click();
    await page
      .getByRole("button", { name: "Confirm overwrite", exact: true })
      .click();
    await arrived;
    await expect(panel).toHaveAttribute("aria-busy", "true");
    for (const key of ["Tab", "Shift+Tab", "Escape", "ArrowRight"]) {
      await page.keyboard.press(key);
      await expect(panel).toBeFocused();
    }
    await page.screenshot({
      path: path.join(proof, `${width}-overwrite-pending.png`),
    });
    release();
    await expect(panel).toHaveAttribute("aria-busy", "false");
    await expect(page.locator(".equipment-build-status")).toContainText(
      "Could not reach the server",
    );
    await expect(
      travel.getByRole("button", { name: "Preview", exact: true }),
    ).toBeFocused();
    const failed = await game(page);
    expect(failed.equipment).toEqual(current.equipment);
    expect(failed.equipment_builds).toEqual(original.equipment_builds);
    await page.locator(".equipment-build-status").scrollIntoViewIfNeeded();
    await page.screenshot({
      path: path.join(proof, `${width}-overwrite-failed.png`),
    });
    await page
      .getByRole("button", { name: "Confirm overwrite", exact: true })
      .click();
    await expect(page.locator(".equipment-build-status")).toContainText(
      "overwritten with current gear",
    );
    const overwritten = await game(page);
    expect(overwritten.equipment).toEqual(current.equipment);
    expect(overwritten.equipment_builds[0]).toHaveLength(3);
    expect(overwritten.equipment_builds[0][0].id).toBe(
      original.equipment_builds[0][0].id,
    );
    expect(overwritten.equipment_builds[0][0].slots.main_hand).toEqual({});
    await page.route(
      "**/equipment/builds/preview",
      (route) => route.abort("failed"),
      { times: 1 },
    );
    await travel.getByRole("button", { name: "Preview", exact: true }).click();
    await expect(page.locator(".equipment-build-status")).toContainText(
      "Could not reach the server",
    );
    await expect(
      travel.getByRole("button", { name: "Preview", exact: true }),
    ).toBeFocused();
    await travel.getByRole("button", { name: "Preview", exact: true }).click();
    await expect(
      page.getByRole("button", { name: "Apply Build", exact: true }),
    ).toBeEnabled();
    await page
      .getByRole("button", { name: "Apply Build", exact: true })
      .click();
    await expect(page.locator(".equipment-build-status")).toContainText(
      "Travel” applied",
    );
    await page.screenshot({ path: path.join(proof, `${width}-recovered.png`) });
    await page.keyboard.press("Escape");
    await expect(
      page.getByRole("button", { name: "Saved Builds", exact: true }),
    ).toBeFocused();
    await page.keyboard.press("Escape");
    await expect(page.locator(".kith-equipment-screen")).toHaveCount(0);
    expect(
      await page.evaluate(
        () => window.__kithlandsTest.sceneFlags("World").modalLocks,
      ),
    ).not.toContain("equipment_screen");
    console.log(
      JSON.stringify({
        width,
        proof,
        result:
          "overwrite cancel/failure/retry, pending focus, preview failure/retry, and close passed",
      }),
    );
  });
}
