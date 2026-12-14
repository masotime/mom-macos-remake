# City production illustrations

The built-in OpenAI ImageGen tool produced [district.png](../../../game/magic/cityview/hdart/district.png) using the prompt below and transparent output. The unmodified source is a 1254 × 1254 pixel, 8-bit RGBA PNG.

## Sprite coordinates

Coordinates start at the upper left. Right and bottom edges are exclusive. These cuts follow the illustrated silhouettes with a five-pixel margin around each. The city wall spans slightly more than one third of the image. Its preview uses CITYSCAP index 114. The panorama uses a separate wall at index 76.

| Building | CITYSCAP index | Go source rectangle | Pixels |
| --- | ---: | --- | ---: |
| Armory | 46 | `image.Rect(13, 19, 413, 367)` | 400 × 348 |
| Stables | 51 | `image.Rect(416, 59, 833, 358)` | 417 × 299 |
| Sawmill | 57 | `image.Rect(834, 12, 1239, 379)` | 405 × 367 |
| Sages Guild | 59 | `image.Rect(26, 385, 405, 818)` | 379 × 433 |
| Shrine | 64 | `image.Rect(450, 417, 805, 800)` | 355 × 383 |
| Marketplace | 68 | `image.Rect(832, 484, 1243, 789)` | 411 × 305 |
| Granary | 71 | `image.Rect(49, 832, 347, 1227)` | 298 × 395 |
| City Walls preview | 114 | `image.Rect(383, 938, 838, 1195)` | 455 × 257 |
| Miners Guild | 75 | `image.Rect(841, 852, 1245, 1229)` | 404 × 377 |

The nine rectangles do not overlap. The maximum alpha outside the rectangles is 2 on the 0–255 scale. Check the cuts again if the sheet changes.

## Generation prompt

Create ONE professional fantasy city building SPRITE ATLAS, perfectly SQUARE CANVAS, with exactly NINE original isolated miniature illustrations. Use strict equal 3 × 3 layout, three columns and three rows on a truly transparent alpha background. Each sprite centered inside its own equally sized square cell, a 10% transparent margin on ALL sides of EVERY cell. Generous continuous transparent vertical and horizontal gutters. Keep all silhouettes completely apart with clear empty space, including all roof tips, architectural details and foundations. No clipping or overlaps. Invisible grid. Output pure transparent PNG with absolutely NO visible background. No words, numbers, labels, letters, gridlines, framing boxes, tiles, badges, icons outside the buildings, people, animals or watermarks.

Style of a luxurious vintage 1990s high fantasy strategy game remaster. Exquisite hand-painted architectural miniatures, meticulously finished gouache detailing, richly carved golden oak, luminous warm ivory masonry, colorful overlapping roof tiles, burnished gold trim. Dappled warm sunlight from upper left, rich cool blue shadows inside structures. Crisp highlights against deep occlusion, clean bold outer silhouettes legible even at 160 pixels on a dark leather interface. Same camera across all nine buildings, elevated view from the front-right with near-horizontal front walls and right sides receding up and right at 30 degrees, axonometric projection with strong roof visibility. Compact isolated miniatures. Minimal contact shade only under foundations. No shared ground, no landscape, no lawns, no scenery, no paths, no cast shadows or mist. Each of the following is a single connected sprite.

TOP row from left to right:
1. ARMORY. Stout rectangular ivory blockwork hall with a blue slate gable roof and iron-studded arched double doors. A prominent shield-shaped heraldic crest with an embossed golden lion on crimson enamel on the front gable. 
2. STABLES. Low warm timber stable block with one long weathered straw thatch roof, three open dark horse stalls with half-height wooden doors. A large bright gold horseshoe hanging above the central stall and a compact hay bale against the side. 
3. SAWMILL. Rustic open timber mill with weathered terracotta red tiled roof, a LARGE wooden waterwheel on its right wall, stack of round-ended cut logs tucked under the front eaves. No water.

MIDDLE row from left to right:
4. SAGES GUILD. Tall scholarly ivory observatory with round central tower crowned by a brilliant teal patinated copper dome, gold armillary sphere on top, small projecting brass telescope, rich dark blue arched windows and curved front stairs.
5. SHRINE. A small classical sacred pavilion with four white marble columns, low triangular gold-edged pediment bearing a golden sunburst, red roof and soft warm light within, shallow stone steps.
6. MARKETPLACE. A colorful busy cluster of two adjacent merchant stalls with prominent red-and-ivory striped cloth awnings and emerald-and-ivory striped cloth awnings. Open baskets of bright red apples, oranges and greens in front. No characters.

BOTTOM row from left to right:
7. GRANARY. Tall round golden timber grain silo, tiered honey-colored conical thatched cap, a wooden loading hatch high up, a single tall ladder leaning against its wall, closed wheat sacks nestled around its foot. 
8. CITY WALLS. A broad miniature section of continuous pale ashlar stone curtain wall, two stout square crenellated end towers connected by a long lower crenellated wall segment, an iron portcullis in the middle. No roof, flags or banners. Distinctive horizontally elongated silhouette. Keep it completely inside the bottom center cell.
9. MINERS GUILD. A compact rocky charcoal gray and ochre outcrop with a strong square dark timber-braced tunnel entrance lit by two warm lanterns, an elevated wooden winch above the entrance and small loaded ore cart at the mouth. Self-contained silhouette.

All nine distinct, finished to the same high standard, consistently scaled to fit entirely into their own cells, all visible in full and immediately recognizable. Keep clear transparent space between every miniature.
