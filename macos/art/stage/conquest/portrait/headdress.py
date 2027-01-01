"""Head fittings use the same hinge as the sculpt through every performance."""
from . import circlets


class Headdress:
    def __init__(self, head, take, c, look, library):
        self.parts = []
        i = c.index
        if i == 1:
            from raven import Pelt
            self.parts.append(Pelt(head, take))
        if i == 9:
            from freya import Earrings
            self.parts.append(Earrings(head, take, c, look))
        if i == 12:
            from plumage import Plumes
            self.parts.append(Plumes(head, take, c))
        if i == 13:
            circlets.coronet(head, c, look)
        if i == 2:
            circlets.skull(head, library)
        if i in (2, 13):
            self.parts.append(circlets.Earrings(head, take, c))
        if i in (2, 3, 4):
            from .millinery import Dress
            self.parts.append(Dress(head, take, c, look))
        if i == 5:
            from .dragon import dragon
            dragon(head, look)

    def pose(self, n):
        for part in self.parts:
            part.pose(n)
