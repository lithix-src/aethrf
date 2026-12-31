# Panels that fit the width they have

## Fixed

- **Here now** and every other card go by their own width, and no longer by the window's. Beside the chat, buttons now stand below
  the text of a signal, and no longer squeeze it or lie on it. See [the web page](../docs/UI.md).
- A signal is named as finely as its scan can tell, such as 1230.5 MHz instead of 1230.514413 MHz, also on the situation board.
- In a narrow panel the title uses the whole width, below **Edit**. The labels of gaps in a narrow waterfall are not cut off.
- With a scrollbar, the page fits a window of 360 pixels. The table of limits no longer breaks its numbers into columns of words.
- The note that the receiver is busy names a short reading in words.

## Handoff

On Linux x86-64: linter without a finding, all packages, `tests/scenario` and `tests/race` passed, the two changed packages also with the
race detector, and all 308 page tests.

- The cause: the rules for little room asked for the width of the window. A card in the column of 300 to 400 pixels on a wide screen
  never got them. They are now container queries on `.card`, in `css/narrow.css`, and rows of a list wrap by themselves.
- `tests/ui/layout.js` measures the page for things outside of the window, on top of each other, or squeezed.
  `tests/ui/specs/layout.spec.js` uses it on every page, on every kind of panel in four widths, and on visuals in the chat, each from
  360 to 1920 pixels with the scrollbars of a computer. All its tests failed before the change.
- No earlier test was changed. No radio was connected.

### Not verified

- Only Chromium was used, and no real phone.
- Text inside of a chart is a drawing, and the test does not measure it.
