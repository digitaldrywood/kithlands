# From a permanent choice to the journal

In Glasshouse Hollow, Fenn [chose the rare herb](selected.webp) and received Dewheart. The [journal](journal.webp) still points to the reef nets. Below that objective it names the upcoming path, The colour of a cure, and shows the separate reward of up to two Press paper and Alchemy practice. Show on map remains available.

Headless Chrome ran node client/e2e/expedition-council.mjs 21073 fenn. The test compares the chosen preview with the path in the first solved frame and opens the journal after leaving the conversation.

The server tests TestChronicleChoices and TestPledgeRecovery exercise the two routes across all nine starter stories. TestPledgeReload covers a legacy save without a route and a recovery that crosses a reload. A second chance lists one item, and finishing the path clears the preview. The journal reads existing chapter and pledge state without changing the save format.
