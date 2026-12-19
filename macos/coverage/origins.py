"""Tag the HD textures at their uploads in the private capture build.

These tags complement the old-texture detector. They show which art files
were drawn between captures and which sheet supplied an individual icon.
A render target can contain several painted layers. Do not pass its inputs'
labels downstream or mistake the tags for a list of all visible pixels.
"""

UPLOADS = {
    "banish/hdart/sheets.go": [('art', '"banish/hdart/" + name')],
    "skin/skin.go": [('painting(name)', '"skin/" + name + ".png"')],
    "skin/relics.go": [('atlas', 'fmt.Sprintf("skin/relics%d.png", n+1)')],
    "skin/wonders.go": [('src', '"skin/wonders.png"')],
    "unitview/hd_figure.go": [('sheet', 'fmt.Sprintf("combat/hdart/%s-%02d.png", role, pose)')],
    "combat/hd_meadow.go": [
        ('ground', '"combat/hdart/" + name + ".jpg"'),
        ('props', '"combat/hdart/" + name + "-props.png"'),
    ],
    "combat/hd_siege.go": [('im', '"combat/hdart/ramparts.png"')],
    "cityview/hd.go": [('meadow', '"cityview/hdart/valley.png"')],
    "cityview/hdart/plots.go": [
        ('clip', '"cityview/hdart/" + name + ".png"'),
        ('strip', '"cityview/hdart/battlements.png"'),
    ],
    "cityview/hdart/population.go": [
        ('Read(page.name)', '"cityview/hdart/" + page.name + ".png"'),
        ('sheet', '"cityview/hdart/citizens.png"'),
        ('source', '"cityview/hdart/draconians.png"'),
    ],
    "cityview/hd_moon.go": [('pic', '"cityview/hdart/myrror.png"')],
    "cityview/hd_enchantment.go": [('readPainting(name)', '"cityview/hdart/" + name + ".png"')],
    "maplib/hdart/sheets.go": [('im', '"maplib/hdart/" + p.file + ".png"')],
    "maplib/hd_terrain.go": [('img', '"maplib/hdart/" + name + ".png"')],
}


def label_paintings(inject, game):
    for path, uploads in UPLOADS.items():
        edits = []
        for arg, name in uploads:
            call = f"ebiten.NewImageFromImage({arg})"
            edits.append((call, f"ebiten.CoverageTag({call}, {name})"))
        inject(game / path, edits)
    # All exposures share one texture with successive WritePixels uploads.
    inject(game/"cinema/reel.go", [
        # The native decoder only implements io.Closer. Record the file at
        # selection time so both local movies and source reels are traced.
        ("type reel struct {", "type reel struct {\n\tcoverageName string"),
        ("r := &reel{Timeline: role.Timeline()}", 'r := &reel{Timeline: role.Timeline(), coverageName: name + ".reel"}'),
        ("r.src, err = openMovie(", 'r.coverageName = name + ".mov"\n\t\tr.src, err = openMovie('),
        ("a.current = 0", 'ebiten.CoverageTag(a.image, "cinema/"+r.coverageName)\n\ta.current = 0'),
    ])
    # This badge is itself a texture composed from two images and vector work.
    inject(game/"skin/honors.go", [('return image\n', 'return ebiten.CoverageTag(image, "skin/honors.go")\n')])

