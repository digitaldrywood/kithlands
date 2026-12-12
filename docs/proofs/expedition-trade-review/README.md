# Reviewing market purchases

Open Trade beside a merchant. The item card shows how many you own and the balance after trading one. **Review ×1** previews one purchase. **Pay** submits the purchase, and **Cancel** returns to the item. A second review appears when the merchant can sell a larger lot. A single material sale remains immediate. Gear and batch sales retain their existing reviews.

The buy list quotes one unit even when the party already holds several. The card now looks up the stack in inventory. A price, balance, stock, merchant or combat change shown by the server invalidates the local single-purchase review. Only the existing purchase command reaches the server. Batch reviews keep the exact server quote. No changes to merchant pricing, inventory limits, save data or the server protocol.

## Verification

From the repository root, build the isolated export and exercise the satchel with synthetic live updates.

```sh
GOMAXPROCS=2 FIELD_PORT=19753 bash scripts/expedition.command build
godot --headless --path client/tmp/expedition-19753/game --script "$PWD/scripts/field_trade_test.gd"
(cd client && npm test -- --maxWorkers=2 && npm run build)
```

Godot 4.7.2 reported zero failed assertions. Coverage includes inventory counts, before and after amounts, cancelling, missing offers, changed quotes, combat, duplicate confirmation, insufficient gold and the existing batch command. All 880 client tests passed and the client built with a chunk-size warning.

## Chrome walkthrough

Playwright used separate temporary copies of a synthetic party at Bram’s Provisions on port 19753. Each started with 94 gold, no mint, two potions and one squash packet. On desktop (1280 × 720) and touch-emulated portrait (740 × 1120), open Trade, choose River mint and follow the steps below. Values come from the server responses.

| Action | Gold | Mint in bag |
| --- | ---: | ---: |
| Review one, then cancel | 94 | 0 |
| Review one and pay | 89 | 1 |
| Review five | 89 | 1 |
| Confirm five | 64 | 6 |
| Sell one | 66 | 5 |
| Review sale of five | 66 | 5 |
| Confirm sale | 76 | 0 |

![Desktop buy card](desktop-shop.webp)
![Desktop purchase review](desktop-one.webp)
![Portrait purchase review](portrait-one.webp)
![Portrait batch quote](portrait-lot.webp)
![Portrait sell card with another merchant’s price](portrait-sell.webp)
