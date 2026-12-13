# Adventure cards and fast typing

The first three panels show cancel, portrait layout and confirmation.
The two empty grids show simulated save and copy errors after resizing.
They stay disabled until the player returns and tries again. The last
panel shows the zero-delay name input check.

![Menu flow](menu.jpg)

![Rowan saved at level one](hero.jpg)

Ran against disposable local browser exports from codex/old-mill-3d
after eea79199. No player saves were opened.

```sh
node client/e2e/expedition-party.mjs 20042
node client/e2e/expedition-shelf-failure.mjs 20042
node client/e2e/expedition-headwear.mjs 20045 --homelands
```

The failure test deliberately rejects writes. Retrying successfully
created slot 02. The creator test types without a delay, changes screens
immediately, then saves and restores Rowan. Local originals are in
client/tmp/{party-orders-4EehK6,shelf-failure-Bgew9T,regalia-PuAPBX}.
