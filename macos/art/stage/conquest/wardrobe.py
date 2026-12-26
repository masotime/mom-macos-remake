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
    Dress('Oberic', 0xe1ac59, 0x974117, 0xe3a36b, .32, .3),
    Dress('Rjak', 0xc89970, 0x322436, 0xebd497, .0),
    Dress("Sss'ra", 0xf3b844, 0x51652d, 0x849a42, .0),
    Dress('Tauron', 0xf3ad3c, 0xa1431e, 0xab5228, .43, .20),
    Dress('Freya', 0xffba2b, 0xff950a, 0xf4b78e, .312),
    Dress('Horus', 0xffbd42, 0x1a1318, 0x934626, 0.),
    Dress('Ariel', 0xffd157, 0xe7bc67, 0xf5ab84, .55),
    Dress('Tlaloc', 0xffb12b, 0x21120a, 0xd57842, .0),
    Dress('Kali', 0xffab39, 0x31181a, 0x9c4f28, .61),
)


def rgb(n):
    return tuple(((n >> i & 255)/255)**2.2 for i in (16, 8, 0))


# These roles wear fitted garments over an articulated figure. The others
# use a joined robe with the original baked wrist and shoulder positions.
STANDING = {
    1: 'Bison hide and beadwork',
    9: 'Fur and falcon feathers',
    12: 'Featherwork and red lacquer',
}
