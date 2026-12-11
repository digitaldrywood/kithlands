# Naturally acquired armor art

PR #339, branch `codex/battle-grounding-walk-lag`. The existing catalog proof uses debug grants to cover every item. This follow-up verifies one ordinary acquisition: a fresh seeded Quick start party walks to the town merchant, buys Leather Armor with its starting gold, equips it, saves, exits and continues the save. The same armor icon is checked in owned gear, the equipped body slot and after reload. No item grants, teleports or encounter suppression are used. The phone flow uses touch movement and menu actions, with keyboard Enter for the settlement and merchant interactions. This covers one item and one seeded route, not the entire catalog's natural availability.

The final 1440×900, 800×600 and 390×844 runs all passed (`client/tmp/natural-armor-final-20261211.log`). The twelve shop, owned, equipped and loaded screenshots in `client/tmp/natural-armor-art-1797018883902/` were inspected together in `client/tmp/natural-armor-final-review-20261211.png`; the armor appears consistently, including after reload. The final test waits for the loaded icon to be visible and decoded, and scrolls it into view on phone. A first December run failed its first two cases because the disposable database had not yet been migrated; the third passed after migrations were applied. The October preliminary run initially used the wrong accessible name for the interior Menu button; its corrected run passed but did not wait for the loaded image to render, which prompted the stronger final check.

From `client/`, the isolated test used Vite3615 and API8694 with a disposable PostgreSQL database:

```sh
VITE_PORT=3615 PLAYWRIGHT_BROWSERS_PATH="$PWD/tmp/ms-playwright" XDG_CONFIG_HOME="$PWD/tmp/xdg-config" XDG_CACHE_HOME="$PWD/tmp/xdg-cache" npx playwright test --config=e2e/playwright.config.js e2e/natural-armor-art.spec.js --output=tmp/natural-armor-final-20261211
npm test -- --run
npm run build
npx prettier --check --ignore-path .gitignore .
```

The client suite passed 875 tests in 100 files; build and formatting passed. Logs are `client/tmp/natural-armor-{unit,build,format}-20261211.log`. The existing hosted shops suite now includes this flow and uploads its screenshots. Parent `c440699` hosted visual CI passed all suites; general CI was cancelled while awaiting the self-hosted runner. Current-head CI still needs to run. No production game logic or shared content changed.
