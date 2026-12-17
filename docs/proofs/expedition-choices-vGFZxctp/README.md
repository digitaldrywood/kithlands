# Comparing paths in Glasshouse Hollow

In [the previous 1280 × 720 view](choices878.webp), the bottom of the second explanation and the reward line were below the scroll boundary. [The revised page](choices881.webp) shows both consequences, both materials and the reward line before selection. Longer text can still scroll.

The headless Chrome run used node client/e2e/expedition-council.mjs 21071 fenn --keyboard. It opened the conversation, reviewed a choice, dismissed it, reopened it, selected in portrait orientation and received the River pearl. The 1280 × 720 regression in scripts/field_dialogue_test.gd failed against the previous panel and passed on the revised one.
