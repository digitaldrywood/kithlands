// Only remove the disposable Chromium data inside this run's fresh proof
// directory. Keep screenshots, fixtures and reports alongside it.
import { rm } from "node:fs/promises";
import { join } from "node:path";

export async function closeProofBrowser(context, dir) {
  await context?.close();
  await rm(join(dir, "profile"), {
    recursive: true,
    force: true,
    maxRetries: 3,
  });
}
