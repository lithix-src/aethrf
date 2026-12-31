# Side bars that fold away

## Added

- **Fold the menu** to a strip of icons with the arrows at its top, on every page, and fold the column *Here now* beside the chat with **Fold
  away**. The chat and the panels get the room. The strip says how much is new. See [the web page](../docs/UI.md#find-your-way-around).

## Handoff

On Linux x86-64: all page tests, and the tests of the documents, the architecture and the page's files. No Go code changed.

- `js/parts/sides.js` has both. The browser keeps them as `aetherrf.menu` and `aetherrf.side`. In a narrower window the menu is a button and the
  column stands below the chat, so neither is folded there.
- While someone tunes a scan, the column shows, because the settings are in it.
- No earlier test was changed. No radio was connected.

### Not verified

- Only Chromium was used, and no real tablet.
