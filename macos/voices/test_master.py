"""Optional encoder tests. Use the environment containing the audio tools."""
from pathlib import Path
from tempfile import TemporaryDirectory
import unittest

from . import pack

try:
    from . import master
    import numpy as np
    import soundfile as sf
except ModuleNotFoundError as exc:
    if exc.name not in {"numpy", "pyloudnorm", "soundfile", "soxr"}:
        raise
    master = None


@unittest.skipIf(master is None, "optional audio processing packages are missing")
class MasterTest(unittest.TestCase):
    def test_round_trip_and_pause(self):
        with TemporaryDirectory() as folder:
            source = Path(folder) / "sample.wav"
            target = Path(folder) / "output.ogg"
            noise = np.random.default_rng(131).normal(0, .06, size=24000).astype(np.float32)
            sf.write(source, np.column_stack((noise, noise)), 24000)
            piece = master.read(source)
            self.assertEqual(piece.shape, (44100,))
            seconds, loudness, peak = master.encode(target, [piece, piece / 5])
            self.assertTrue(2.4 < seconds < 2.6)
            self.assertLess(abs(loudness - master.LUFS), 1)
            self.assertLess(peak, 1)
            pack.check_audio(target.read_bytes(), target.name)
            back = master.read(target)
            self.assertLess(np.max(np.abs(back[52000:55000])), .001)
            self.assertLess(abs(master.level(back[5000:40000])
                                - master.level(back[-40000:-5000])), .5)

    def test_invalid_inputs(self):
        for raw in (np.zeros(44100), np.ones(50), np.full(22050, np.nan)):
            with self.assertRaises(ValueError):
                master.finish(raw)


if __name__ == "__main__":
    unittest.main()
