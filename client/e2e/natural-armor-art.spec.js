import { expect, test } from "@playwright/test";
import { mkdirSync } from "node:fs";
import path from "node:path";
import {
  startNormalRoute,
  routeReady,
  walkNormally,
} from "./helpers/normal-route.js";
import { findStockRow } from "./helpers/shop-stock.js";

const proof = path.resolve(`tmp/natural-armor-art-${Date.now()}`);
mkdirSync(proof, { recursive: true });
test.use({ hasTouch: true });
for (const [width, height] of [
  [1440, 900],
  [800, 600],
  [390, 844],
]) {
  test(`naturally purchased armor retains its art at ${width}`, async ({
    page,
  }) => {
    test.setTimeout(180000);
    page.setDefaultTimeout(15000);
    await page.setViewportSize({ width, height });
    const touch = width < 600;
    const choose = (locator) => locator[touch ? "tap" : "click"]();
    const errors = [];
    page.on("pageerror", (error) => errors.push(error.message));
    await startNormalRoute(page, 24, touch);
    const scene = (key) =>
      page.evaluate((key) => window.__kithlandsTest.gameState(key), key);
    const home = await page.evaluate(() => {
      const s = window.__normalRouteGame.scene.getScene("World");
      return s.spawns.find(
        (p) => p.node_id === s.gameState.settlement_entry_node_id,
      );
    });
    expect(await walkNormally(page, "World", home, touch)).toBe("World");
    await choose(page.getByRole("button", { name: /^Enter —/ }));
    await routeReady(page, "Settlement");
    await walkNormally(page, "Settlement", { x: 18, y: 9 }, touch);
    await page.keyboard.press("Enter");
    await routeReady(page, "Town");
    await walkNormally(page, "Town", { x: 7, y: 5 }, touch);
    await page.keyboard.press("Enter");
    await choose(page.getByRole("button", { name: /Browse wares/ }));
    await choose(page.getByRole("button", { name: /^Armor/ }));
    const shop = page.locator(".kith-shop");
    const row = await findStockRow(page, shop, "Leather Armor");
    await choose(row);
    const item = await scene("Town");
    expect(item.gold).toBeGreaterThanOrEqual(25);
    await page.screenshot({ path: path.join(proof, `${width}-shop.png`) });
    const response = page.waitForResponse(
      (r) => r.url().endsWith("/buy") && r.request().method() === "POST",
    );
    await choose(page.locator(".shop-purchase"));
    const bought = await (await response).json();
    expect(bought.error).toBeUndefined();
    expect(bought.gold).toBeLessThan(item.gold);
    await choose(page.getByRole("button", { name: /^Leave Shop/ }));
    await choose(page.getByRole("button", { name: /^Menu/ }));
    await choose(page.getByRole("button", { name: /Character/ }));
    const character = page.locator(".kith-equipment-screen");
    await choose(character.locator('[data-slot-id="body"]'));
    const owned = character
      .locator(".equipment-item-row:not(.is-disabled)")
      .filter({ hasText: "Leather Armor" })
      .first();
    await choose(owned);
    const art = owned.locator("img.equipment-item-art");
    await expect(art).toHaveAttribute("src", /leather-armor/);
    await page.screenshot({ path: path.join(proof, `${width}-owned.png`) });
    const equip = page.waitForResponse(
      (r) => r.url().endsWith("/equip") && r.request().method() === "POST",
    );
    await choose(
      character.getByRole("button", { name: "Equip in Body", exact: true }),
    );
    expect((await (await equip).json()).error).toBeUndefined();
    await choose(
      character.getByRole("button", { name: "Close gear drawer", exact: true }),
    );
    await expect(
      character.locator('[data-slot-id="body"] img.equipment-item-art'),
    ).toHaveAttribute("src", /leather-armor/);
    await page.screenshot({ path: path.join(proof, `${width}-equipped.png`) });
    await choose(character.getByRole("button", { name: "Close equipment" }));
    const save = page.waitForResponse(
      (r) => r.url().endsWith("/save") && r.request().method() === "POST",
    );
    await choose(page.getByRole("button", { name: /Save game/ }));
    expect((await (await save).json()).error).toBeUndefined();
    await choose(page.getByRole("button", { name: /^Menu/ }));
    await choose(
      page.getByRole("button", { name: "Exit to main menu", exact: true }),
    );
    await choose(page.getByRole("button", { name: /Save and exit/ }));
    await choose(page.getByRole("button", { name: /^Continue/ }));
    await choose(page.locator(".title-adventure > .title-save").first());
    await routeReady(page, "World");
    await choose(page.getByRole("button", { name: /^Menu/ }));
    await choose(page.getByRole("button", { name: /Character/ }));
    const loadedArt = character.locator(
      '[data-slot-id="body"] img.equipment-item-art',
    );
    await expect(loadedArt).toHaveAttribute("src", /leather-armor/);
    await loadedArt.scrollIntoViewIfNeeded();
    await expect(loadedArt).toBeVisible();
    await expect
      .poll(() =>
        loadedArt.evaluate((image) => image.complete && image.naturalWidth > 0),
      )
      .toBe(true);
    await page.screenshot({ path: path.join(proof, `${width}-loaded.png`) });
    expect(errors).toEqual([]);
  });
}
