### 2026.12.02.2330

> A store set can take turns with its colors, mark a keyword and end on a caret.

- Feat: `"layout": "bleed"`, on a size or the brand, sets the headline over a wide device that runs off the bottom.
- Feat: `brand.rhythm` gives each frame its colors in turn, and `brand.keywords` marks one part of each headline in `brand.keyword`.
- Feat: `brand.caret` draws a block after the last word, and `brand.slugline` heads a bleed set's first frame.
- Feat: a bleed set fails when its capitals, at 120 px wide, fall under 2.5% of the frame's height.
- Test: requirement 0013 proves each part, the thumbnail floor and the three-line limit.
