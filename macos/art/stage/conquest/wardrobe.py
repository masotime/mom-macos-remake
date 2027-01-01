"""Anatomy, hair and jewellery in the game's WizardBase order."""
from dataclasses import dataclass


@dataclass(frozen=True)
class Dress:
    name: str
    metal: int
    hair: int
    skin: int
    length: float
    beard: float = 0.


# sRGB swatches. Hair and beard lengths are in metres.
CAST = (
    Dress('Merlin', 0xffcc5e, 0xe3dbce, 0xdc9764, .245, .222),
    Dress('Raven', 0xc69957, 0x1e1110, 0xc67a44, .0),
    Dress('Sharee', 0xffba36, 0x241612, 0x99522c, .52),
    Dress('Lo Pan', 0xfcd250, 0x1d1414, 0xca7645, .26, .29),
    Dress('Jafar', 0xffcc65, 0x351c15, 0xc16b39, .27, .16),
    Dress('Oberic', 0xe1ac59, 0xf8ede1, 0xfde8e4, .21),
    Dress('Rjak', 0xffad32, 0x322436, 0x4096dd, .0),
    Dress("Sss'ra", 0xf3b844, 0x51652d, 0x849a42, .0),
    Dress('Tauron', 0xf3ad3c, 0x231009, 0xbd6838, .17, .068),
    Dress('Freya', 0xffba2b, 0xff950a, 0xf4b78e, .312),
    Dress('Horus', 0xffbd42, 0xda892b, 0xebb282, .20),
    Dress('Ariel', 0xffd157, 0x663418, 0xf5ab84, .31),
    Dress('Tlaloc', 0xffb12b, 0x21120a, 0xd57842, .0),
    Dress('Kali', 0xffab39, 0x190d16, 0xf5b299, .152),
)


def rgb(n):
    return tuple(((n >> i & 255)/255)**2.2 for i in (16, 8, 0))


# These roles wear fitted garments over an articulated figure. The others
# use a joined robe with the original baked wrist and shoulder positions.
STANDING = {
    1: 'Bison hide and beadwork',
    2: 'Red beads and stacked gold',
    3: 'Court silk and long tails',
    4: 'White linen and a scimitar',
    5: 'Ochre and green bronze',
    6: 'Shroud and a spiked crown',
    7: 'White silk and fluted gold',
    8: 'Gold bound scarlet',
    10: 'Wool and rolled linen',
    11: 'Pleated mint green',
    13: 'Black satin and a crimson lining',
    9: 'Fur and falcon feathers',
    12: 'Featherwork and red lacquer',
}


# Skin from the portrait continues to the chest on these figures. Both
# meshes use the same guide. Amount of forward sweep at the throat (m).
THROAT_SWEEP = {
    1: .009, 2: .012, 4: .012, 5: .013, 9: .016,
    10: .014, 11: .018, 12: .009, 13: .016,
}
